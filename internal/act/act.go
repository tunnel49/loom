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
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tunnel49/loom/internal/answer"
	"github.com/tunnel49/loom/internal/answers"
	"github.com/tunnel49/loom/internal/container"
	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/findings"
	"github.com/tunnel49/loom/internal/modelproxy"
	"github.com/tunnel49/loom/internal/patch"
	"github.com/tunnel49/loom/internal/prtext"
	"github.com/tunnel49/loom/internal/tasks"
	"github.com/tunnel49/loom/internal/testhook"
	"github.com/tunnel49/loom/internal/workspace"
)

// claude is the command that has Claude Code do what it reads on standard input, since an argument holds less than
// 128 KiB on Linux and an issue's discussion can be longer. It runs with system in place of its built-in
// system prompt and nobody there to ask: its container is what holds it, not its permissions. The four
// tools are those that make sense there. It prints each thing it does, as a line of JSON.
// For a step d whose result is findings or an answer, it has the model hand it back in its form, and leaves out the
// tools that change files.
// hook is the path in the container of the program that runs the step's tests, if there is one.
func claude(d definition.Definition, system, hook string) []string {
	model, tools := d.Model, "Bash,Edit,Read,Write"
	if model == "" {
		model = "sonnet"
	}
	var form []string
	switch d.Result {
	case definition.Findings:
		tools, form = "Bash,Read", []string{"--json-schema", findings.Schema}
	case definition.Answer:
		tools, form = "Bash,Read", []string{"--json-schema", answer.Schema}
	case definition.Tasks:
		tools, form = "Bash,Read", []string{"--json-schema", tasks.Schema}
	}
	// A fix hands back its report and its answers to the reviewers' threads in one form, and still changes files.
	if d.Answers {
		form = []string{"--json-schema", answers.Schema}
	}
	// A propose or a record hands back its report and the texts of its pull request in one form, and still changes files.
	if d.PullRequest {
		form = []string{"--json-schema", prtext.Schema}
	}
	command := []string{"claude", "-p", "--system-prompt", system, "--model", model, "--max-turns", "120",
		"--tools", tools, "--dangerously-skip-permissions",
		"--output-format", "stream-json", "--verbose"}
	if d.Result == definition.Findings {
		// A refusal then ends the run, instead of Claude Code going on with another model.
		command = append(command, "--settings", `{"switchModelsOnFlag":false}`)
	}
	if hook != "" && len(d.TestDirs()) > 0 {
		// The log then has what the hook writes to standard error, a line for each run of the tests.
		command = append(command, "--settings", hookSettings(hook, d.TestDirs()), "--include-hook-events")
	}
	if d.Effort != "" {
		command = append(command, "--effort", d.Effort)
	}
	return append(command, form...)
}

// hookPath is where the hook program is in the agent's container.
const hookPath = "/opt/loom/testhook"

// hookSettings are Claude Code's settings that run the hook program: once before the agent's first turn, to note the
// files, and when the agent says that it is done, which runs the tests and has the agent go on if some fail.
func hookSettings(hook string, folders []string) string {
	command := func(args ...string) []map[string]any {
		return []map[string]any{{"hooks": []map[string]any{{"type": "command", "command": strings.Join(append([]string{hook}, args...), " "), "timeout": 900}}}}
	}
	settings, _ := json.Marshal(map[string]any{"hooks": map[string]any{
		"SessionStart": command("session-start"),
		"Stop":         command(append([]string{"stop"}, folders...)...),
	}})
	return string(settings)
}

// hookGoCache is a build cache for buildHook to use instead of an empty one. Tests set it, so that they don't each compile
// the standard library; the program that is built is the same, and is a file of its own.
var hookGoCache string

