package act_test

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/prepare/gittest"
	"github.com/tunnel49/loom/internal/result"
)

const binaryDefinition = `
instructions: Change the assets.
permissions:
  readable: ["/assets/"]
  writable: ["/assets/"]
policy:
  allow: ["/assets/**"]
`

// Bytes that no text has: a NUL, and bytes that aren't UTF-8.
const (
	oldBin     = "\x00old\xff\xfe\n"
	goneBin    = "\x00gone\x80\n"
	changedBin = "\x00\x01changed\xff\x00"
	newBin     = "\x89PNG\r\n\x1a\n\x00new\xff"
)

// binaryStep is a step on a commit of the assets, with the files it holds.
func binaryStep() step {
	files := map[string]string{"assets/old.bin": oldBin, "assets/gone.bin": goneBin, "assets/a.txt": "a\n"}
	return step{definition: binaryDefinition, commit: files, parent: map[string]string{"README.md": "r\n"}}
}

// agentChangesBinaries makes the agent change old.bin, add new.bin and delete gone.bin.
const agentChangesBinaries = `printf '\000\001changed\377\000' > assets/old.bin; printf '\211PNG\r\n\032\n\000new\377' > assets/new.bin; rm assets/gone.bin`

// finalizes applies the job's patch as finalize does, to a checkout of the step's commit in the
// repository's own object format, and gives the checkout and the result of the check.
func finalizes(t *testing.T, j job, s step) (string, result.Result) {
	t.Helper()
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	p := handedBack(t, j)
	checkout := t.TempDir()
	gittest.Commit(t, checkout, s.parent)
	gittest.Commit(t, checkout, s.commit)
	d, err := definition.Parse([]byte(s.definition))
	if err != nil {
		t.Fatal(err)
	}
	r, err := result.Check(d, checkout, []byte(p))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return checkout, r
}

// inResult gives the content of a file of the checkout's index, where the check left the result.
func inResult(t *testing.T, checkout, name string) []byte {
	t.Helper()
	out, err := exec.Command("git", "-C", checkout, "cat-file", "blob", ":"+filepath.ToSlash(name)).Output()
	if err != nil {
		t.Fatalf("%s isn't in the result: %v", name, err)
	}
	return out
}

// Scenarios: Binary files in a SHA-256 repository, Binary files in a SHA-1 repository (spec
// step-result), and the cases that the act job makes its patch in the format of the step's commit,
// and that a deleted binary file and a changed text file pass in both. The patch is made by the
// container's script, run on this machine's git.
func TestBinaryChangeInEveryRepository(t *testing.T) {
	for _, format := range []string{"sha1", "sha256"} {
		t.Run(format, func(t *testing.T) {
			t.Setenv("GIT_DEFAULT_HASH", format)
			t.Setenv("AGENT_SCRIPT", agentChangesBinaries)
			s := binaryStep()
			j := runStep(t, s, nil, nil)
			checkout, r := finalizes(t, j, s)
			if got := strings.TrimSpace(gitOutput(t, checkout, "rev-parse", "--show-object-format")); got != format {
				t.Fatalf("the checkout's object format is %s, want %s", got, format)
			}
			if !r.Passed() {
				t.Fatalf("the patch doesn't pass: %+v", r)
			}
			for name, want := range map[string]string{
				"assets/old.bin": changedBin, "assets/new.bin": newBin, "assets/a.txt": "a\nChanged in the sandbox.\n",
			} {
				if got := inResult(t, checkout, name); !bytes.Equal(got, []byte(want)) {
					t.Errorf("%s = %q, want %q", name, got, want)
				}
			}
			if out := gitOutput(t, checkout, "ls-files", "--", "assets/gone.bin"); out != "" {
				t.Errorf("assets/gone.bin is still in the result: %q", out)
			}
		})
	}
}

func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(out)
}
