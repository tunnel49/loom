package prepare_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

const (
	approvedTitle  = "Count the words"
	approvedText   = "Count them as wc does.\r\n\r\n## Change\r\n\r\ncount-words\r\n"
	approvedChange = "`openspec/specs/count/spec.md`\r\n\r\n```\r\n### Requirement: Words are counted\r\n```\r\n"
)

// edited is the issue as someone without Write in loom left it after the approval.
func edited() githubtest.Issue {
	return githubtest.Issue{Title: "Count the lines", Body: "Only the lines, please.", Author: "ada", Editor: "eve", EditedOn: "2026-12-05", Comments: []githubtest.Text{say("wren", "Not with -w.", 1)}}
}

// signedEnv gives the environment for a step that needs a signed copy: files hold the approved text and change; an empty change is none.
func signedEnv(t *testing.T, change string) map[string]string {
	t.Helper()
	dir := t.TempDir()
	env := map[string]string{"SIGNATURE_NEEDED": "true", "SIGNED_TITLE": approvedTitle, "SIGNED_FILE": filepath.Join(dir, "text.md")}
	if err := os.WriteFile(env["SIGNED_FILE"], []byte(approvedText), 0o600); err != nil {
		t.Fatal(err)
	}
	if change != "" {
		env["SIGNED_CHANGE"] = filepath.Join(dir, "change.md")
		if err := os.WriteFile(env["SIGNED_CHANGE"], []byte(change), 0o600); err != nil {
			t.Fatal(err)
		}
		env["PUT_CHANGE"] = putProgram(t, "")
	}
	return env
}

const wantHeader = "The Task to work on, tunnel49/loom-e2e#7, as it was approved:\n\n# " + approvedTitle + "\n\n" + approvedText + "\n\n"
const wantChangeHeader = "The Task's change to the specifications, as it was approved."

func checkApproved(t *testing.T, got string) {
	t.Helper()
	if !strings.HasPrefix(got, wantHeader+wantChangeHeader) || !strings.Contains(got, "\n\n"+approvedChange) {
		t.Errorf("the agent is told %q, want the approved title, text and change character for character", got)
	}
	for _, edit := range []string{"lines", "please"} {
		if strings.Contains(got, edit) {
			t.Errorf("the agent is told %q of the edited issue", edit)
		}
	}
}

// Scenario: The title and the text were edited (spec signed-builds).
// Scenario: Someone without Write was the last to edit (spec signed-builds): eve edited, and the step runs.
// Scenario: The title of the pull request (spec signed-builds): the title output is the approved one.
func TestSignedTaskEditedAfterApproval(t *testing.T) {
	for _, step := range []string{"implement", "review", "review-with-history"} {
		t.Run(step, func(t *testing.T) {
			env := signedEnv(t, approvedChange)
			env["STEP"], env["REPOSITORY"], env["ISSUE"] = step, "tunnel49/loom-e2e", "7"
			env["GITHUB_REPOSITORY"], env["GH_TOKEN"], env["GITHUB_API_URL"] = "tunnel49/loom", githubtest.Token, githubtest.GitHub(t, edited(), roles)
			kms := envelopetest.CloudKMS(t, "", 0)
			j := runOn(t, kms, stepsFile, commitFiles, env)
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			checkApproved(t, string(open(t, kms, j, "issue.md.sealed")))
			if want := "issue-title=" + approvedTitle + "\n"; !strings.Contains(j.outputs, want) {
				t.Errorf("job outputs = %q, want %q", j.outputs, want)
			}
		})
	}
}

// Scenario: A fix of a signed Task (spec signed-builds).
func TestSignedFix(t *testing.T) {
	env := signedEnv(t, approvedChange)
	onMain := edited()
	onMain.Compare = &githubtest.Compare{MergeBase: func(commit string) string { return commit }}
	j, read, _ := fixingWith(t, map[string]string{"internal/run.go": "package run\n"}, "7", onMain, func(p *githubtest.Pull) {
		p.Comments = []githubtest.Text{{Body: "Handle empty input.", Author: "wren", At: after1}}
	}, env)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := read("issue.md.sealed")
	checkApproved(t, got)
	if !strings.Contains(got, "wren wrote this comment:\n\nHandle empty input.") || strings.Index(got, "wren wrote") < strings.Index(got, approvedChange) {
		t.Errorf("the agent is told %q, want the comment after the approved Task", got)
	}
}

// Scenario: A signed Task with a discussion (spec agent-sandbox).
func TestSignedTaskWithDiscussion(t *testing.T) {
	env := signedEnv(t, approvedChange)
	j, kms := onDiscussion(t, asking, commitFiles, edited(), env)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := string(open(t, kms, j, "issue.md.sealed"))
	checkApproved(t, got)
	if strings.Count(got, approvedTitle) != 1 || strings.Count(got, "Count them as wc does.") != 1 || strings.Count(got, approvedChange) != 1 {
		t.Errorf("the agent is told %q, want title, text and change once each", got)
	}
	if !strings.Contains(got, "wren wrote this comment ("+url(0)+"):\n\nNot with -w.") ||
		!strings.Contains(got, "The Task's title and text above are those that were approved.") || strings.Contains(got, "last written 2026") {
		t.Errorf("the agent is told %q", got)
	}
}

