package finalize_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/finalize"
)

const tickRule = `
      - rule: >-
          before.lines.all(path, old, path in after.lines && after.lines[path].size() == old.size()
          && old.all(i, line, after.lines[path][i] in [line, line.replace("- [ ] ", "- [x] ", 1)]))
          && after.lines.all(path, path in before.lines)
        message: in a task list, only ticking a box is allowed
`

// stepWith is a definition whose policy allows tasks.md files, docs and notes, with the rules text under checks.rules.
func stepWith(rules string) string {
	return `
instructions: Build the change.
policy:
  allow: ["/openspec/changes/*/tasks.md", "/docs/**", "/link.md"]
checks:
  collect:
    lines: {of: ["/openspec/changes/*/tasks.md", "/link.md"]}
  rules:` + rules
}

const ticksOnly = `
instructions: Build the change.
policy:
  allow: ["/openspec/changes/*/tasks.md", "/docs/**", "/link.md"]
checks:
  collect:
    lines: {of: ["/openspec/changes/*/tasks.md", "/link.md"]}
  rules:` + tickRule

var taskCommit = map[string]string{
	"openspec/changes/x/tasks.md": "# Tasks\n\n- [ ] 1.1 one\n- [ ] 1.2 two\n- [ ] 1.3 three\n",
	"openspec/changes/y/tasks.md": "# Tasks\n- [ ] 1.1 other\n",
	"docs/a.md":                   "a\n",
	"link.md":                     "plain\n",
}

// runChecks runs the finalize job for a definition over the commit taskCommit, with the agent's change made by edit
// in a copy of it (its index is the patch).
func runChecks(t *testing.T, definition string, edit func(dir string)) job {
	return runChecksOn(t, taskCommit, definition, edit)
}

// runChecksOn is runChecks for a commit of these files.
func runChecksOn(t *testing.T, files map[string]string, definition string, edit func(dir string)) job {
	t.Helper()
	agent := t.TempDir()
	write(t, agent, files)
	git(t, agent, "init", "--quiet")
	git(t, agent, "add", ".")
	git(t, agent, "commit", "--quiet", "-m", "c")
	edit(agent)
	git(t, agent, "add", "--all")
	patch := git(t, agent, "diff", "--cached", "--binary", "--no-renames", "--full-index")

	kms := envelopetest.CloudKMS(t, "", 1)
	sealed, err := envelope.Seal(context.Background(), kms, patch)
	if err != nil {
		t.Fatal(err)
	}
	loom, artifact, step := t.TempDir(), t.TempDir(), t.TempDir()
	write(t, loom, map[string]string{"config/sandbox/s.yaml": definition})
	write(t, artifact, map[string]string{"patch.sealed": string(sealed)})
	write(t, step, files)
	git(t, step, "init", "--quiet")
	git(t, step, "add", ".")
	git(t, step, "commit", "--quiet", "-m", "c")
	env := map[string]string{
		"STEP": "s", "COMMIT_DIR": step, "ARTIFACT_DIR": artifact, "GITHUB_OUTPUT": filepath.Join(t.TempDir(), "outputs"),
		"ARTIFACT_KEY": kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	var log bytes.Buffer
	code := finalize.Main(loom, func(name string) string { return env[name] }, &log)
	return job{code: code, log: log.String()}
}

func edits(files map[string]string) func(string) {
	return func(dir string) {
		for name, content := range files {
			path := filepath.Join(dir, filepath.FromSlash(name))
			if content == "\x00" {
				os.Remove(path)
				continue
			}
			os.MkdirAll(filepath.Dir(path), 0o755)
			os.WriteFile(path, []byte(content), 0o644)
		}
	}
}

// Scenario: A step without checks (spec step-checks).
func TestStepWithoutChecks(t *testing.T) {
	j := runChecks(t, "instructions: x\npolicy:\n  allow: [\"/docs/**\"]\n", edits(map[string]string{"docs/a.md": "b\n"}))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
}

// Scenario: Only ticks in a task list (spec step-checks).
func TestOnlyTicksInTaskList(t *testing.T) {
	j := runChecks(t, ticksOnly, edits(map[string]string{
		"openspec/changes/x/tasks.md": "# Tasks\n\n- [x] 1.1 one\n- [ ] 1.2 two\n- [x] 1.3 three\n",
		"docs/a.md":                   "changed\n",
	}))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
}

// Scenario: More than ticks in a task list (spec step-checks), a case for each change it names.
func TestMoreThanTicksInTaskList(t *testing.T) {
	const x = "openspec/changes/x/tasks.md"
	cases := map[string]map[string]string{
		"reword":       {x: "# Tasks\n\n- [x] 1.1 one\n- [ ] 1.2 TWO\n- [ ] 1.3 three\n"},
		"add a task":   {x: "# Tasks\n\n- [x] 1.1 one\n- [ ] 1.2 two\n- [ ] 1.3 three\n- [ ] 1.4 four\n"},
		"last newline": {x: "# Tasks\n\n- [x] 1.1 one\n- [ ] 1.2 two\n- [ ] 1.3 three"},
		"remove task":  {x: "# Tasks\n\n- [x] 1.1 one\n- [ ] 1.3 three\n"},
		"add a list":   {x: "# Tasks\n\n- [x] 1.1 one\n- [ ] 1.2 two\n- [ ] 1.3 three\n", "openspec/changes/z/tasks.md": "# Tasks\n"},
		"delete list":  {x: "# Tasks\n\n- [x] 1.1 one\n- [ ] 1.2 two\n- [ ] 1.3 three\n", "openspec/changes/y/tasks.md": "\x00"},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			j := runChecks(t, ticksOnly, edits(files))
			if j.code == 0 {
				t.Fatal("the job passed the patch")
			}
			if got := j.onRunPage(t, "error"); !strings.Contains(got, "in a task list, only ticking a box is allowed") {
				t.Errorf("run page = %q, want the rule's message", got)
			}
		})
	}
}

