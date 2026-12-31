package act //nolint:testpackage // it tests what the package keeps to itself

import (
	"debug/elf"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
)

// Case (spec agent-sandbox, "The Go tests run when the agent says that it is done"): the hook program is built on the runner
// static, so that the agent's image needs none, and readable and runnable by every user, for the agent's own.
func TestHookProgramIsStaticAndOpenToEveryUser(t *testing.T) {
	dir, err := buildHook(filepath.Join("..", ".."), io.Discard)
	if dir != "" {
		defer os.RemoveAll(dir)
	}
	if err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(dir, "testhook")
	for _, p := range []string{dir, program} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o005 != 0o005 {
			t.Errorf("%s is %v: not readable for every user", p, info.Mode().Perm())
		}
	}
	f, err := elf.Open(program)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if f.Section(".interp") != nil {
		t.Error("the program is dynamically linked")
	}
	if libs, _ := f.ImportedLibraries(); len(libs) > 0 {
		t.Errorf("the program needs %v", libs)
	}
}

func TestHookSettings(t *testing.T) {
	got := hookSettings("/opt/loom/testhook", []string{".", "build"})
	for _, want := range []string{`"SessionStart"`, `"Stop"`, `/opt/loom/testhook session-start`, `/opt/loom/testhook stop . build`, `"timeout":900`} {
		if !strings.Contains(got, want) {
			t.Errorf("settings lack %s: %s", want, got)
		}
	}
}

// Scenario: A run that fails and one that passes (spec agent-sandbox): Claude Code is asked to have the hook's lines in its
// output, which the job's log has, and only when there is a hook.
func TestHookEventsInTheLog(t *testing.T) {
	d := definition.Definition{Instructions: "x", TestFolders: []string{"/"}}
	if got := strings.Join(claude(d, "s", hookPath), " "); !strings.Contains(got, "--include-hook-events") {
		t.Errorf("the command lacks --include-hook-events: %s", got)
	}
	if got := strings.Join(claude(d, "s", ""), " "); strings.Contains(got, "--include-hook-events") {
		t.Errorf("the command has --include-hook-events without a hook: %s", got)
	}
}
