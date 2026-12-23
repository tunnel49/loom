// Package act is the job of a sandboxed step that the agent runs in (docs/sandbox.md, "Inside
// the act job"): it opens the commit that prepare packed, builds the agent's view of it and runs
// the agent there, Claude Code, in its container, with the model proxy beside it.
package act

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/tunnel49/loom/internal/container"
	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/findings"
	"github.com/tunnel49/loom/internal/modelproxy"
	"github.com/tunnel49/loom/internal/patch"
	"github.com/tunnel49/loom/internal/workspace"
)

// claude is the command that has Claude Code do what prompt says, with system in place of its built-in
// system prompt and nobody there to ask: its container is what holds it, not its permissions. The four
// tools are those that make sense there. It prints each thing it does, as a line of JSON.
// For a step d whose result is findings, it has the model hand them back in their form, and leaves out the
// tools that change files.
func claude(d definition.Definition, system, prompt string) []string {
	model, tools := d.Model, "Bash,Edit,Read,Write"
	if model == "" {
		model = "sonnet"
	}
	var form []string
	if d.Result == definition.Findings {
		tools, form = "Bash,Read", []string{"--json-schema", findings.Schema}
	}
	return append([]string{"claude", "-p", prompt, "--system-prompt", system, "--model", model, "--max-turns", "60",
		"--tools", tools, "--dangerously-skip-permissions",
		"--output-format", "stream-json", "--verbose"}, form...)
}

// handedBack gives the findings in output, what Claude Code printed: they are in its last line, which says how
// it ended.
func handedBack(output []byte) ([]byte, error) {
	var last struct {
		Type   string
		Output json.RawMessage `json:"structured_output"`
	}
	lines := bytes.Split(bytes.TrimSpace(output), []byte("\n"))
	if err := json.Unmarshal(lines[len(lines)-1], &last); err != nil || last.Type != "result" || len(last.Output) == 0 {
		return nil, errors.New("act: the agent stopped without handing back a list of findings: its output is above in the log")
	}
	return last.Output, nil
}

// prompt is what the step's agent is told: its instructions, then what the repository's FACTORY.md
// says and the issue it works on, if any.
func prompt(instructions, factory, issue string) string {
	told := instructions
	if factory != "" {
		told = strings.TrimRight(told, "\n") + "\n\nAbout the repository, from its FACTORY.md:\n\n" + factory
	}
	if issue != "" {
		told = strings.TrimRight(told, "\n") + "\n\n" + issue
	}
	return told
}

// Main runs the job from loom, a checkout of loom's main, and gives its exit code. It leaves the
// patch of what the agent changed, or its findings, encrypted, in UPLOAD_DIR. Its messages and those of the
// programs it runs go to out, some at the same time.
func Main(loom string, getenv func(string) string, out io.Writer) int {
	if err := run(loom, getenv, out); err != nil {
		fmt.Fprintf(out, "::error::%v\n", err)
		return 1
	}
	return 0
}

