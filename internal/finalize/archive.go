package finalize

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/tunnel49/loom/internal/definition"
)

// OpenSpecVersion is the version of OpenSpec that finalize archives a built change with. It is pinned in
// config/openspec, and is the one that loom's ci validates with (OPENSPEC_VERSION in .github/workflows/ci.yaml).
const OpenSpecVersion = "2.3.0"

// NotArchivedFile is where the first run leaves why the built change isn't archived, in RUNNER_TEMP, for the second
// run that opens the pull request. It holds no link and no closing keyword (defang).
const NotArchivedFile = "not-archived.md"

// changeName is what a change's name looks like: it is a folder's name in openspec/changes, and an argument.
var changeName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// unticked finds a task of a task list that isn't ticked.
var unticked = regexp.MustCompile(`^\s*[-*+]\s+\[ \]\s*(.*)$`)

// reference finds the number of an issue or pull request after a #.
var reference = regexp.MustCompile(`#(\d)`)

// notArchivedLimit is the most bytes of the reason that the pull request holds.
const notArchivedLimit = 4 << 10

// runOpenSpec archives the change in the folder openspec of work, a folder of its own, and gives what OpenSpec said.
// loom is the checkout of loom's main. It is a variable so that a test needs no container.
var runOpenSpec = containerOpenSpec

