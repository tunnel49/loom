package workspace_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/workspace"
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

func parse(t *testing.T, def string) definition.Definition {
	t.Helper()
	d, err := definition.Parse([]byte(def))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Scenario: A hidden file (spec agent-sandbox).
func TestHiddenFile(t *testing.T) {
	src := tree(t, map[string]string{"internal/run.go": "package run\n", "scripts/run.sh": "echo\n"})
	dst := t.TempDir()
	if err := workspace.Build(src, dst, parse(t, "permissions:\n  readable: [\"/internal/\"]\n")); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dst, "internal", "run.go")); err != nil || string(got) != "package run\n" {
		t.Errorf("internal/run.go = %q, %v; want it copied", got, err)
	}
	if _, err := os.Stat(filepath.Join(dst, "scripts", "run.sh")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("scripts/run.sh: %v, want not found", err)
	}
	entries, err := os.ReadDir(dst)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() == "scripts" {
			t.Errorf("listing the workspace shows scripts/")
		}
	}
}

// Scenario: A commit with a symlink and an .env file (spec agent-sandbox): neither is in the
// workspace, whatever the definition says; nor is a key or a special file.
func TestSymlinkAndEnvFile(t *testing.T) {
	src := tree(t, map[string]string{".env": "TOKEN=x\n", "deploy/server.pem": "key\n", "README.md": "hi\n"})
	if err := os.Symlink("/etc/passwd", filepath.Join(src, "link")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(src, "fifo"), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	def := "permissions:\n  readable: [\"/\", \"/.env\", \"/link\", \"/fifo\"]\n"
	if err := workspace.Build(src, dst, parse(t, def)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{".env", "link", "fifo", "deploy/server.pem"} {
		if _, err := os.Lstat(filepath.Join(dst, name)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: %v, want not found", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dst, "README.md")); err != nil {
		t.Errorf("README.md: %v, want it copied", err)
	}
}
