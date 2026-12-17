package workspace_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/workspace"
)

// agent is the user the agent runs as in these tests, as in the sandbox (uid 64000).
var agent = workspace.Owner{UID: 64000, GID: 64000}

// asAgent reads ("read") or appends to ("write") a file as the agent, through the shell, and
// returns the error it got, if any.
func asAgent(t *testing.T, op, name string) error {
	t.Helper()
	if os.Geteuid() != 0 {
		t.Fatal("this test sets file owners and runs as the agent's user: run it as root (sudo)")
	}
	script := map[string]string{"read": `cat -- "$1" >/dev/null`, "write": `echo changed >>"$1"`}[op]
	cmd := exec.Command("/bin/sh", "-c", script, "sh", name)
	cmd.SysProcAttr = &syscall.SysProcAttr{Credential: &syscall.Credential{Uid: agent.UID, Gid: agent.GID}}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, out)
	}
	return nil
}

// workspaceDir returns a new empty folder the agent can reach, as the sandbox's /workspace.
func workspaceDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, d := range []string{filepath.Dir(dir), dir} {
		if err := os.Chmod(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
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
	if err := workspace.Build(src, dst, agent, parse(t, "permissions:\n  readable: [\"/internal/\"]\n")); err != nil {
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
	if err := workspace.Build(src, dst, agent, parse(t, def)); err != nil {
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

// Scenario: Writing a readable file (spec agent-sandbox).
func TestWritingReadableFile(t *testing.T) {
	src := tree(t, map[string]string{"internal/run.go": "package run\n"})
	dst := workspaceDir(t)
	if err := workspace.Build(src, dst, agent, parse(t, "permissions:\n  readable: [\"/internal/\"]\n")); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dst, "internal", "run.go")
	if err := asAgent(t, "read", file); err != nil {
		t.Fatalf("reading a readable file as the agent: %v", err)
	}
	err := asAgent(t, "write", file)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "permission denied") {
		t.Fatalf("writing a readable file as the agent: %v, want permission denied", err)
	}
	if got, _ := os.ReadFile(file); string(got) != "package run\n" {
		t.Errorf("the readable file changed: %q", got)
	}
}

// Scenario: Writing a writable file (spec agent-sandbox), the agent's side: it can change a
// writable file and add one beside it, and writable wins where both lists match.
func TestWritingWritableFile(t *testing.T) {
	src := tree(t, map[string]string{"internal/run.go": "package run\n", "internal/run_test.go": "package run\n"})
	dst := workspaceDir(t)
	def := "permissions:\n  readable: [\"/internal/\"]\n  writable: [\"/internal/**/*_test.go\"]\n"
	if err := workspace.Build(src, dst, agent, parse(t, def)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"internal/run_test.go", "internal/new_test.go"} {
		if err := asAgent(t, "write", filepath.Join(dst, name)); err != nil {
			t.Errorf("writing %s as the agent: %v", name, err)
		}
	}
	if err := asAgent(t, "write", filepath.Join(dst, "internal/run.go")); err == nil {
		t.Errorf("the agent could write internal/run.go, which is only readable")
	}
}
