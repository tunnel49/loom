package finalize_test

import (
	"os"
	"strings"
	"testing"
)

// implementDefinition is the step's definition, from config/sandbox/implement.yaml.
func implementDefinition(t *testing.T) string {
	t.Helper()
	def, err := os.ReadFile("../../config/sandbox/implement.yaml")
	if err != nil {
		t.Fatal(err)
	}
	return string(def)
}

const onlyTicking = "in a task list, only ticking a box is allowed"

// Scenario: Tasks that were done (spec implement-step).
func TestImplementTicksTasksDone(t *testing.T) {
	j := runChecks(t, implementDefinition(t), edits(map[string]string{
		"openspec/changes/x/tasks.md": "# Tasks\n\n- [x] 1.1 one\n- [x] 1.2 two\n- [ ] 1.3 three\n",
		"internal/code.go":            "package internal\n",
	}))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	for _, f := range []string{"openspec/changes/x/tasks.md", "internal/code.go"} {
		if got := j.onRunPage(t, "notice"); !strings.Contains(got, f) {
			t.Errorf("run page = %q, want %s among the changes", got, f)
		}
	}
}

// Scenario: Another change to the task list (spec implement-step), each of its cases, beside a tick.
func TestImplementOtherChangeToTaskList(t *testing.T) {
	const x = "openspec/changes/x/tasks.md"
	cases := map[string]string{
		"reword":      "# Tasks\n\n- [x] 1.1 one\n- [ ] 1.2 TWO\n- [ ] 1.3 three\n",
		"add a task":  "# Tasks\n\n- [x] 1.1 one\n- [ ] 1.2 two\n- [ ] 1.3 three\n- [ ] 1.4 four\n",
		"remove task": "# Tasks\n\n- [x] 1.1 one\n- [ ] 1.3 three\n",
		"line ends":   "# Tasks\r\n\r\n- [x] 1.1 one\r\n- [ ] 1.2 two\r\n- [ ] 1.3 three\r\n",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			j := runChecks(t, implementDefinition(t), edits(map[string]string{x: content}))
			if j.code == 0 {
				t.Fatal("the job passed the patch")
			}
			if got := j.onRunPage(t, "error"); !strings.Contains(got, onlyTicking) {
				t.Errorf("run page = %q, want %q", got, onlyTicking)
			}
		})
	}
	t.Run("take away a tick", func(t *testing.T) {
		ticked := map[string]string{x: "# Tasks\n- [x] 1.1 one\n- [x] 1.2 two\n"}
		j := runChecksOn(t, ticked, implementDefinition(t), edits(map[string]string{x: "# Tasks\n- [ ] 1.1 one\n- [x] 1.2 two\n"}))
		if got := j.onRunPage(t, "error"); j.code == 0 && !strings.Contains(got, onlyTicking) {
			t.Errorf("exit code %d, run page %q", j.code, got)
		}
		if j.code == 0 {
			t.Fatal("the job passed the patch")
		}
	})
}

// Scenario: The task list itself goes or comes (spec implement-step), both cases.
func TestImplementTaskListGoesOrComes(t *testing.T) {
	cases := map[string]map[string]string{
		"deleted": {"openspec/changes/y/tasks.md": "\x00"},
		"added":   {"openspec/changes/z/tasks.md": "# Tasks\n- [x] 1.1 new\n"},
	}
	for name, files := range cases {
		t.Run(name, func(t *testing.T) {
			j := runChecks(t, implementDefinition(t), edits(files))
			if j.code == 0 {
				t.Fatal("the job passed the patch")
			}
			if got := j.onRunPage(t, "error"); !strings.Contains(got, onlyTicking) {
				t.Errorf("run page = %q, want %q", got, onlyTicking)
			}
		})
	}
}
