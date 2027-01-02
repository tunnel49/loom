// Package requiredchecks_test holds the tests of the spec required-checks. GitHub alone runs the workflows, so
// these read them, and run the scripts in them that decide something.
package requiredchecks_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

type workflow struct {
	On          map[string]any
	Concurrency struct {
		Group  string
		Cancel bool `yaml:"cancel-in-progress"`
		Queue  string
	}
	Jobs map[string]struct {
		If    string
		Steps []step
	}
}

type step struct {
	ID, If, Name, Run string
	Env               map[string]string
}

func read(t *testing.T, name string) workflow {
	t.Helper()
	data, err := os.ReadFile("../../.github/workflows/" + name)
	if err != nil {
		t.Fatal(err)
	}
	var w workflow
	if err := yaml.Unmarshal(data, &w); err != nil {
		t.Fatal(err)
	}
	return w
}

// bash runs a step's script as GitHub does, with a gh that finds one linked issue, and gives what it left in
// GITHUB_OUTPUT and GITHUB_STEP_SUMMARY.
func bash(t *testing.T, script string, env ...string) (written string, err error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\necho 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "written")
	cmd := exec.Command("bash", "-e", "-c", script)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), append([]string{"PATH=" + dir + ":" + os.Getenv("PATH"),
		"GITHUB_OUTPUT=" + file, "GITHUB_STEP_SUMMARY=" + file}, env...)...)
	out, err := cmd.CombinedOutput()
	t.Logf("%s", out)
	data, _ := os.ReadFile(file)
	return string(data), err
}

// Scenario: A pull request in the queue (spec required-checks): ci.
func TestCiChecksTheQueueAsAPullRequest(t *testing.T) {
	w := read(t, "ci.yaml")
	if _, ok := w.On["merge_group"]; !ok {
		t.Error("ci.yaml doesn't run on merge_group")
	}
	changes := ""
	for name, job := range w.Jobs {
		if strings.Contains(job.If, "github.event") {
			t.Errorf("the job %s depends on the event: %s", name, job.If)
		}
		for _, s := range job.Steps {
			if s.If != "" {
				t.Errorf("the job %s has a step that doesn't always run: %q if %s", name, s.Name, s.If)
			}
			if name == "changes" && s.ID == "changes" {
				changes = s.Run
			}
		}
	}
	// A commit ahead, then the one that is checked, with the given files changed.
	commits := func(files string) string {
		return "g() { git -c user.name=a -c user.email=a -c commit.gpgsign=false \"$@\"; }\n" +
			"g init -q . && g commit -q --allow-empty -m ahead && mkdir docs openspec app\n" +
			"for f in " + files + "; do echo a > $f; g add $f; done; g commit -q --allow-empty -m change\n"
	}
	const ahead, before = "QUEUE_BASE=$(git rev-parse HEAD^1)\n", "QUEUE_BASE=$(git rev-parse HEAD)\n"
	for _, c := range []struct{ name, files, event, base, want string }{
		{"text on a pull request", "docs/a.go openspec/a README.md", "pull_request", "", "slow=false\n"},
		{"text in the queue", "docs/a.go openspec/a README.md", "merge_group", ahead, "slow=false\n"},
		{"text and code in the queue", "docs/a app/a.md", "merge_group", ahead, "slow=true\n"},
		{"nothing changed in the queue", "", "merge_group", ahead, "slow=true\n"},
		{"text in the queue on another commit", "docs/a", "merge_group", before, "slow=true\n"},
		{"text in the queue on an unknown commit", "docs/a", "merge_group", "", "slow=true\n"},
		{"text on main", "docs/a", "push", "", "slow=true\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			written, err := bash(t, commits(c.files)+c.base+changes, "GITHUB_EVENT_NAME="+c.event, "QUEUE_BASE=")
			if err != nil || written != c.want {
				t.Errorf("changes says %q (%v), want %q", written, err, c.want)
			}
		})
	}
}

// Scenario: A pull request in the queue (spec required-checks): pr-title.
// Scenario: A pull request outside the queue (spec required-checks).
func TestTheTitleIsCheckedOnThePullRequestAlone(t *testing.T) {
	w := read(t, "pr-title.yaml")
	if _, ok := w.On["merge_group"]; !ok {
		t.Error("pr-title.yaml doesn't run on merge_group")
	}
	job := w.Jobs["pr-title"]
	if job.If != "" || len(job.Steps) != 2 {
		t.Fatalf("the job pr-title has if %q and %d steps, want none and two", job.If, len(job.Steps))
	}
	queue, check := job.Steps[0], job.Steps[1]
	if queue.If != "github.event_name == 'merge_group'" || check.If != "github.event_name != 'merge_group'" {
		t.Fatalf("the steps run if %q and if %q", queue.If, check.If)
	}
	if written, err := bash(t, queue.Run); err != nil || !strings.Contains(written, "on the pull request") {
		t.Errorf("in the queue: %v, summary %q", err, written)
	}
	body := "BODY=## What\na\n\n## Why\nb\n\n## How\nc\n\n## Testing\nd\n\nCloses #1"
	if _, err := bash(t, check.Run, "TITLE=feat: count words", body); err != nil {
		t.Errorf("a good title fails: %v", err)
	}
	if _, err := bash(t, check.Run, "TITLE=Count words.", body); err == nil {
		t.Error("a title that doesn't follow the conventions passes")
	}
}

// A fix from Renovate's App needs no issue. No spec says which titles do; docs/conventions.md has it.
func TestOnlyRenovatesFixNeedsNoIssue(t *testing.T) {
	check := read(t, "pr-title.yaml").Jobs["pr-title"].Steps[1]
	if got := check.Env["AUTHOR"]; got != "${{ github.event.pull_request.user.login }}" {
		t.Errorf("the check takes %q for who opened the pull request", got)
	}
	const body = "BODY=## What\na\n\n## Why\nb\n\n## How\nc\n\n## Testing\nd\n\nRefs: tunnel49/weave#68"
	for _, c := range []struct {
		title, author string
		passes        bool
	}{
		{"fix(deps): wazero to v1.12.1", "tunnel49-weave-renovate[bot]", true},
		{"fix(deps): wazero to v1.12.1", "tunnel49-weave-renovate", false},
		{"fix(deps): wazero to v1.12.1", "someone", false},
		{"feat(deps): wazero to v1.12.1", "tunnel49-weave-renovate[bot]", false},
	} {
		_, err := bash(t, check.Run, "TITLE="+c.title, "AUTHOR="+c.author, body)
		if passes := err == nil; passes != c.passes {
			t.Errorf("%q from %s passes: %v", c.title, c.author, passes)
		}
	}
}

// Scenario: Two pull requests in the queue (spec required-checks): each queued commit has a ref of its own.
func TestQueuedCommitsDontShareAGroup(t *testing.T) {
	for file, group := range map[string]string{
		"ci.yaml":       "ci-${{ github.event.pull_request.number || github.ref }}",
		"pr-title.yaml": "pr-title-${{ github.event.pull_request.number || github.ref }}",
	} {
		if got := read(t, file).Concurrency.Group; got != group {
			t.Errorf("%s has the group %q, want %q", file, got, group)
		}
	}
}

// Scenario: A push and an edit at the same time (spec required-checks).
func TestNoTitleCheckCancelsAnother(t *testing.T) {
	// Without queue: max, GitHub cancels a waiting run when a third one starts.
	if c := read(t, "pr-title.yaml").Concurrency; c.Cancel || c.Queue != "max" {
		t.Errorf("cancel-in-progress is %v and queue is %q, want false and max", c.Cancel, c.Queue)
	}
}