// buildHook builds the hook program from loom's checkout, static and readable for every user, in a new folder that it
// gives. The caller removes the folder.
func buildHook(loom string, out io.Writer) (string, error) {
	dir, err := os.MkdirTemp("", "hook-")
	if err != nil {
		return "", err
	}
	// Nothing of the build is left on the machine but the program.
	cache, err := os.MkdirTemp("", "hook-cache-")
	if err != nil {
		return dir, err
	}
	defer os.RemoveAll(cache)
	goCache := filepath.Join(cache, "cache")
	if hookGoCache != "" {
		goCache = hookGoCache
	}
	cmd := exec.Command("go", "build", "-trimpath", "-o", filepath.Join(dir, "testhook"), "./cmd/testhook")
	cmd.Dir = loom
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOCACHE="+goCache, "GOPATH="+filepath.Join(cache, "path"),
		"GOFLAGS=-modcacherw", "GOTOOLCHAIN=local", "GOENV=off", "HOME="+cache)
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		return dir, fmt.Errorf("act: building the hook that runs the tests: %w", err)
	}
	if err := os.Chmod(dir, 0o755); err != nil {
		return dir, err
	}
	return dir, os.Chmod(filepath.Join(dir, "testhook"), 0o755)
}

// refused says whether output, what Claude Code printed, ends with a refusal of the model: its last line has the
// stop_reason refusal.
func refused(output []byte) bool {
	lines := bytes.Split(bytes.TrimSpace(output), []byte("\n"))
	var last struct {
		Type       string
		StopReason string `json:"stop_reason"`
	}
	return json.Unmarshal(lines[len(lines)-1], &last) == nil && last.Type == "result" && last.StopReason == "refusal"
}

// handedBack gives what the agent handed back in output, what Claude Code printed, in the form it was asked for: it is
// in its last line, which says how it ended. what names it in the error.
func handedBack(output []byte, what string) ([]byte, error) {
	var last struct {
		Type   string
		Output json.RawMessage `json:"structured_output"`
	}
	lines := bytes.Split(bytes.TrimSpace(output), []byte("\n"))
	if err := json.Unmarshal(lines[len(lines)-1], &last); err != nil || last.Type != "result" || len(last.Output) == 0 {
		return nil, fmt.Errorf("act: the agent stopped without handing back %s: its output is above in the log", what)
	}
	return last.Output, nil
}

// testsResult gives the result of the last run of the tests that ran by themselves, from output, what Claude Code printed: only from
// what it reports of the hook, a line of the type system and the subtype hook_response for the event Stop. What a command the agent ran
// printed is inside another line, and counts for nothing. A call that ran no tests has no result of its own: the run before it is still
// the last. A call that Claude Code stopped at the hook's time limit, or that ended in another way than success, leaves none, and
// the agent ends then. It says in out when a result can't be read.
func testsResult(output []byte, out io.Writer) (testhook.Result, bool) {
	var last testhook.Result
	var ok bool
	for line := range bytes.Lines(output) {
		var e struct {
			Type      string `json:"type"`
			Subtype   string `json:"subtype"`
			HookEvent string `json:"hook_event"`
			Outcome   string `json:"outcome"`
			Stderr    string `json:"stderr"`
		}
		if json.Unmarshal(line, &e) != nil || e.Type != "system" || e.Subtype != "hook_response" || e.HookEvent != "Stop" {
			continue
		}
		if e.Outcome != "success" {
			last, ok = testhook.Result{}, false
			continue
		}
		r, found, err := testhook.FromStderr(e.Stderr)
		if err != nil {
			fmt.Fprintf(out, "act: the result of the tests that the hook wrote can't be read: %v\n", err)
			last, ok = testhook.Result{}, false
		} else if found {
			last, ok = r, true
		}
	}
	return last, ok
}

// report gives the agent's report in output, what Claude Code printed: the result in its last line, if it
// ended well and left one.
func report(output []byte) []byte {
	lines := bytes.Split(bytes.TrimSpace(output), []byte("\n"))
	var last struct {
		Type    string
		IsError bool `json:"is_error"`
		Result  string
	}
	if json.Unmarshal(lines[len(lines)-1], &last) != nil || last.Type != "result" || last.IsError || strings.TrimSpace(last.Result) == "" {
		return nil
	}
	return []byte(last.Result)
}

// modelName is what a model's name looks like: they come from Claude Code's output and go on the run page and
// in the report.
var modelName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)