func run(loom string, getenv func(string) string, out io.Writer) error {
	if err := checkMachine(); err != nil {
		return err
	}
	kms, err := envelope.FromSettings(getenv)
	if err != nil {
		return err
	}
	if err := openCommit(kms, getenv); err != nil {
		return err
	}
	d, err := openDefinition(kms, getenv)
	if err != nil {
		return err
	}
	issue, err := open(kms, getenv, "issue.md")
	if err != nil {
		return err
	}
	gid, err := buildWorkspace(d, getenv)
	if err != nil {
		return err
	}
	// The same view again, which the agent never gets: what the patch starts from.
	view, err := os.MkdirTemp("", "view-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(view)
	if err := workspace.Build(getenv("COMMIT_DIR"), view, d); err != nil {
		return err
	}
	factory, err := os.ReadFile(filepath.Join(view, "FACTORY.md"))
	if errors.Is(err, os.ErrNotExist) {
		if d.Readable("FACTORY.md") || d.Writable("FACTORY.md") {
			fmt.Fprintln(out, "The repository has no FACTORY.md: the agent is told nothing about it.")
		}
	} else if err != nil {
		return err
	}
	resultName, promptName := "patch", "prompt.md"
	if d.Result == definition.Findings {
		resultName, promptName = "findings", "prompt-findings.md"
	}
	system, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", promptName))
	if err != nil {
		return err
	}
	image, err := pullImage(loom, getenv("PACKAGES_READ_TOKEN"), out)
	if err != nil {
		return err
	}
	if err := errors.Join(patch.Pull(out), modelproxy.Pull(out)); err != nil {
		return err
	}
	dir := getenv("WORKSPACE_DIR")
	agent := container.Agent{Runtime: getenv("RUNSC"), Image: image, Workspace: dir, WorkspaceGID: gid}
	var handOn []byte
	// Anthropic's address and authority are only set in tests.
	proxy := modelproxy.Proxy{Token: getenv("CLAUDE_CODE_OAUTH_TOKEN"), Address: getenv("ANTHROPIC_ADDRESS"), CA: getenv("ANTHROPIC_CA")}
	// What the agent is told holds the issue's text. The proxy's log and the patch's container can name paths
	// the agent chose.
	err = asText(out, func() (err error) {
		told := prompt(d.Instructions, string(factory), string(issue))
		fmt.Fprintf(out, "What the agent is told:\n\n%s\n", told)
		var output bytes.Buffer
		if err := runAgent(agent, claude(d, string(system), told), proxy, &output, out); err != nil {
			return err
		}
		if d.Result == definition.Findings {
			handOn, err = handedBack(output.Bytes())
			return err
		}
		handOn, err = patch.Diff(agent.Runtime, view, dir, out)
		return err
	})
	if err != nil {
		return err
	}
	sealed, err := envelope.Seal(context.Background(), kms, handOn)
	if err != nil {
		return fmt.Errorf("act: encrypting the %s: %w", resultName, err)
	}
	return os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), resultName+".sealed"), sealed, 0o644)
}

// runAgent runs command in the agent's container, with proxy running only as long. What the command prints
// goes to out, and its standard output to output too.
func runAgent(agent container.Agent, command []string, proxy modelproxy.Proxy, output, out io.Writer) error {
	running, err := proxy.Start(out)
	if err != nil {
		return fmt.Errorf("act: %w", err)
	}
	agent.Sockets = []container.Socket{{Host: running.Socket, Path: modelproxy.AgentSocket}}
	agent.Env = append(slices.Clone(modelproxy.AgentEnv),
		// Claude Code's rules for git and pull requests: the agent has neither.
		"CLAUDE_CODE_DISABLE_GIT_INSTRUCTIONS=1",
		// A repository's CLAUDE.md files, which are for work outside the factory: the agent gets FACTORY.md.
		"CLAUDE_CODE_DISABLE_CLAUDE_MDS=1",
		// Otherwise a command that passes its time limit goes on in the background, and Claude Code
		// waits for it, up to 10 minutes, before it exits. With this it is stopped.
		"CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1")
	if err = agent.Run(io.MultiWriter(out, output), out, command...); err != nil {
		err = fmt.Errorf("act: the step's command: %w", err)
	}
	if stop := running.Stop(); stop != nil {
		err = errors.Join(err, fmt.Errorf("act: stopping the model proxy: %w", stop))
	}
	return err
}

// checkMachine checks that this user can't become root, so that an agent that escapes its container
// can't either. The job's setup removed what could (.github/actions/sandbox-setup/drop-root.sh).
func checkMachine() error {
	// -k: whatever sudo remembers of an earlier call doesn't count.
	if exec.Command("sudo", "-k", "-n", "true").Run() == nil {
		return errors.New("act: sudo is still available on this machine: the job's setup should have removed it")
	}
	// Reaching Docker is as good as root. It answers this only when it is reached.
	if exec.Command("docker", "version").Run() == nil {
		return errors.New("act: Docker is still available on this machine: the job's setup should have stopped it")
	}
	return nil
}

