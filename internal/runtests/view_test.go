package runtests_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tunnel49/loom/internal/runtests"
)

// write makes the files (path: content) under dir.
func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// Scenario: Running the tests (spec agent-sandbox), the full view's side: the tests run over the
// whole checkout with the agent's current files copied over it, links copied as links.
func TestRunningTestsView(t *testing.T) {
	checkout, ws := t.TempDir(), t.TempDir()
	write(t, checkout, map[string]string{"lib.sh": "hidden\n", "test.sh": "old\n"})
	write(t, ws, map[string]string{"test.sh": "new\n", "internal/added.sh": "added\n"})
	if err := os.Symlink("/etc/passwd", filepath.Join(ws, "link")); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(t.TempDir(), "view")
	if err := runtests.View(checkout, ws, view); err != nil {
		t.Fatalf("View: %v", err)
	}
	for name, want := range map[string]string{"lib.sh": "hidden\n", "test.sh": "new\n", "internal/added.sh": "added\n"} {
		if got, err := os.ReadFile(filepath.Join(view, name)); err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want %q", name, got, err, want)
		}
	}
	if target, err := os.Readlink(filepath.Join(view, "link")); err != nil || target != "/etc/passwd" {
		t.Errorf("link = %q, %v; want a link to /etc/passwd", target, err)
	}
	if fi, err := os.Stat(view); err != nil || fi.Mode().Perm() != 0o755 {
		t.Errorf("the view's folder: %v, %v; want mode 755, so the tests' user can read it", fi.Mode(), err)
	}
}
