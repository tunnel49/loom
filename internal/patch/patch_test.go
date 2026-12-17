package patch_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/patch"
)

// record hands in a workspace holding a.txt and records it, as the sandbox job does before the
// agent starts.
func record(t *testing.T) (workspace, store string) {
	t.Helper()
	workspace, store = t.TempDir(), t.TempDir()
	if err := os.WriteFile(filepath.Join(workspace, "a.txt"), []byte("a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := patch.Record(workspace, store); err != nil {
		t.Fatalf("Record: %v", err)
	}
	return workspace, store
}

// Scenario: A link to a secret file (spec agent-sandbox).
func TestLinkToSecretFile(t *testing.T) {
	workspace, store := record(t)
	secret := filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(secret, []byte("TOKEN=s3cr3t\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(workspace, "notes.txt")); err != nil {
		t.Fatal(err)
	}

	p, err := patch.Diff(workspace, store)
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	text := string(p)
	if !strings.Contains(text, "new file mode 120000") || !strings.Contains(text, "+"+secret) {
		t.Errorf("patch lacks the link notes.txt -> %s:\n%s", secret, text)
	}
	if strings.Contains(text, "s3cr3t") {
		t.Errorf("patch holds the target's content:\n%s", text)
	}
}

// Scenario: A .git folder made by the agent (spec agent-sandbox).
func TestGitMadeByAgent(t *testing.T) {
	for name, make := range map[string]func(dir string) error{
		"folder": func(dir string) error { return os.MkdirAll(filepath.Join(dir, ".git", "hooks"), 0o755) },
		"file":   func(dir string) error { return os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: /proxy\n"), 0o644) },
	} {
		t.Run(name, func(t *testing.T) {
			workspace, store := record(t)
			dir := filepath.Join(workspace, "src")
			if err := os.Mkdir(dir, 0o775); err != nil {
				t.Fatal(err)
			}
			if err := make(dir); err != nil {
				t.Fatal(err)
			}
			if p, err := patch.Diff(workspace, store); err == nil || !strings.Contains(err.Error(), "src/.git") {
				t.Errorf("Diff = %q, %v; want an error naming src/.git", p, err)
			}
		})
	}
}

// Scenario: Writing a writable file (spec agent-sandbox), the patch's side: a changed file and a
// file added beside it are both in the patch.
func TestWritingWritableFile(t *testing.T) {
	workspace, store := record(t)
	if err := os.WriteFile(filepath.Join(workspace, "a.txt"), []byte("a changed\n"), 0o664); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, "b.txt"), []byte("b added\n"), 0o664); err != nil {
		t.Fatal(err)
	}
	p, err := patch.Diff(workspace, store)
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	for _, want := range []string{"+++ b/a.txt", "+a changed", "+++ b/b.txt", "+b added"} {
		if !strings.Contains(string(p), want) {
			t.Errorf("patch lacks %q:\n%s", want, p)
		}
	}
}
