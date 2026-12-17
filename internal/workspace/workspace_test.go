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

// perm returns a workspace path's mode bits (permissions and sticky) and its group.
func perm(t *testing.T, name string) (fs.FileMode, uint32) {
	t.Helper()
	info, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode() & (fs.ModePerm | fs.ModeSticky), info.Sys().(*syscall.Stat_t).Gid
}

// Scenario: Writing a readable file (spec agent-sandbox), the workspace's side: a readable file
// can be changed by its owner only, the builder, so the agent (another user, in the builder's
// group) can read it but not write it. The denied write itself is shown in the container
// (section 6).
func TestWritingReadableFile(t *testing.T) {
	src := tree(t, map[string]string{"internal/run.go": "package run\n"})
	dst := t.TempDir()
	if err := workspace.Build(src, dst, parse(t, "permissions:\n  readable: [\"/internal/\"]\n")); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]fs.FileMode{"internal/run.go": 0o644, "internal": 0o755} {
		if got, _ := perm(t, filepath.Join(dst, name)); got != want {
			t.Errorf("%s has mode %v, want %v", name, got, want)
		}
	}
}

// Scenario: Writing a writable file (spec agent-sandbox), the workspace's side: a writable file
// and its folder are writable by the builder's group, which the agent is given, so it can change
// the file and add one beside it; the folder is sticky, so it can't remove the readable file next
// to it; and writable wins where both lists match.
func TestWritingWritableFile(t *testing.T) {
	src := tree(t, map[string]string{"internal/run.go": "package run\n", "internal/run_test.go": "package run\n"})
	dst := t.TempDir()
	def := "permissions:\n  readable: [\"/internal/\"]\n  writable: [\"/internal/**/*_test.go\"]\n"
	if err := workspace.Build(src, dst, parse(t, def)); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]fs.FileMode{
		"internal/run_test.go": 0o664,
		"internal":             0o775 | fs.ModeSticky,
		"internal/run.go":      0o644,
	} {
		got, gid := perm(t, filepath.Join(dst, name))
		if got != want {
			t.Errorf("%s has mode %v, want %v", name, got, want)
		}
		if int(gid) != os.Getgid() {
			t.Errorf("%s has group %d, want the builder's, %d", name, gid, os.Getgid())
		}
	}
}