// asText calls print and keeps GitHub's runner from acting on what it writes to out, a job's log:
// the runner reads no workflow command from the first line here until the last, whose token nobody
// can know beforehand.
func asText(out io.Writer, print func() error) error {
	token := rand.Text()
	fmt.Fprintf(out, "::stop-commands::%s\n", token)
	// On a line of its own, even after an unfinished one.
	defer fmt.Fprintf(out, "\n::%s::\n", token)
	return print()
}

// open decrypts a file of the prepare job's artifact, which is in ARTIFACT_DIR.
func open(kms envelope.KMS, getenv func(string) string, name string) ([]byte, error) {
	sealed, err := os.ReadFile(filepath.Join(getenv("ARTIFACT_DIR"), name+".sealed"))
	if err != nil {
		return nil, err
	}
	data, err := envelope.Open(context.Background(), kms, sealed)
	if err != nil {
		return nil, fmt.Errorf("act: decrypting %s: %w", name, err)
	}
	return data, nil
}

// openCommit unpacks the step's commit in COMMIT_DIR if its SHA-256 is WORKSPACE_SHA256, the
// prepare job's output. The decrypted archive is never written to disk.
func openCommit(kms envelope.KMS, getenv func(string) string) error {
	packed, err := open(kms, getenv, "workspace.tar")
	if err != nil {
		return err
	}
	if got, want := fmt.Sprintf("%x", sha256.Sum256(packed)), getenv("WORKSPACE_SHA256"); got != want {
		return fmt.Errorf("act: the workspace's SHA-256 is %s, but the prepare job packed %s", got, want)
	}
	if err := workspace.Unpack(bytes.NewReader(packed), getenv("COMMIT_DIR")); err != nil {
		return fmt.Errorf("act: unpacking the workspace: %w", err)
	}
	return nil
}

// openDefinition gives the step's definition.
func openDefinition(kms envelope.KMS, getenv func(string) string) (definition.Definition, error) {
	data, err := open(kms, getenv, "definition.yaml")
	if err != nil {
		return definition.Definition{}, err
	}
	return definition.Parse(data)
}

// buildWorkspace fills WORKSPACE_DIR, an empty folder, with the files of the commit that d, the
// step's definition, opens, and gives the workspace group, WORKSPACE_GID. The folder is given to that group
// with the setgid bit, so everything made in it belongs to the group too.
func buildWorkspace(d definition.Definition, getenv func(string) string) (gid int, err error) {
	if gid, err = strconv.Atoi(getenv("WORKSPACE_GID")); err != nil {
		return 0, fmt.Errorf("act: WORKSPACE_GID: %w", err)
	}
	dir := getenv("WORKSPACE_DIR")
	if err := os.Chown(dir, -1, gid); err != nil {
		return 0, err
	}
	if err := os.Chmod(dir, 0o755|os.ModeSetgid); err != nil {
		return 0, err
	}
	return gid, workspace.Build(getenv("COMMIT_DIR"), dir, d)
}

// pullImage checks and pulls the agent's image that loom pins, and gives its name. The registry login it needs, with
// token, is in a folder of its own that is removed before it returns.
func pullImage(loom, token string, out io.Writer) (image string, err error) {
	if token == "" {
		return "", errors.New("PACKAGES_READ_TOKEN is empty: the organization secret of that name, which can read packages, isn't given to this job")
	}
	pin, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", "agent-image"))
	if err != nil {
		return "", err
	}
	login, err := os.MkdirTemp("", "registry-login-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(login)
	image = strings.TrimSpace(string(pin))
	registry, _, _ := strings.Cut(image, "/")
	// The registry goes by the token alone; the user name only has to be there.
	cmd := exec.Command("podman", "login", "--authfile", filepath.Join(login, "config.json"),
		"--username", "loom", "--password-stdin", registry)
	cmd.Stdin = strings.NewReader(token)
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("logging in to %s: %w", registry, err)
	}
	return image, container.Agent{Image: image, RegistryLogin: login}.Pull(out)
}
