package testhook_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/loom/internal/testhook"
)

const goMod = "module example.com/m\n\ngo 1.21\n"

// repo makes a repository with the files and a hook for it, which has noted them as a session start does.
func repo(t *testing.T, files map[string]string) testhook.Hook {
	t.Helper()
	root := t.TempDir()
	write(t, root, files)
	h := testhook.Hook{Root: root, State: filepath.Join(t.TempDir(), "state"), Timeout: "5m"}
	h.SessionStart()
	return h
}

func write(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// after runs the hook after a turn and gives what the agent is told, empty if nothing.
func after(t *testing.T, h testhook.Hook, folders ...string) string {
	t.Helper()
	var out bytes.Buffer
	h.AfterBatch(folders, &out)
	if out.Len() == 0 {
		return ""
	}
	var got struct {
		Output struct {
			Event   string `json:"hookEventName"`
			Context string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("the hook's output is not JSON: %v: %s", err, out.String())
	}
	if got.Output.Event != "PostToolBatch" {
		t.Errorf("hookEventName = %q", got.Output.Event)
	}
	return got.Output.Context
}

var passing = map[string]string{
	"go.mod":      goMod,
	"a/a.go":      "package a\n\nfunc One() int { return 1 }\n",
	"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestOne(t *testing.T) {\n\tif One() != 1 {\n\t\tt.Error(\"one is not one\")\n\t}\n}\n",
}

// Scenario: A change that keeps the tests passing (spec agent-sandbox), also for a file that is added and one that is deleted.
func TestChangeKeepsTestsPassing(t *testing.T) {
	for name, change := range map[string]func(root string){
		"changed": func(r string) {
			write(t, r, map[string]string{"a/a.go": "package a\n\n// more\nfunc One() int { return 1 }\n"})
		},
		"added":   func(r string) { write(t, r, map[string]string{"b/b.go": "package b\n"}) },
		"deleted": func(r string) { os.Remove(filepath.Join(r, "a", "a_test.go")) },
	} {
		t.Run(name, func(t *testing.T) {
			h := repo(t, passing)
			change(h.Root)
			got := after(t, h, ".")
			if !strings.Contains(got, "tests pass") || strings.Contains(got, "\n") {
				t.Errorf("want one line that says the tests pass, got %q", got)
			}
		})
	}
}

// Scenario: A change that breaks a test (spec agent-sandbox).
func TestChangeBreaksATest(t *testing.T) {
	h := repo(t, passing)
	write(t, h.Root, map[string]string{"a/a.go": "package a\n\nfunc One() int { return 2 }\n"})
	got := after(t, h, ".")
	for _, want := range []string{"TestOne", "one is not one"} {
		if !strings.Contains(got, want) {
			t.Errorf("the agent isn't told %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "pass") {
		t.Errorf("the agent is told the tests pass:\n%s", got)
	}
	// Told once: nothing changed since.
	if again := after(t, h, "."); again != "" {
		t.Errorf("a turn without a change got %q", again)
	}
}

// Scenario: Code that doesn't build (spec agent-sandbox).
func TestCodeThatDoesntBuild(t *testing.T) {
	h := repo(t, passing)
	write(t, h.Root, map[string]string{"a/a.go": "package a\n\nfunc One() int { return undefinedName }\n"})
	got := after(t, h, ".")
	for _, want := range []string{"example.com/m/a", "undefined: undefinedName"} {
		if !strings.Contains(got, want) {
			t.Errorf("the agent isn't told %q:\n%s", want, got)
		}
	}
}

// Scenario: A turn that changes nothing (spec agent-sandbox).
func TestTurnThatChangesNothing(t *testing.T) {
	h := repo(t, passing)
	os.ReadFile(filepath.Join(h.Root, "a", "a.go"))
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told %q after a turn that changed nothing", got)
	}
}

// Scenario: A long output (spec agent-sandbox).
func TestLongOutput(t *testing.T) {
	h := repo(t, passing)
	write(t, h.Root, map[string]string{"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestLong(t *testing.T) {\n\tfor i := 0; i < 2000; i++ {\n\t\tt.Log(\"a line of the long output of this test\")\n\t}\n\tt.Error(\"failed\")\n}\n"})
	got := after(t, h, ".")
	if n := len([]rune(got)); n > 8000 {
		t.Errorf("the agent gets %d characters, want at most 8000", n)
	}
	if !strings.Contains(got, "left out") {
		t.Errorf("the agent isn't told that something is left out:\n%.300s", got)
	}
	if names, output := strings.Index(got, "TestLong"), strings.Index(got, "Output of"); names < 0 || names > output {
		t.Errorf("the name isn't before the output:\n%.300s", got)
	}
}

// Scenario: A test that hangs (spec agent-sandbox). The limit is shortened to keep the test quick; TestTheLimitIsTwoMinutes
// says it is 2 minutes where the hook runs.
func TestTestThatHangs(t *testing.T) {
	h := repo(t, passing)
	h.Timeout = "1s"
	write(t, h.Root, map[string]string{"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestHangs(t *testing.T) {\n\tselect {}\n}\n"})
	start := time.Now()
	got := after(t, h, ".")
	if time.Since(start) > time.Minute {
		t.Errorf("the hanging test wasn't stopped")
	}
	for _, want := range []string{"TestHangs", "ran out of time"} {
		if !strings.Contains(got, want) {
			t.Errorf("the agent isn't told %q:\n%s", want, got)
		}
	}
}

func TestTheLimitIsFiveMinutes(t *testing.T) {
	if testhook.Timeout != "5m" {
		t.Errorf("Timeout = %q", testhook.Timeout)
	}
}

// Scenario: The agent ends while a test fails (spec agent-sandbox): the hook ends with the exit code 0 and asks for nothing
// but to be heard, so nothing keeps the agent from ending.
func TestFailingTestDoesntHoldTheAgentBack(t *testing.T) {
	root := t.TempDir()
	write(t, root, passing)
	t.Chdir(root)
	t.Setenv("TMPDIR", t.TempDir())
	var out bytes.Buffer
	if code := testhook.MainIn(root, []string{"session-start"}, nil, &out); code != 0 {
		t.Fatalf("exit code %d", code)
	}
	write(t, root, map[string]string{"a/a.go": "package a\n\nfunc One() int { return 2 }\n"})
	if code := testhook.MainIn(root, []string{"after-batch", "."}, nil, &out); code != 0 {
		t.Errorf("exit code %d with a failing test, want 0", code)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || len(got) != 1 || got["hookSpecificOutput"] == nil {
		t.Errorf("the hook says more than what to add: %s", out.String())
	}
}

// Scenario: A definition that names no folders (spec agent-sandbox): the hook is called with none.
func TestNoFolders(t *testing.T) {
	h := repo(t, passing)
	write(t, h.Root, map[string]string{"a/a.go": "package a\n\nfunc One() int { return 2 }\n"})
	if got := after(t, h); got != "" {
		t.Errorf("tests ran: %q", got)
	}
}

// Case: a named folder without a go.mod is passed over, and nothing is said of it.
func TestFolderWithoutGoMod(t *testing.T) {
	h := repo(t, passing)
	write(t, h.Root, map[string]string{"docs/x.md": "x\n"})
	if got := after(t, h, "docs", "missing"); got != "" {
		t.Errorf("the agent is told %q of folders without a go.mod", got)
	}
	// With another that has one, it is the only one named.
	write(t, h.Root, map[string]string{"docs/y.md": "y\n"})
	if got := after(t, h, "docs", "."); !strings.Contains(got, "pass in .") || strings.Contains(got, "docs") {
		t.Errorf("got %q", got)
	}
}

// The hook tests the repository in /workspace, wherever the session's folder is: here the hook starts in another folder.
func TestHookStartedElsewhereTestsTheRoot(t *testing.T) {
	root := t.TempDir()
	write(t, root, map[string]string{"go.mod": goMod, "a/a.go": "package a\n\nfunc One() int { return 1 }\n",
		"a/a_test.go": passing["a/a_test.go"], "sub/x.txt": "x\n"})
	t.Chdir(filepath.Join(root, "sub"))
	t.Setenv("TMPDIR", t.TempDir())
	var out bytes.Buffer
	testhook.MainIn(root, []string{"session-start"}, nil, &out)
	write(t, root, map[string]string{"a/a.go": "package a\n\nfunc One() int { return 2 }\n"})
	testhook.MainIn(root, []string{"after-batch", "."}, nil, &out)
	if !strings.Contains(out.String(), "TestOne") {
		t.Errorf("the root's failing test isn't reported: %s", out.String())
	}
	if testhook.Workspace != "/workspace" {
		t.Errorf("Workspace = %q", testhook.Workspace)
	}
}

// Scenario: A long output (spec agent-sandbox): the names of every folder come first, and a long output of one doesn't cut the other.
func TestLongOutputKeepsEveryFoldersNames(t *testing.T) {
	long := "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tfor i := 0; i < 2000; i++ {\n\t\tt.Log(\"a line of the long output of this test\")\n\t}\n\tt.Error(\"failed\")\n}\n"
	h := repo(t, map[string]string{"go.mod": goMod, "a/a.go": "package a\n", "b/go.mod": goMod, "b/b.go": "package b\n"})
	write(t, h.Root, map[string]string{"a/a_test.go": long,
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { t.Error(\"b broke\") }\n"})
	got := after(t, h, ".", "b")
	if n := len([]rune(got)); n > 8000 {
		t.Errorf("%d characters", n)
	}
	for _, want := range []string{"TestA", "TestB", "b broke", "left out"} {
		if !strings.Contains(got, want) {
			t.Errorf("lacks %q:\n%.600s", want, got)
		}
	}
	if i := strings.Index(got, "Output of"); i < strings.Index(got, "TestB") {
		t.Errorf("TestB comes after the output began")
	}
}

// Scenario: A test that hangs (spec agent-sandbox): Go 1.27 indents "running tests:" and the names after a panic.
func TestHangingTestListedWhenIndented(t *testing.T) {
	out := "panic: test timed out after 5m0s\n\trunning tests:\n\t\tTestHangs (5m0s)\n\ngoroutine 1\nFAIL\texample.com/m/a\t300s\n"
	got := testhook.FailureForTest("a", "5m", []byte(out))
	if !strings.Contains(got, "Failing tests: TestHangs") {
		t.Errorf("the hanging test isn't named:\n%s", got)
	}
}