// switched is a model that went on with another's work after a refusal.
type switched struct{ from, to string }

// models gives the models that Claude Code says it used in output, its last line's modelUsage, in order of
// name, and the switches after a refusal that it printed, in order. Names that don't look like a model's are left out.
func models(output []byte) (used []string, switches []switched) {
	lines := bytes.Split(bytes.TrimSpace(output), []byte("\n"))
	for _, line := range lines {
		var l struct {
			Type, Subtype string
			Original      string `json:"original_model"`
			Fallback      string `json:"fallback_model"`
		}
		if json.Unmarshal(line, &l) == nil && l.Type == "system" && l.Subtype == "model_refusal_fallback" &&
			modelName.MatchString(l.Original) && modelName.MatchString(l.Fallback) {
			switches = append(switches, switched{l.Original, l.Fallback})
		}
	}
	var last struct {
		Type       string
		ModelUsage map[string]json.RawMessage `json:"modelUsage"`
	}
	if json.Unmarshal(lines[len(lines)-1], &last) == nil && last.Type == "result" {
		for name := range last.ModelUsage {
			if modelName.MatchString(name) {
				used = append(used, name)
			}
		}
		slices.Sort(used)
	}
	return used, switches
}

// switchSentence is what the report starts with for each switch: the same each time but for the models.
func switchSentence(s switched) string {
	return fmt.Sprintf("After a refusal, %s went on with the work of %s.", s.to, s.from)
}

// conventionsIntro introduces loom's conventions on issues in what the agent is told.
const conventionsIntro = "What a Story, a Task and a Change are, from the conventions of loom, the factory's own repository. They hold for this work, whichever repository it is in:"

// issueConventions gives the section "Issues" of docs/conventions.md in loom, a checkout of loom's main, from its heading to
// before the next heading of that level, or an error that says what is missing.
func issueConventions(loom string) (string, error) {
	data, err := os.ReadFile(filepath.Join(loom, "docs", "conventions.md"))
	if errors.Is(err, os.ErrNotExist) {
		return "", errors.New("act: the step asks for loom's conventions on issues, and loom's main has no docs/conventions.md")
	} else if err != nil {
		return "", err
	}
	var section []string
	found, fenced := false, false
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			fenced = !fenced
		}
		if !fenced && strings.HasPrefix(line, "## ") {
			if found {
				break
			}
			found = strings.TrimRight(line, " \t\r") == "## Issues"
		}
		if found {
			section = append(section, line)
		}
	}
	if !found {
		return "", errors.New(`act: the step asks for loom's conventions on issues, and docs/conventions.md on loom's main has no section "## Issues"`)
	}
	return strings.TrimRight(strings.Join(section, "\n"), "\n") + "\n", nil
}

// prompt is what the step's agent is told: its instructions, then the conventions, then what the repository's FACTORY.md
// says and the issue it works on, if any.
func prompt(instructions, conventions, factory, issue string) string {
	told := instructions
	if conventions != "" {
		told = strings.TrimRight(told, "\n") + "\n\n" + conventionsIntro + "\n\n" + conventions
	}
	if factory != "" {
		told = strings.TrimRight(told, "\n") + "\n\nAbout the repository, from its FACTORY.md:\n\n" + factory
	}
	if issue != "" {
		told = strings.TrimRight(told, "\n") + "\n\n" + issue
	}
	return told
}

// Main runs the job from loom, a checkout of loom's main, and gives its exit code. It leaves the
// patch of what the agent changed, with its report if it left one, or its findings or its answer, encrypted, in UPLOAD_DIR. Its messages and those of the
// programs it runs go to out, some at the same time.
func Main(loom string, getenv func(string) string, out io.Writer) int {
	if err := run(loom, getenv, out); err != nil {
		fmt.Fprintf(out, "::error::%s\n", escapeData(err.Error()))
		return 1
	}
	return 0
}