// Scenario: A discussion that can't be read (spec agent-sandbox): of a signed Task, GitHub's own message is in the log.
func TestSignedDiscussionCantBeRead(t *testing.T) {
	issue := edited()
	issue.Comments, issue.CommentsRefusal = nil, "Resource not accessible by integration"
	j, _ := onDiscussion(t, asking, commitFiles, issue, signedEnv(t, approvedChange))
	if j.code == 0 || len(j.upload) != 0 || !strings.Contains(j.log, "Resource not accessible by integration") {
		t.Errorf("exit code %d, %d files to upload, log %q; want a failure with GitHub's message", j.code, len(j.upload), j.log)
	}
}

// Scenario: A signed Task without a change (spec signed-builds).
func TestSignedTaskWithoutChange(t *testing.T) {
	j, kms := onDiscussion(t, stepsFile, commitFiles, edited(), signedEnv(t, ""))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if want, got := wantHeader+"The Task changes no specification.\n", string(open(t, kms, j, "issue.md.sealed")); got != want {
		t.Errorf("the agent is told %q, want %q", got, want)
	}
}

// Scenario: The approved text names an OpenSpec change (spec signed-builds).
func TestSignedTextNamesAChange(t *testing.T) {
	env := signedEnv(t, approvedChange)
	env["STEP"] = "implement"
	j, kms := onDiscussion(t, stepsFile, countWords, edited(), env)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := string(open(t, kms, j, "issue.md.sealed"))
	checkApproved(t, got)
	if strings.Contains(got, "openspec/changes/count-words") {
		t.Errorf("the agent is told of the files of the change: %q", got)
	}
	for _, name := range []string{"change.md.sealed", "reason.md.sealed"} {
		if _, ok := j.upload[name]; ok {
			t.Errorf("the job uploads %s, which the OpenSpec change that the text names would give", name)
		}
	}
	if def := string(open(t, kms, j, "definition.yaml.sealed")); def != stepsFile {
		t.Errorf("definition = %q, want it as it is on main", def)
	}
}

// Scenario: No signed copy (spec signed-builds).
func TestNoSignedCopy(t *testing.T) {
	for name, change := range map[string]func(map[string]string){
		"no file":      func(e map[string]string) { delete(e, "SIGNED_FILE") },
		"no title":     func(e map[string]string) { delete(e, "SIGNED_TITLE") },
		"unreadable":   func(e map[string]string) { e["SIGNED_FILE"] += ".gone" },
		"change gone":  func(e map[string]string) { e["SIGNED_CHANGE"] += ".gone" },
		"empty values": func(e map[string]string) { e["SIGNED_FILE"], e["SIGNED_TITLE"] = "", "" },
	} {
		t.Run(name, func(t *testing.T) {
			env := signedEnv(t, approvedChange)
			change(env)
			j, _ := onDiscussion(t, stepsFile, commitFiles, edited(), env)
			if j.code == 0 || len(j.upload) != 0 || !strings.Contains(j.log, "tunnel49/loom-e2e#7") || !strings.Contains(j.log, "signed copy") || !strings.Contains(j.log, "missing or can't be read") {
				t.Errorf("exit code %d, %d files to upload, log %q; want a failure that names the Task and its missing signed copy", j.code, len(j.upload), j.log)
			}
		})
	}
}

// Scenario: Not told whether a copy is needed (spec signed-builds).
func TestNotToldIfACopyIsNeeded(t *testing.T) {
	for _, value := range []string{"", "yes"} {
		env := signedEnv(t, approvedChange)
		env["SIGNATURE_NEEDED"] = value
		j, _ := onDiscussion(t, stepsFile, commitFiles, edited(), env)
		if j.code == 0 || len(j.upload) != 0 || !strings.Contains(j.log, "SIGNATURE_NEEDED") {
			t.Errorf("value %q: exit code %d, %d files to upload, log %q; want a failure that names SIGNATURE_NEEDED", value, j.code, len(j.upload), j.log)
		}
	}
}

// Scenario: A Step that needs no signed copy (spec signed-builds): the issue as it is now, and eve was the last to write it.
func TestNoSignedCopyNeeded(t *testing.T) {
	env := signedEnv(t, approvedChange)
	env["SIGNATURE_NEEDED"] = "false"
	j, _ := onDiscussion(t, stepsFile, commitFiles, edited(), env)
	if j.code == 0 || len(j.upload) != 0 || !strings.Contains(j.log, "eve") || !strings.Contains(j.log, "lacks Write") {
		t.Errorf("exit code %d, log %q; want a failure that names eve", j.code, j.log)
	}
	ok := edited()
	ok.Editor = "wren"
	j, kms := onDiscussion(t, stepsFile, commitFiles, ok, env)
	if got := string(open(t, kms, j, "issue.md.sealed")); j.code != 0 || !strings.Contains(got, "Only the lines, please.") || strings.Contains(got, approvedText) {
		t.Errorf("exit code %d, told %q; want the issue as it is", j.code, got)
	}
}