// archiveBuilt archives the change that the step built, if there is one, in the index of the checkout. It gives
// why it isn't archived, when it isn't: empty when it is, or when there is nothing to archive. Only an error that
// has nothing to do with the change fails the job.
func archiveBuilt(loom string, getenv func(string) string) (notArchived string, err error) {
	name, err := changeBuilt(getenv)
	if err != nil || name == "" || getenv("STEP") == definition.Propose || getenv("STEP") == definition.Record {
		return "", err
	}
	if !changeName.MatchString(name) {
		return "The change's name isn't a name that a change has, so it isn't archived.", nil
	}
	checkout := getenv("COMMIT_DIR")
	tasks := "openspec/changes/" + name + "/tasks.md"
	listed, err := gitOut(checkout, nil, "ls-files", "-z", "--", "openspec/changes/"+name)
	if err != nil {
		return "", err
	}
	if len(listed) == 0 {
		// The commit holds the change in the archive, or not at all: it stays as it is.
		return "", nil
	}
	data, err := gitOut(checkout, nil, "cat-file", "blob", ":"+tasks)
	if err != nil {
		return fmt.Sprintf("The change %s isn't archived: it has no task list.", name), nil
	}
	var open []string
	for line := range strings.Lines(string(data)) {
		if m := unticked.FindStringSubmatch(strings.TrimRight(line, "\r\n")); m != nil {
			open = append(open, "- [ ] "+m[1])
		}
	}
	if len(open) > 0 {
		return fmt.Sprintf("The change %s isn't archived: %d of its tasks aren't ticked:\n%s", name, len(open), strings.Join(open, "\n")), nil
	}
	work, err := os.MkdirTemp("", "archive-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	// The index holds the patch's changes; the working tree doesn't.
	files, err := gitOut(checkout, nil, "ls-files", "-z", "--", "openspec")
	if err != nil {
		return "", err
	}
	if _, err := gitOut(checkout, files, "checkout-index", "-z", "--stdin", "--prefix="+work+string(filepath.Separator)); err != nil {
		return "", err
	}
	said, err := runOpenSpec(loom, work, name)
	if err != nil {
		msg := strings.TrimSpace(said)
		if msg != "" {
			msg += "\n"
		}
		return fmt.Sprintf("The change %s isn't archived. OpenSpec's own message:\n%s%v", name, msg, err), nil
	}
	if _, err := gitOut(checkout, nil, "--work-tree="+work, "add", "--all", "--", "openspec"); err != nil {
		return "", err
	}
	return "", nil
}

// changeBuilt gives the name of the change that the step's issue names, which prepare handed on, or empty.
func changeBuilt(getenv func(string) string) (string, error) {
	if _, err := os.Stat(filepath.Join(getenv("ARTIFACT_DIR"), "change.md.sealed")); errors.Is(err, os.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	name, err := open(getenv, "change.md")
	return strings.TrimSpace(string(name)), err
}

// keepNotArchived leaves why the change isn't archived in RUNNER_TEMP for the second run, or removes what an earlier
// use of the folder left.
func keepNotArchived(getenv func(string) string, why string) error {
	path := filepath.Join(getenv("RUNNER_TEMP"), NotArchivedFile)
	if why == "" {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	return os.WriteFile(path, []byte(defang(why)), 0o600)
}

// defang makes text, which an agent or a package may have written, one that links and closes nothing, in a
// description or on the run page: no reference with #, no mention, no address. It is cut at notArchivedLimit.
func defang(s string) string {
	if len(s) > notArchivedLimit {
		cut := notArchivedLimit
		for cut > 0 && s[cut]&0xC0 == 0x80 {
			cut--
		}
		s = s[:cut] + "\n(cut)"
	}
	s = strings.NewReplacer("@", "@\u200b", "://", ":\u200b//").Replace(s)
	return reference.ReplaceAllString(s, "#\u200b$1")
}

// notArchivedSection is what the description says when the change isn't archived, with the reason in a code fence
// that it can't close, or empty.
func notArchivedSection(getenv func(string) string) string {
	data, err := os.ReadFile(filepath.Join(getenv("RUNNER_TEMP"), NotArchivedFile))
	if err != nil || strings.TrimSpace(string(data)) == "" {
		return ""
	}
	text := strings.TrimSpace(string(data))
	fence := strings.Repeat("`", max(3, longestBackticks(text)+1))
	return "\n## Not archived\nThe change that this pull request builds wasn't archived when it was opened. Unless a later commit here archived it, a person does after the merge (docs/conventions.md). Why:\n" +
		fence + "text\n" + text + "\n" + fence + "\n"
}

func longestBackticks(s string) int {
	longest, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}

// gitOut runs git in dir with stdin and gives its output; its error holds git's message.
func gitOut(dir string, stdin []byte, args ...string) ([]byte, error) {
	// --work-tree is an option of git, not of its command.
	var opts []string
	for len(args) > 0 && strings.HasPrefix(args[0], "--work-tree=") {
		opts, args = append(opts, args[0]), args[1:]
	}
	cmd := exec.Command("git", append(append([]string{"-C", dir}, opts...), args...)...)
	cmd.Stdin = bytes.NewReader(stdin)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// openSpecLimit is the longest that installing and running OpenSpec may take together, image pull included. The job
// has ten minutes, and a registry that stalls must not cost the pull request. It is a variable for the tests.
var openSpecLimit = 3 * time.Minute

// limited runs cmd, made with ctx, and gives its output; its error says when it was the limit that ended it.
func limited(ctx context.Context, cmd *exec.Cmd) (string, error) {
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if err != nil && ctx.Err() != nil {
		err = fmt.Errorf("stopped after the limit of %s: %w", openSpecLimit, err)
	}
	return string(out), err
}

var nodeImage = regexp.MustCompile(`(?m)^FROM (docker\.io/library/node:\S+@sha256:[0-9a-f]{64})\b`)

// containerOpenSpec runs `openspec archive <change> -y` on the folder openspec of work, in a container with no
// network, none of the job's environment and only that folder to write to. OpenSpec is installed on the host
// from config/openspec in loom, which pins it by integrity hash, with no install scripts.
func containerOpenSpec(loom, work, change string) (string, error) {
	containerfile, err := os.ReadFile(filepath.Join(loom, "images", "agent", "Containerfile"))
	if err != nil {
		return "", err
	}
	m := nodeImage.FindSubmatch(containerfile)
	if m == nil {
		return "", errors.New("images/agent/Containerfile names no node image by its digest")
	}
	install, err := os.MkdirTemp("", "openspec-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(install)
	for _, f := range []string{"package.json", "package-lock.json"} {
		data, err := os.ReadFile(filepath.Join(loom, "config", "openspec", f))
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(install, f), data, 0o644); err != nil {
			return "", err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), openSpecLimit)
	defer cancel()
	npm := exec.CommandContext(ctx, "npm", "ci", "--ignore-scripts", "--no-audit", "--no-fund")
	npm.Dir = install
	npm.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + install}
	if out, err := limited(ctx, npm); err != nil {
		return out, fmt.Errorf("npm ci: %w", err)
	}
	engine := "podman"
	if _, err := exec.LookPath(engine); err != nil {
		engine = "docker"
	}
	args := []string{"run", "--rm", "--network", "none", "--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--read-only", "--tmpfs", "/tmp", "--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())}
	if engine == "podman" {
		args = append(args, "--userns", "keep-id")
	}
	args = append(args,
		"--env", "OPENSPEC_TELEMETRY=0", "--env", "HOME=/tmp", "--env", "NO_COLOR=1",
		"--workdir", "/work",
		"--volume", filepath.Join(install, "node_modules")+":/opt/openspec/node_modules:ro",
		"--volume", filepath.Join(work, "openspec")+":/work/openspec",
		string(m[1]), "/opt/openspec/node_modules/.bin/openspec", "archive", change, "-y")
	cmd := exec.CommandContext(ctx, engine, args...)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + os.Getenv("HOME"), "XDG_RUNTIME_DIR=" + os.Getenv("XDG_RUNTIME_DIR")}
	out, err := limited(ctx, cmd)
	if err != nil {
		return out, fmt.Errorf("%s run: %w", engine, err)
	}
	return out, nil
}
