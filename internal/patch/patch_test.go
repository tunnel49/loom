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
