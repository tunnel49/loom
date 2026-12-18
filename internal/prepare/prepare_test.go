package prepare_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tunnel49/loom/internal/prepare"
)

// tree writes files (path: content) under a new temporary folder and returns it.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// Scenario: A commit that changes its own definition (spec sandbox-definition): the step runs
// with the definition on loom's main, and the commit's copy has no effect.
func TestCommitChangesItsOwnDefinition(t *testing.T) {
	const onMain = "permissions:\n  readable: [\"/internal/\"]\n"
	loom := tree(t, map[string]string{"config/sandbox/write-tests.yaml": onMain})
	commit := tree(t, map[string]string{
		"config/sandbox/write-tests.yaml": "permissions:\n  writable: [\"/\"]\n",
		"internal/run.go":                 "package run\n",
	})
	out := t.TempDir()
	if _, err := prepare.Run(loom, "write-tests", commit, out); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(out, "definition.yaml"))
	if err != nil || string(got) != onMain {
		t.Errorf("definition handed on = %q, %v; want main's %q", got, err, onMain)
	}
}
