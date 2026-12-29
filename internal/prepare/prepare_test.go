package prepare_test

import (
	"archive/tar"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/tunnel49/loom/internal/prepare"
	"github.com/tunnel49/loom/internal/prepare/gittest"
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
	const onMain = "instructions: Write it.\npermissions:\n  readable: [\"/internal/\"]\n"
	loom := tree(t, map[string]string{"config/sandbox/write-tests.yaml": onMain})
	commit := tree(t, map[string]string{
		"config/sandbox/write-tests.yaml": "permissions:\n  writable: [\"/\"]\n",
		"internal/run.go":                 "package run\n",
	})
	out := t.TempDir()
	if _, err := prepare.Run(loom, "write-tests", commit, out, "", nil); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(out, "definition.yaml"))
	if err != nil || string(got) != onMain {
		t.Errorf("definition handed on = %q, %v; want main's %q", got, err, onMain)
	}
}

// archive lists the workspace archive prepare wrote to out: each entry's name and mode.
func archive(t *testing.T, out string) map[string]int64 {
	t.Helper()
	f, err := os.Open(filepath.Join(out, "workspace.tar"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	entries := map[string]int64{}
	r := tar.NewReader(f)
	for {
		h, err := r.Next()
		if errors.Is(err, io.EOF) {
			return entries
		}
		if err != nil {
			t.Fatal(err)
		}
		entries[h.Name] = h.Mode
	}
}

// Scenario: A commit with a symlink and an .env file (spec agent-sandbox), for the archive
// prepare hands on: neither is in it, nor a key, a special file or .git.
func TestArchiveSymlinkAndEnvFile(t *testing.T) {
	loom := tree(t, map[string]string{"config/sandbox/s.yaml": "instructions: Write it.\npermissions:\n  readable: [\"/\"]\n"})
	commit := tree(t, map[string]string{
		".env": "TOKEN=x\n", "deploy/server.pem": "key\n", "README.md": "hi\n",
	})
	gittest.Commit(t, commit, nil) // a real .git, which the archive leaves out
	if err := os.Symlink("/etc/passwd", filepath.Join(commit, "link")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(commit, "fifo"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if _, err := prepare.Run(loom, "s", commit, out, "", nil); err != nil {
		t.Fatal(err)
	}
	got := archive(t, out)
	if len(got) != 1 || got["README.md"] == 0 {
		t.Errorf("archive holds %v, want README.md alone", got)
	}
}

// Run (mechanics): prepare records the archive's SHA-256, for the act job to check what it
// unpacks.
func TestRecordsArchiveHash(t *testing.T) {
	loom := tree(t, map[string]string{"config/sandbox/s.yaml": "instructions: Write it.\npermissions:\n  readable: [\"/\"]\n"})
	commit := tree(t, map[string]string{"README.md": "hi\n"})
	out := t.TempDir()
	got, err := prepare.Run(loom, "s", commit, out, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(out, "workspace.tar"))
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("%x", sha256.Sum256(data)); got.SHA256 != want {
		t.Errorf("SHA256 = %q, want %q", got.SHA256, want)
	}
}

// prepareWith runs prepare.Run for step with the environment env, in a loom with files, and gives its output folder.
func prepareWith(t *testing.T, files map[string]string, step string, env map[string]string) (string, error) {
	t.Helper()
	loom := tree(t, files)
	out := t.TempDir()
	_, err := prepare.Run(loom, step, tree(t, map[string]string{"README.md": "hi\n"}), out, "", func(name string) string { return env[name] })
	return out, err
}

const aStep = "instructions: Write it.\npermissions:\n  readable: [\"/\"]\n"

// Scenario: A step in a sandbox (spec sandbox-definition).
func TestAStepInASandbox(t *testing.T) {
	out, err := prepareWith(t, map[string]string{
		"config/sandbox/implement.yaml":       aStep,
		"config/sandbox/implement-other.yaml": "instructions: Write it in other.\npermissions:\n  readable: [\"/other/\"]\n",
		"config/sandbox/agent-image":          "x\n",
	}, "implement", map[string]string{"SANDBOX": "other"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(out, "definition.yaml"))
	if err != nil || !strings.Contains(string(got), "/other/") || strings.Contains(string(got), "Write it.\n") {
		t.Errorf("definition handed on = %q, %v; want implement-other.yaml's", got, err)
	}
}

// Scenario: A step in no sandbox (spec sandbox-definition).
func TestAStepInNoSandbox(t *testing.T) {
	out, err := prepareWith(t, map[string]string{
		"config/sandbox/implement.yaml":       aStep,
		"config/sandbox/implement-other.yaml": "instructions: Other.\n",
		"config/sandbox/agent-image":          "x\n",
	}, "implement", nil)
	got, rerr := os.ReadFile(filepath.Join(out, "definition.yaml"))
	if err != nil || rerr != nil || string(got) != aStep {
		t.Errorf("definition handed on = %q, %v, %v; want implement.yaml's", got, err, rerr)
	}
}

// Scenario: A sandbox that has no definition (spec sandbox-definition), and the same for a name that is a path.
func TestASandboxThatHasNoDefinition(t *testing.T) {
	for _, sandbox := range []string{"missing", "../implement", "a/b"} {
		out, err := prepareWith(t, map[string]string{"config/sandbox/implement.yaml": aStep, "config/sandbox/agent-image": "x\n"},
			"implement", map[string]string{"SANDBOX": sandbox})
		if err == nil {
			t.Errorf("sandbox %q: prepare succeeded", sandbox)
			continue
		}
		if sandbox == "missing" && !strings.Contains(err.Error(), "implement-missing.yaml") {
			t.Errorf("the error %q doesn't name implement-missing.yaml", err)
		}
		if files, _ := os.ReadDir(out); len(files) != 0 {
			t.Errorf("sandbox %q: prepare left %d files", sandbox, len(files))
		}
	}
}

// Scenario: An image that isn't there (spec sandbox-definition), and the same for a name that is a path.
func TestAnImageThatIsNotThere(t *testing.T) {
	for image, want := range map[string]string{"agent-image-gone": "agent-image-gone", "../agent-image": "../agent-image"} {
		out, err := prepareWith(t, map[string]string{
			"config/sandbox/implement.yaml": aStep + "image: " + image + "\n",
			"config/sandbox/agent-image":    "x\n",
		}, "implement", nil)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("image %q: got %v, want an error that names it", image, err)
		}
		if files, _ := os.ReadDir(out); len(files) != 0 {
			t.Errorf("image %q: prepare left %d files", image, len(files))
		}
	}
}