func run(loom string, getenv func(string) string, out io.Writer) error { //nolint:gocognit // older than the limit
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
	var conventions string
	if d.IssueConventions {
		if conventions, err = issueConventions(loom); err != nil {
			return err
		}
	}
	issue, err := open(kms, getenv, "issue.md")
	if err != nil {
		return err
	}
	format, err := open(kms, getenv, "object-format")
	if err != nil {
		return err
	}
	// The keys for the result and the report are wrapped now: the sign-in to Google Cloud runs out after five
	// minutes, and the agent may work longer. They stay in this process's memory until they are used, and the
	// job makes no call to Cloud KMS after the agent starts.
	resultKey, err := envelope.NewKey(context.Background(), kms)
	if err != nil {
		return fmt.Errorf("act: preparing the key for the result: %w", err)
	}
	// A step that hands back findings or an answer has no report.
	var reportKey, answersKey, textsKey *envelope.Key
	if d.Result == "" {
		if reportKey, err = envelope.NewKey(context.Background(), kms); err != nil {
			return fmt.Errorf("act: preparing the key for the report: %w", err)
		}
	}
	if d.Answers {
		if answersKey, err = envelope.NewKey(context.Background(), kms); err != nil {
			return fmt.Errorf("act: preparing the key for the answers: %w", err)
		}
	}
	if d.PullRequest {
		if textsKey, err = envelope.NewKey(context.Background(), kms); err != nil {
			return fmt.Errorf("act: preparing the key for the texts of the pull request: %w", err)
		}
	}
	// The result of the tests, for a step whose agent has them run.
	var testsKey *envelope.Key
	if d.Result == "" && len(d.TestDirs()) > 0 {
		if testsKey, err = envelope.NewKey(context.Background(), kms); err != nil {
			return fmt.Errorf("act: preparing the key for the result of the tests: %w", err)
		}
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
	switch d.Result {
	case definition.Findings:
		resultName, promptName = "findings", "prompt-findings.md"
	case definition.Answer:
		resultName, promptName = "answer", "prompt-answer.md"
	case definition.Tasks:
		resultName, promptName = "tasks", "prompt-tasks.md"
	}
	system, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", promptName))
	if err != nil {
		return err
	}
	image, err := pullImage(loom, d.ImageFile(), getenv("PACKAGES_READ_TOKEN"), out)
	if err != nil {
		return err
	}
	if err := errors.Join(patch.Pull(out), modelproxy.Pull(out)); err != nil {
		return err
	}
	dir := getenv("WORKSPACE_DIR")
	agent := container.Agent{Runtime: getenv("RUNSC"), Image: image, Workspace: dir, WorkspaceGID: gid}
	var hook string
	if len(d.TestDirs()) > 0 {
		folder, err := buildHook(loom, out)
		if folder != "" {
			defer os.RemoveAll(folder)
		}
		if err != nil {
			return err
		}
		agent.ReadOnly = []container.Mount{{Host: filepath.Join(folder, "testhook"), Path: hookPath}}
		hook = hookPath
	}
	var handOn []byte
	var form answers.Form
	var texts prtext.Form
	var output bytes.Buffer
	var agentErr error
	// Anthropic's address and authority are only set in tests.
	proxy := modelproxy.Proxy{Token: getenv("CLAUDE_CODE_OAUTH_TOKEN"), Address: getenv("ANTHROPIC_ADDRESS"), CA: getenv("ANTHROPIC_CA")}
	// What the agent is told holds the issue's text. The proxy's log and the patch's container can name paths
	// the agent chose.
	err = asText(out, func() (err error) {
		told := prompt(d.Instructions, conventions, string(factory), string(issue))
		fmt.Fprintf(out, "What the agent is told:\n\n%s\n", told)
		agent.Stdin = told
		runErr := runAgent(agent, claude(d, string(system), hook), proxy, &output, out)
		if d.Result == definition.Findings && refused(output.Bytes()) {
			agentErr = errors.New("refused")
			return fmt.Errorf("act: the model %s refused the request: the review is not handed back by another model", d.Model)
		}
		if runErr != nil {
			agentErr = runErr
			return runErr
		}
		switch d.Result {
		case definition.Findings:
			handOn, err = handedBack(output.Bytes(), "a list of findings")
			return err
		case definition.Answer:
			handOn, err = handedBack(output.Bytes(), "an answer")
			return err
		case definition.Tasks:
			handOn, err = handedBack(output.Bytes(), "Tasks")
			return err
		}
		if d.Answers {
			given, err := handedBack(output.Bytes(), "its report and its answers")
			if err != nil {
				return err
			}
			if form, err = answers.Parse(given); err != nil {
				return fmt.Errorf("act: %w", err)
			}
		}
		if d.PullRequest {
			given, err := handedBack(output.Bytes(), "its report and the texts for the pull request")
			if err != nil {
				return err
			}
			if texts, err = prtext.Parse(given); err != nil {
				return fmt.Errorf("act: %w", err)
			}
		}
		handOn, err = patch.Diff(agent.Runtime, string(format), view, dir, out)
		return err
	})
	// Outside the text: the runner acts on these lines.
	ended := parseEnd(output.Bytes())
	if ended.figures != "" {
		fmt.Fprintf(out, "::notice title=The agent's run::%s\n", escapeData(ended.figures))
	} else {
		fmt.Fprintln(out, "Claude Code gave no figures of the agent's run.")
	}
	if limits := parseLimits(output.Bytes()); limits != "" {
		fmt.Fprintf(out, "::notice title=Claude's limits::%s\n", escapeData(limits))
	} else {
		fmt.Fprintln(out, "Claude Code gave no limits.")
	}
	used, switches := models(output.Bytes())
	if len(used) > 0 {
		fmt.Fprintf(out, "::notice title=Models that answered::%s\n", escapeData(strings.Join(used, ", ")))
	} else {
		fmt.Fprintln(out, "Claude Code named no models.")
	}
	var sentences []string
	for _, s := range switches {
		fmt.Fprintf(out, "::warning title=Another model went on after a refusal::%s\n", escapeData(switchSentence(s)))
		sentences = append(sentences, switchSentence(s))
	}
	if agentErr != nil {
		if sentence := limitSentence(output.Bytes()); sentence != "" {
			err = fmt.Errorf("%w: %s", err, sentence)
		}
	}
	if agentErr != nil && ended.reason != "" {
		err = fmt.Errorf("%w: Claude Code says: %s", err, ended.reason)
	}
	if err != nil {
		return err
	}
	sealed, err := resultKey.Seal(handOn)
	if err != nil {
		return fmt.Errorf("act: encrypting the %s: %w", resultName, err)
	}
	// The reason that prepare found goes on as it is: the agent never touches it.
	reason, err := os.ReadFile(filepath.Join(getenv("ARTIFACT_DIR"), "reason.md.sealed"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// So does the name of the change that the step builds, for finalize.
	change, err := os.ReadFile(filepath.Join(getenv("ARTIFACT_DIR"), "change.md.sealed"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// So does the approved change that prepare put in, for finalize to put in again.
	// A failure of it is the job's at the end, after the rest is written: the job fails, and its upload is not used.
	approved, approvedErr := os.ReadFile(filepath.Join(getenv("ARTIFACT_DIR"), "approved-change.sealed"))
	if errors.Is(approvedErr, os.ErrNotExist) {
		approvedErr = nil
	}
	// So does the address of the newest comment that the agent was told, for an answer.
	readTo, err := os.ReadFile(filepath.Join(getenv("ARTIFACT_DIR"), "read-to.md.sealed"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// Both are encrypted before either is written: when one can't be, nothing is uploaded.
	var sealedReport []byte
	said := report(output.Bytes())
	var sealedAnswers []byte
	if d.Answers {
		// The report is a part of the form, and the last thing the agent said is its JSON.
		said = nil
		if strings.TrimSpace(form.Report) != "" {
			said = []byte(form.Report)
		}
		list, err := json.Marshal(append([]answers.Answer{}, form.Answers...))
		if err != nil {
			return err
		}
		if sealedAnswers, err = answersKey.Seal(list); err != nil {
			return fmt.Errorf("act: encrypting the answers: %w", err)
		}
	}
	var sealedTests []byte
	if testsKey != nil {
		if tested, ok := testsResult(output.Bytes(), out); ok {
			// A result that can't be written or sealed is none: the pull request doesn't need it.
			given, _ := json.Marshal(tested)
			sealedTests, _ = testsKey.Seal(given)
		}
	}
	var sealedTexts []byte
	if d.PullRequest {
		said = nil
		if strings.TrimSpace(texts.Report) != "" {
			said = []byte(texts.Report)
		}
		if texts.Texts != nil {
			given, err := json.Marshal(texts.Texts)
			if err != nil {
				return err
			}
			if sealedTexts, err = textsKey.Seal(given); err != nil {
				return fmt.Errorf("act: encrypting the texts of the pull request: %w", err)
			}
		}
	}
	if len(sentences) > 0 {
		said = []byte(strings.TrimSpace(strings.Join(sentences, "\n") + "\n\n" + string(said)))
	}
	if said != nil && d.Result == "" {
		if sealedReport, err = reportKey.Seal(said); err != nil {
			return fmt.Errorf("act: encrypting the report: %w", err)
		}
	}
	if sealedReport != nil {
		if err := os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), "report.sealed"), sealedReport, 0o644); err != nil {
			return err
		}
	}
	if sealedTests != nil {
		if err := os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), "tests.sealed"), sealedTests, 0o644); err != nil {
			return err
		}
	}
	if sealedTexts != nil {
		if err := os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), "texts.sealed"), sealedTexts, 0o644); err != nil {
			return err
		}
	}
	if sealedAnswers != nil {
		if err := os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), "answers.sealed"), sealedAnswers, 0o644); err != nil {
			return err
		}
	}
	if reason != nil {
		if err := os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), "reason.md.sealed"), reason, 0o644); err != nil {
			return err
		}
	}
	if change != nil {
		if err := os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), "change.md.sealed"), change, 0o644); err != nil {
			return err
		}
	}
	if approved != nil {
		approvedErr = os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), "approved-change.sealed"), approved, 0o644)
	}
	if readTo != nil {
		if err := os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), "read-to.md.sealed"), readTo, 0o644); err != nil {
			return err
		}
	}
	return errors.Join(approvedErr, os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), resultName+".sealed"), sealed, 0o644))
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
		"CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1",
		// How often Claude Code gives back what doesn't fit the form (--json-schema) before it ends with an error, and all
		// the agent made is lost. Without this it is 5.
		"MAX_STRUCTURED_OUTPUT_RETRIES=20")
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

