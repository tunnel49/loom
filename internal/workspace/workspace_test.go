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

// agentGets records what a build hands to the agent, by path relative to its workspace.
type agentGets struct {
	dst   string
	paths map[string]bool
}

func (g *agentGets) give(path string) error {
	rel, err := filepath.Rel(g.dst, path)
	if err != nil {
		return err
	}
	g.paths[filepath.ToSlash(rel)] = true
	return nil
}

// build builds a workspace from src and returns it with what the agent was given.
func build(t *testing.T, src, def string) (string, map[string]bool) {
	t.Helper()
	g := &agentGets{dst: t.TempDir(), paths: map[string]bool{}}
	if err := workspace.Build(src, g.dst, g.give, parse(t, def)); err != nil {
		t.Fatal(err)
	}
	return g.dst, g.paths
}

// mode returns a workspace file's permission bits.
func mode(t *testing.T, name string) fs.FileMode {
	t.Helper()
	info, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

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
	if err := workspace.Build(src, dst, workspace.GiveTo(-1, -1), parse(t, "permissions:\n  readable: [\"/internal/\"]\n")); err != nil {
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
	if err := workspace.Build(src, dst, workspace.GiveTo(-1, -1), parse(t, def)); err != nil {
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

// Scenario: Writing a readable file (spec agent-sandbox), the workspace's side: a readable file
// stays the builder's, mode 644, so the agent (another user) can read it but not change it. That
// the agent's write fails is shown in the container (task 6.3's isolation tests).
func TestWritingReadableFile(t *testing.T) {
	src := tree(t, map[string]string{"internal/run.go": "package run\n"})
	dst, given := build(t, src, "permissions:\n  readable: [\"/internal/\"]\n")
	if len(given) != 0 {
		t.Errorf("the agent was given %v; want nothing", given)
	}
	if m := mode(t, filepath.Join(dst, "internal", "run.go")); m != 0o644 {
		t.Errorf("internal/run.go has mode %v, want 644", m)
	}
}

// Scenario: Writing a writable file (spec agent-sandbox), the workspace's side: a writable file
// and its folder are handed to the agent, so it can change the file and add one beside it, and
// writable wins where both lists match.
func TestWritingWritableFile(t *testing.T) {
	src := tree(t, map[string]string{"internal/run.go": "package run\n", "internal/run_test.go": "package run\n"})
	def := "permissions:\n  readable: [\"/internal/\"]\n  writable: [\"/internal/**/*_test.go\"]\n"
	_, given := build(t, src, def)
	for _, want := range []string{"internal/run_test.go", "internal"} {
		if !given[want] {
			t.Errorf("%s wasn't handed to the agent; it got %v", want, given)
		}
	}
	if given["internal/run.go"] {
		t.Errorf("internal/run.go, only readable, was handed to the agent")
	}
}
