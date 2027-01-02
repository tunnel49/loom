package approvedchange_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/approvedchange"
)

func write(t *testing.T, dir, name, content string, mode os.FileMode) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)...).CombinedOutput(); err != nil {
		t.Fatalf("git %q: %v: %s", args, err, out)
	}
}

// repo makes a repository with one commit, of a file, an executable one and one in dialekt/.
func repo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "--quiet")
	write(t, dir, "a.txt", "a\n", 0o644)
	write(t, dir, "dialekt/run.sh", "echo\n", 0o755)
	write(t, dir, "x/y.txt", "y\n", 0o644)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "--quiet", "-m", "one")
	return dir
}

// Case (spec approved-change): the program is started in the folder with the Task's number and the file, and what it says is in the error.
func TestPut(t *testing.T) {
	dir, change := t.TempDir(), filepath.Join(t.TempDir(), "change.md")
	program := filepath.Join(t.TempDir(), "put")
	write(t, filepath.Dir(program), "put", "#!/bin/sh\necho \"$1 $PWD\" > ran\n[ \"$1\" != 9 ] || { echo 'no' >&2; exit 1; }\n", 0o755)
	if err := approvedchange.Put(program, dir, "7", change); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "ran")); !strings.HasPrefix(string(got), "7 ") {
		t.Errorf("the program ran as %q", got)
	}
	if err := approvedchange.Put(program, dir, "9", change); err == nil || !strings.Contains(err.Error(), "no") {
		t.Errorf("error %v, want the program's message", err)
	}
	for _, c := range []struct{ program, file string }{{"", change}, {program, "relative.md"}} {
		if err := approvedchange.Put(c.program, dir, "7", c.file); err == nil {
			t.Errorf("Put(%q, %q) has no error", c.program, c.file)
		}
	}
}

// Case (spec approved-change): the files of dialekt/ with their modes, none for a folder that isn't there, and what is the same.
func TestFilesAndReplace(t *testing.T) {
	dir := repo(t)
	files, err := approvedchange.Files(dir)
	if err != nil || len(files) != 1 || !files["dialekt/run.sh"].Executable {
		t.Fatalf("files %v, %v; want the one executable file", files, err)
	}
	if none, err := approvedchange.Files(t.TempDir()); err != nil || len(none) != 0 {
		t.Errorf("files of a folder without dialekt/: %v, %v", none, err)
	}
	if !os.IsNotExist(os.Symlink("a.txt", filepath.Join(dir, "dialekt", "link"))) {
		if linked, err := approvedchange.Files(dir); err != nil || len(linked) != 1 {
			t.Errorf("a link counts: %v, %v", linked, err)
		}
	}
	other := map[string]approvedchange.File{"dialekt/run.sh": {Data: []byte("echo\n"), Executable: false}, "dialekt/README.md": {Data: []byte("r")}}
	if approvedchange.Same(files, other, approvedchange.NotREADME) || !approvedchange.Same(files, files, approvedchange.NotREADME) ||
		approvedchange.Same(files, map[string]approvedchange.File{}, approvedchange.NotREADME) || approvedchange.Same(map[string]approvedchange.File{}, files, approvedchange.NotREADME) {
		t.Error("Same gives the wrong answer")
	}
	want := map[string]approvedchange.File{"dialekt/new.sh": {Data: []byte("n"), Executable: true}, "dialekt/README.md": {Data: []byte("r")}}
	if err := approvedchange.Replace(dir, want, approvedchange.NotREADME); err != nil {
		t.Fatal(err)
	}
	got, _ := approvedchange.Files(dir)
	if len(got) != 1 || !got["dialekt/new.sh"].Executable {
		t.Errorf("after Replace: %v, want new.sh alone, and the README left out", got)
	}
	write(t, dir, "blocker", "", 0o644)
	if err := approvedchange.Replace(dir, map[string]approvedchange.File{"dialekt/x": {}}, func(string) bool { return true }); err != nil {
		t.Fatal(err)
	}
	bad := map[string]approvedchange.File{"blocker/sub/file": {}}
	if err := approvedchange.Replace(dir, bad, func(string) bool { return true }); err == nil {
		t.Error("Replace wrote where a file is")
	}
}

// Case (spec approved-change): the files of a commit, and each way that extracting fails.
func TestExtractAndFetch(t *testing.T) {
	dir := repo(t)
	into := t.TempDir()
	if err := approvedchange.Extract(dir, "HEAD", into); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(filepath.Join(into, "dialekt", "run.sh")); err != nil || info.Mode()&0o111 == 0 {
		t.Errorf("run.sh: %v, %v; want it executable", info, err)
	}
	if err := approvedchange.Extract(dir, "HEAD", filepath.Join(into, "none")); err == nil {
		t.Error("extracted into a folder that isn't there")
	}
	if err := approvedchange.Extract(t.TempDir(), "HEAD", t.TempDir()); err == nil {
		t.Error("extracted from no repository")
	}
	// A file where the commit has a folder, and a folder where it has a file.
	fileFirst := t.TempDir()
	write(t, fileFirst, "x", "", 0o644)
	folderFirst := t.TempDir()
	if err := os.MkdirAll(filepath.Join(folderFirst, "a.txt"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, in := range []string{fileFirst, folderFirst} {
		if err := approvedchange.Extract(dir, "HEAD", in); err == nil {
			t.Errorf("extracted into %s, where the files clash", in)
		}
	}
	if err := approvedchange.Fetch(dir, "file://"+dir, "HEAD"); err != nil {
		t.Errorf("a commit that is there: %v", err)
	}
	if err := approvedchange.Fetch(dir, "file://"+dir, strings.Repeat("0", 40)); err == nil {
		t.Error("fetched a commit that isn't there")
	}
}

// Case (spec approved-change): what is handed on is read back, and what can't be is refused.
func TestHanded(t *testing.T) {
	data, sum := approvedchange.Handed{Commit: "abc", Change: "+x"}.Marshal()
	if sum != approvedchange.Sum(data) {
		t.Errorf("sum %s", sum)
	}
	if h, err := approvedchange.Parse(data); err != nil || h.Commit != "abc" || h.Change != "+x" {
		t.Errorf("parsed %+v, %v", h, err)
	}
	for _, bad := range []string{"not json", `{"change":"x"}`} {
		if _, err := approvedchange.Parse([]byte(bad)); err == nil {
			t.Errorf("parsed %q", bad)
		}
	}
}