// pullImage checks and pulls the agent's image that loom pins in the file of config/sandbox, and gives its name. The registry login it needs, with
// token, is in a folder of its own that is removed before it returns.
func pullImage(loom, file, token string, out io.Writer) (image string, err error) {
	if token == "" {
		return "", errors.New("PACKAGES_READ_TOKEN is empty: the organization secret of that name, which can read packages, isn't given to this job")
	}
	pin, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", file))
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

// escapeData writes text as the data of a workflow command: a line break or a percent sign in it
// can't end the command or start another.
func escapeData(text string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(text)
}

// end is how Claude Code says it ended, from the last line of its output.
type end struct {
	figures string // the turns, time, tokens and cost, in words; empty if it gave none
	reason  string // why it failed, if it says
}

// parseEnd reads the last line of output, Claude Code's.
func parseEnd(output []byte) end {
	lines := bytes.Split(bytes.TrimSpace(output), []byte("\n"))
	var last struct {
		Type    string
		IsError bool     `json:"is_error"`
		Turns   *int     `json:"num_turns"`
		Millis  *float64 `json:"duration_ms"`
		Cost    *float64 `json:"total_cost_usd"`
		Result  string
		Errors  []string
	}
	var raw struct {
		Usage *struct {
			Input   *int64 `json:"input_tokens"`
			Created int64  `json:"cache_creation_input_tokens"`
			Read    *int64 `json:"cache_read_input_tokens"`
			Output  *int64 `json:"output_tokens"`
		}
	}
	line := lines[len(lines)-1]
	if json.Unmarshal(line, &last) != nil || last.Type != "result" || json.Unmarshal(line, &raw) != nil {
		return end{}
	}
	var e end
	if last.IsError {
		e.reason = strings.TrimSpace(strings.Join(last.Errors, "\n"))
		if e.reason == "" {
			e.reason = strings.TrimSpace(last.Result)
		}
	}
	u := raw.Usage
	if last.Turns == nil || last.Millis == nil || last.Cost == nil || u == nil || u.Input == nil || u.Read == nil || u.Output == nil {
		return e
	}
	e.figures = fmt.Sprintf("%d turns, %.0f seconds, %s input tokens and %s read from the cache, %s output tokens, $%.2f",
		*last.Turns, *last.Millis/1000, thousands(*u.Input+u.Created), thousands(*u.Read), thousands(*u.Output), *last.Cost)
	return e
}

// parseLimits says how much of the 5-hour and the weekly limit is used and when each resets, as the last
// rate_limit_event line of output gives each of them. It is empty when there is none that can be read. The
// events' "unifiedWindows" aren't documented by Anthropic, so whatever doesn't fit is left out.
func parseLimits(output []byte) string {
	type window struct{ used, resets float64 }
	found := map[string]window{}
	names := []struct{ key, label string }{{"five_hour", "5-hour limit"}, {"seven_day", "weekly limit"}}
	for line := range bytes.SplitSeq(output, []byte("\n")) {
		var event struct {
			Type string
			Info struct {
				Windows map[string]json.RawMessage `json:"unifiedWindows"`
			} `json:"rate_limit_info"`
		}
		if json.Unmarshal(line, &event) != nil || event.Type != "rate_limit_event" {
			continue
		}
		for _, n := range names {
			var w struct {
				Used   *float64 `json:"utilization"`
				Resets *float64 `json:"resetsAt"`
			}
			if json.Unmarshal(event.Info.Windows[n.key], &w) != nil || w.Used == nil || w.Resets == nil ||
				*w.Used < 0 || *w.Used > 1e6 || *w.Resets < 0 || *w.Resets > 1e11 {
				continue
			}
			found[n.key] = window{*w.Used, *w.Resets}
		}
	}
	var parts []string
	for _, n := range names {
		if w, ok := found[n.key]; ok {
			parts = append(parts, fmt.Sprintf("%s: %.0f%% used, resets %s UTC", n.label, w.used*100,
				time.Unix(int64(w.resets), 0).UTC().Format("2006-01-02 15:04")))
		}
	}
	return strings.Join(parts, "; ")
}

// limitSentence says that Claude's limit stopped the agent, and until when, if the last rate_limit_event line of
// output, Claude Code's, is a refusal. It is empty otherwise. The time is the line's resetsAt, in UTC; it is left out
// when the line has none or none that is a number.
func limitSentence(output []byte) string {
	type info struct {
		Status string
		// Overage is whether the subscription's extra usage pays, with which Claude Code works on after a refusal.
		Overage bool            `json:"isUsingOverage"`
		Resets  json.RawMessage `json:"resetsAt"`
	}
	var last *info
	for line := range bytes.SplitSeq(output, []byte("\n")) {
		var event struct {
			Type string
			Info info `json:"rate_limit_info"`
		}
		if json.Unmarshal(line, &event) == nil && event.Type == "rate_limit_event" {
			last = &event.Info
		}
	}
	if last == nil || last.Status != "rejected" || last.Overage {
		return ""
	}
	var resets float64
	if string(last.Resets) == "null" || json.Unmarshal(last.Resets, &resets) != nil || resets < 0 || resets > 1e11 {
		return "Claude's limit is used up."
	}
	return "Claude's limit is used up until " + time.Unix(int64(resets), 0).UTC().Format("2006-01-02T15:04:05Z") + "."
}

// thousands writes n with a comma between each three digits.
func thousands(n int64) string {
	s := strconv.FormatInt(n, 10)
	for i := len(s) - 3; i > 0 && s[i-1] != '-'; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