// Scenario: More than ticks in a task list (spec step-checks), case: unticking a box that the commit has ticked.
func TestUntickInTaskList(t *testing.T) {
	ticked := map[string]string{"openspec/changes/x/tasks.md": "# Tasks\n- [x] 1.1 one\n"}
	j := runChecksOn(t, ticked, ticksOnly, edits(map[string]string{"openspec/changes/x/tasks.md": "# Tasks\n- [ ] 1.1 one\n"}))
	if got := j.onRunPage(t, "error"); !strings.Contains(got, "only ticking") {
		t.Errorf("run page = %q, want the rule's message", got)
	}
	if j.code == 0 {
		t.Fatal("the job passed an unticked box")
	}
}

// Scenario: A link in place of the file (spec step-checks).
func TestLinkInPlaceOfFile(t *testing.T) {
	const rule = `
      - rule: after.lines["link.md"] == ["/proc/self/environ"]
        message: the link is not seen as its target text
`
	j := runChecks(t, stepWith(rule), func(dir string) {
		os.Remove(filepath.Join(dir, "link.md"))
		if err := os.Symlink("/proc/self/environ", filepath.Join(dir, "link.md")); err != nil {
			t.Fatal(err)
		}
	})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
}

// Scenario: Several rules fail (spec step-checks).
func TestSeveralRulesFail(t *testing.T) {
	const rules = `
      - {rule: "true", message: first fine}
      - {rule: "false", message: second broken}
      - {rule: "1 == 2", message: third broken}
`
	j := runChecks(t, stepWith(rules), edits(map[string]string{"docs/a.md": "b\n"}))
	got := j.onRunPage(t, "error")
	if j.code == 0 || !strings.Contains(got, "second broken") || !strings.Contains(got, "third broken") || strings.Contains(got, "first fine") {
		t.Errorf("exit code %d, run page %q", j.code, got)
	}
}

// Scenario: A rule that can't be evaluated (spec step-checks), both cases.
func TestRuleThatCannotBeEvaluated(t *testing.T) {
	cases := map[string]string{
		"a file the patch didn't change": `after.lines["openspec/changes/y/tasks.md"].size() > 0`,
		"facts no collector gathers":     `after.coverage.lines.size() > 0`,
	}
	for name, rule := range cases {
		t.Run(name, func(t *testing.T) {
			j := runChecks(t, stepWith("\n      - {rule: '"+rule+"', message: the rule's message}\n"),
				edits(map[string]string{"docs/a.md": "b\n"}))
			got := j.onRunPage(t, "error")
			if j.code == 0 || !strings.Contains(got, "the rule's message") || !strings.Contains(got, "could not be evaluated") {
				t.Errorf("exit code %d, run page %q", j.code, got)
			}
		})
	}
}

// Scenario: A patch outside the policy (spec step-checks).
func TestPatchOutsidePolicyWithPassingRules(t *testing.T) {
	j := runChecks(t, stepWith("\n      - {rule: 'true', message: m}\n"), edits(map[string]string{"main.go": "package x\n"}))
	got := j.onRunPage(t, "error")
	if j.code == 0 || !strings.Contains(got, `"main.go"`) {
		t.Errorf("exit code %d, run page %q; want a rejection that names main.go", j.code, got)
	}
}
