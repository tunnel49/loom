package act

import (
	"debug/elf"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Case (spec agent-sandbox, "The agent gets the tests' result after a change"): the hook program is built on the runner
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
	for _, want := range []string{`"SessionStart"`, `"PostToolBatch"`, `/opt/loom/testhook session-start`, `/opt/loom/testhook after-batch . build`} {
		if !strings.Contains(got, want) {
			t.Errorf("settings lack %s: %s", want, got)
		}
	}
}
