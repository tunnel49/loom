package workspace_test

import (
	"archive/tar"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"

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
// the file and add one beside it; the folder is sticky (the definition opens only some of its files), so it can't remove the
// readable file next to it; and writable wins where both lists match.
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

// Scenario: A new folder (spec agent-sandbox), the workspace's side: a folder that the definition makes
// writable is writable itself, though it holds only folders. One that isn't, only some files in it, isn't.
func TestWritableFolderThatHoldsOnlyFolders(t *testing.T) {
	src := tree(t, map[string]string{"internal/run/run.go": "package run\n", "notes/old/a.txt": "a\n", "notes/old/b.md": "b\n"})
	dst := t.TempDir()
	if err := os.Chmod(dst, 0o755); err != nil { // its mode depends on the umask
		t.Fatal(err)
	}
	if err := workspace.Build(src, dst, parse(t, "permissions:\n  writable: [\"/internal/\", \"/notes/old/*.txt\"]\n")); err != nil {
		t.Fatal(err)
	}
	const whole, part = 0o775, 0o775 | fs.ModeSticky
	for name, want := range map[string]fs.FileMode{
		".": 0o755, "internal": whole, "internal/run": whole, "notes": 0o755, "notes/old": part,
	} {
		if got, _ := perm(t, filepath.Join(dst, name)); got != want {
			t.Errorf("folder %s has mode %v, want %v", name, got, want)
		}
	}
}

// Scenario: A file opened by its name (spec agent-sandbox), the workspace's side: the file is writable and its
// folder isn't, unless another pattern opens that.
func TestFileOpenedByItsName(t *testing.T) {
	src := tree(t, map[string]string{"README.md": "hi\n", "docs/a.md": "a\n", "internal/run.go": "package run\n"})
	dst := t.TempDir()
	if err := os.Chmod(dst, 0o755); err != nil { // its mode depends on the umask
		t.Fatal(err)
	}
	def := "permissions:\n  writable: [\"/README.md\", \"/docs/a.md\", \"/docs/*.md\", \"/internal/\", \"/internal/run.go\"]\n"
	if err := workspace.Build(src, dst, parse(t, def)); err != nil {
		t.Fatal(err)
	}
	const part = 0o775 | fs.ModeSticky
	for name, want := range map[string]fs.FileMode{
		"README.md": 0o664, ".": 0o755, "docs/a.md": 0o664, "docs": part, "internal/run.go": 0o664, "internal": 0o775,
	} {
		if got, _ := perm(t, filepath.Join(dst, name)); got != want {
			t.Errorf("%s has mode %v, want %v", name, got, want)
		}
	}
}

// Scenario: Writing a writable file (spec agent-sandbox), case: the act job gives the workspace
// folder to the workspace group with the setgid bit, which is how every file in it gets that group.
// A folder below one that holds a writable file must keep getting it, or the agent couldn't write
// there.
func TestWritableFilesInNestedFolders(t *testing.T) {
	src := tree(t, map[string]string{"a.txt": "a\n", "notes/b.txt": "b\n", "notes/old/c.txt": "c\n"})
	dst := t.TempDir()
	if err := os.Chmod(dst, 0o755|fs.ModeSetgid); err != nil {
		t.Fatal(err)
	}
	if err := workspace.Build(src, dst, parse(t, "permissions:\n  writable: [\"*.txt\"]\n")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{".", "notes", "notes/old"} {
		info, err := os.Stat(filepath.Join(dst, name))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode()&fs.ModeSetgid == 0 {
			t.Errorf("folder %s has mode %v, want the setgid bit kept", name, info.Mode())
		}
	}
}

// Scenario: A script in the commit (spec agent-sandbox): readable and writable files keep the commit's
// executable bit, and who may write them doesn't change.
func TestExecutableFiles(t *testing.T) {
	src := tree(t, map[string]string{"scripts/run.sh": "echo\n", "internal/run.sh": "echo\n"})
	for _, name := range []string{"scripts/run.sh", "internal/run.sh"} {
		if err := os.Chmod(filepath.Join(src, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	dst := t.TempDir()
	def := "permissions:\n  readable: [\"/scripts/\"]\n  writable: [\"/internal/\"]\n"
	if err := workspace.Build(src, dst, parse(t, def)); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]fs.FileMode{"scripts/run.sh": 0o755, "internal/run.sh": 0o775} {
		if got, _ := perm(t, filepath.Join(dst, name)); got != want {
			t.Errorf("%s has mode %v, want %v", name, got, want)
		}
	}
}

// Pack (mechanics for prepare): files keep git's modes, 644 or 755, whatever else the checkout
// gave them, and the same tree gives the same bytes whatever its files' times.
func TestPackModesAndSameBytes(t *testing.T) {
	pack := func(src string) []byte {
		t.Helper()
		var b bytes.Buffer
		if err := workspace.Pack(src, &b); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	files := map[string]string{"scripts/run.sh": "echo\n", "README.md": "hi\n"}
	a, b := tree(t, files), tree(t, files)
	for _, dir := range []string{a, b} {
		if err := os.Chmod(filepath.Join(dir, "scripts", "run.sh"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(filepath.Join(dir, "README.md"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(b, "README.md"), later, later); err != nil {
		t.Fatal(err)
	}
	got := pack(a)
	if !bytes.Equal(got, pack(b)) {
		t.Errorf("the same tree packed twice gives different bytes")
	}
	modes := map[string]int64{}
	r := tar.NewReader(bytes.NewReader(got))
	for {
		h, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		modes[h.Name] = h.Mode
	}
	if modes["scripts/run.sh"] != 0o755 || modes["README.md"] != 0o644 || len(modes) != 2 {
		t.Errorf("modes = %v (decimal), want scripts/run.sh 755 and README.md 644", modes)
	}
}

// Scenario: The run's workspace (spec step-artifacts), case: an archive prepare packs unpacks to the
// same files at their paths, with their executable bits.
func TestUnpackGivesThePackedFiles(t *testing.T) {
	src := tree(t, map[string]string{"README.md": "hi\n", "scripts/lib/run.sh": "echo\n", "empty": ""})
	if err := os.Chmod(filepath.Join(src, "scripts", "lib", "run.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	var packed bytes.Buffer
	if err := workspace.Pack(src, &packed); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	if err := workspace.Unpack(&packed, dst); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]struct {
		content string
		perm    fs.FileMode
	}{
		"README.md":          {"hi\n", 0o644},
		"scripts/lib/run.sh": {"echo\n", 0o755},
		"empty":              {"", 0o644},
	} {
		content, err := os.ReadFile(filepath.Join(dst, name))
		if err != nil {
			t.Error(err)
			continue
		}
		if got, _ := perm(t, filepath.Join(dst, name)); string(content) != want.content || got != want.perm {
			t.Errorf("%s = %q, mode %o; want %q, mode %o", name, content, got, want.content, want.perm)
		}
	}
}

// Scenario: Files deleted, renamed and moved (spec agent-sandbox), the workspace's side, also for a
// folder inside one that is opened whole: every folder the definition opens whole, at any depth, is
// writable by the group and not sticky, so the agent can delete and rename what is in it and move a
// folder out of it into another; the executable bit of a script there stays.
func TestFoldersOpenedWholeAreNotSticky(t *testing.T) {
	src := tree(t, map[string]string{"internal/a.go": "a\n", "internal/pkg/deep/b.go": "b\n", "internal/pkg/run.sh": "echo\n", "cmd/main.go": "m\n"})
	if err := os.Chmod(filepath.Join(src, "internal/pkg/run.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	if err := workspace.Build(src, dst, parse(t, "permissions:\n  writable: [\"/cmd/\", \"/internal/\"]\n")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cmd", "internal", "internal/pkg", "internal/pkg/deep"} {
		if got, _ := perm(t, filepath.Join(dst, name)); got != 0o775 {
			t.Errorf("folder %s has mode %v, want 775 with no sticky bit", name, got)
		}
	}
	if got, _ := perm(t, filepath.Join(dst, "internal/pkg/run.sh")); got != 0o775 {
		t.Errorf("run.sh has mode %v, want 775", got)
	}
}

// Scenario: A folder opened in part (spec agent-sandbox), the workspace's side: the folder of
// `/docs/*.md` is sticky, so the agent can't delete or rename the pages or the readable file in it.
func TestFolderOpenedInPartStaysSticky(t *testing.T) {
	src := tree(t, map[string]string{"docs/a.md": "a\n", "docs/list.txt": "l\n"})
	dst := t.TempDir()
	if err := workspace.Build(src, dst, parse(t, "permissions:\n  writable: [\"/docs/*.md\"]\n  readable: [\"/docs/list.txt\"]\n")); err != nil {
		t.Fatal(err)
	}
	if got, _ := perm(t, filepath.Join(dst, "docs")); got != 0o775|fs.ModeSticky {
		t.Errorf("docs has mode %v, want 775 and sticky", got)
	}
}
