// Package finalize is the last job of a sandboxed step (docs/sandbox.md, "Three jobs, three VMs"):
// it checks what the act job handed back, a patch against the step's definition or the form of findings, and
// opens a pull request with a patch when the step works on an issue.
package finalize

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/checks"
	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/findings"
	"github.com/tunnel49/loom/internal/result"
)

// Main runs the job from loom, a checkout of loom's main, and gives its exit code. For a step whose result is
// a patch, it checks the one in ARTIFACT_DIR on COMMIT_DIR, a checkout of the commit that step STEP worked on,
// and leaves its changes in the index there. For one whose result is findings, it checks their form and leaves
// how many there are in UPLOAD_DIR as review.json, for a later workflow. The job output result says which it was.
// What it found goes to out as one annotation, which GitHub shows on the run page.
func Main(loom string, getenv func(string) string, out io.Writer) int {
	shown, err := check(loom, getenv)
	if err != nil {
		annotate(out, "error", err.Error())
		return 1
	}
	annotate(out, "notice", shown)
	return 0
}

// check gives what the run page shows of the step's result, if it passes.
func check(loom string, getenv func(string) string) (string, error) {
	// Findings from an earlier use of the folder are not taken for this run's.
	if dir := getenv("RUNNER_TEMP"); dir != "" {
		if err := os.Remove(filepath.Join(dir, FindingsFile)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	data, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", getenv("STEP")+".yaml"))
	if err != nil {
		return "", err
	}
	d, err := definition.Parse(data)
	if err != nil {
		return "", err
	}
	kind := "patch"
	if d.Result == definition.Findings {
		kind = "findings"
	}
	handed, err := open(getenv, kind)
	if err != nil {
		return "", err
	}
	var shown string
	if d.Result != definition.Findings {
		if err := keepReport(getenv); err != nil {
			return "", err
		}
		if err := keepReason(getenv); err != nil {
			return "", err
		}
		if err := keepAnswers(getenv, d); err != nil {
			return "", err
		}
	}
	if d.Result == definition.Findings {
		shown, err = checkFindings(getenv, handed, d.Discussion)
	} else {
		shown, err = checkPatch(d, getenv, handed)
	}
	if err != nil {
		return "", err
	}
	if d.Result != definition.Findings {
		why, err := archiveBuilt(loom, getenv)
		if err != nil {
			return "", err
		}
		if err := keepNotArchived(getenv, why); err != nil {
			return "", err
		}
		if why != "" {
			shown += "\n\n" + defang(why)
		}
	}
	outputs, err := os.OpenFile(getenv("GITHUB_OUTPUT"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return "", err
	}
	_, err = outputs.WriteString("result=" + kind + "\n")
	return shown, errors.Join(err, outputs.Close())
}

// ReportFile is where the first run leaves the agent's report, decrypted, in RUNNER_TEMP, for the second run
// that opens the pull request: it has no key. The folder is emptied when the job ends.
const ReportFile = "agent-report.md"

// keepReport decrypts the agent's report, if the act job handed one on, into RUNNER_TEMP.
func keepReport(getenv func(string) string) error {
	path := filepath.Join(getenv("RUNNER_TEMP"), ReportFile)
	if _, err := os.Stat(filepath.Join(getenv("ARTIFACT_DIR"), "report.sealed")); errors.Is(err, os.ErrNotExist) {
		// No report from an earlier use of the folder is taken for this one.
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	} else if err != nil {
		return err
	}
	report, err := open(getenv, "report")
	if err != nil {
		return err
	}
	return os.WriteFile(path, report, 0o600)
}

// ReasonFile is where the first run leaves the reason that the pull request gives, decrypted, in RUNNER_TEMP, for
// the second run, like ReportFile.
const ReasonFile = "reason.md"

// keepReason decrypts the reason, if the act job handed one on, into RUNNER_TEMP.
func keepReason(getenv func(string) string) error {
	path := filepath.Join(getenv("RUNNER_TEMP"), ReasonFile)
	if _, err := os.Stat(filepath.Join(getenv("ARTIFACT_DIR"), "reason.md.sealed")); errors.Is(err, os.ErrNotExist) {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	} else if err != nil {
		return err
	}
	reason, err := open(getenv, "reason.md")
	if err != nil {
		return err
	}
	return os.WriteFile(path, reason, 0o600)
}

// open decrypts what the act job handed back, a patch or findings.
func open(getenv func(string) string, kind string) ([]byte, error) {
	kms, err := envelope.FromSettings(getenv)
	if err != nil {
		return nil, err
	}
	sealed, err := os.ReadFile(filepath.Join(getenv("ARTIFACT_DIR"), kind+".sealed"))
	if err != nil {
		return nil, err
	}
	data, err := envelope.Open(context.Background(), kms, sealed)
	if err != nil {
		return nil, fmt.Errorf("finalize: decrypting the %s: %w", kind, err)
	}
	return data, nil
}

// checkPatch gives the files the patch changes, if the step may change them.
func checkPatch(d definition.Definition, getenv func(string) string, patch []byte) (string, error) {
	r, err := result.Check(d, getenv("COMMIT_DIR"), patch)
	if err != nil {
		return "", err
	}
	if r.Passed() {
		if err := runChecks(d, getenv("COMMIT_DIR"), r.Changed); err != nil {
			return "", err
		}
	}
	switch {
	case r.Passed() && getenv("STEP") == definition.Propose:
		if err := result.OneChange(r.Changed); err != nil {
			return "", fmt.Errorf("the patch is rejected: %w", err)
		}
		return fmt.Sprintf("The patch is within the policy of step %s. It changes:\n%s", getenv("STEP"), list(r.Changed)), nil
	case r.Passed():
		return fmt.Sprintf("The patch is within the policy of step %s. It changes:\n%s", getenv("STEP"), list(r.Changed)), nil
	case r.Refused != "":
		return "", fmt.Errorf("the patch is rejected: it can't be applied to the step's commit: %s", r.Refused)
	case len(r.Outside) > 0:
		return "", fmt.Errorf("the patch is rejected: the policy of step %s doesn't allow a change to:\n%s", getenv("STEP"), list(r.Outside))
	}
	return "", errors.New("the patch changes nothing: the agent's report, at the end of its output in the act job's log, may say why")
}

// runChecks evaluates the rules of the step's checks over the lines of the changed files, after the policy has
// passed, and fails with the message of every rule that didn't pass.
func runChecks(d definition.Definition, checkout string, changed []string) error {
	if len(d.Checks.Rules) == 0 {
		return nil
	}
	before, after := checks.Facts{}, checks.Facts{}
	if of, ok := d.LinesOf(); ok {
		b, a, err := result.Lines(checkout, of, changed)
		if err != nil {
			return err
		}
		before["lines"], after["lines"] = linesFact(b), linesFact(a)
	}
	rules := make([]checks.Rule, len(d.Checks.Rules))
	for i, r := range d.Checks.Rules {
		rules[i] = checks.Rule{Rule: r.Rule, Message: r.Message}
	}
	failed := checks.Run(rules, before, after)
	if len(failed) == 0 {
		return nil
	}
	var shown []string
	for _, f := range failed {
		line := "- " + f.Message
		if f.Problem != "" {
			line += " (" + f.Problem + ")"
		}
		shown = append(shown, line)
	}
	return fmt.Errorf("the patch is rejected: %d of the step's rules didn't pass:\n%s", len(failed), strings.Join(shown, "\n"))
}

// linesFact gives lines as CEL reads a map of lists.
func linesFact(lines map[string][]string) map[string]any {
	out := make(map[string]any, len(lines))
	for p, l := range lines {
		out[p] = l
	}
	return out
}

// checkFindings gives the findings of a review of COMMIT that need a person, and leaves the count of all of them
// for a later workflow.
func checkFindings(getenv func(string) string, handed []byte, discussion bool) (string, error) {
	found, err := findings.Parse(handed)
	if err != nil {
		return "", err
	}
	count := findings.CountOf(found)
	handOn, err := json.Marshal(struct {
		Repository string `json:"repository"`
		Step       string `json:"step"`
		Commit     string `json:"commit"`
		Discussion bool   `json:"discussion"`
		findings.Count
	}{getenv("REPOSITORY"), getenv("STEP"), getenv("COMMIT"), discussion, count})
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), "review.json"), append(handOn, '\n'), 0o644); err != nil {
		return "", err
	}
	if dir := getenv("RUNNER_TEMP"); dir != "" {
		kept, err := json.Marshal(KeptFindings{getenv("REPOSITORY"), getenv("COMMIT"), getenv("STEP"), found})
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(dir, FindingsFile), kept, 0o600); err != nil {
			return "", err
		}
	}
	had := "The reviewer had not been given the Task's discussion."
	if discussion {
		had = "The reviewer had the Task's discussion."
	}
	if len(found) == 0 {
		return "The review found nothing. " + had, nil
	}
	shown := fmt.Sprintf("The review found %d block, %d soon and %d note. %s", count.Block, count.Soon, count.Note, had)
	for _, f := range found {
		if f.Weight != "note" {
			shown += fmt.Sprintf("\n\n%s: %s\n%s", f.Weight, f.Place, f.Problem)
		}
	}
	return shown, nil
}

// list gives the paths, one per line and quoted: the agent chose them.
func list(paths []string) string {
	lines := make([]string, len(paths))
	for i, p := range paths {
		lines[i] = fmt.Sprintf("%q", p)
	}
	return strings.Join(lines, "\n")
}

// annotation escapes text as GitHub reads it in a workflow command: all of it is on the run page,
// and no line of it is a command of its own.
var annotation = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")

// annotate prints text as a GitHub workflow command that puts it on the run page.
func annotate(out io.Writer, command, text string) {
	fmt.Fprintf(out, "::%s::%s\n", command, annotation.Replace(text))
}
