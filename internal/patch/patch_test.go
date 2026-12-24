package patch_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/patch"
)

// workspace gives a step's view holding a.txt, and the agent's workspace, a copy of it, for the test
// to change as the agent does.
func workspace(t *testing.T) (view, ws string) {
	t.Helper()
	view, ws = t.TempDir(), t.TempDir()
	for _, dir := range []string{view, ws} {
		write(t, dir, "a.txt", "a\n")
	}
	return view, ws
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// diff makes the patch from view to ws in its container, for real: it needs rootless Podman and
// gVisor's runsc (LOOM_RUNSC). Without them the test is skipped, unless LOOM_CONTAINER_TESTS is
// set, as in ci, where it fails. log is what the container wrote beside the patch.
func diff(t *testing.T, view, ws string) (p, log string, err error) {
	t.Helper()
	return diffIn(t, "sha1", view, ws)
}

// diffIn is diff in the object format.
func diffIn(t *testing.T, format, view, ws string) (p, log string, err error) {
	t.Helper()
	runsc := os.Getenv("LOOM_RUNSC")
	if runsc == "" {
		if os.Getenv("LOOM_CONTAINER_TESTS") != "" {
			t.Fatal("LOOM_CONTAINER_TESTS is set but LOOM_RUNSC is not")
		}
		t.Skip("no gVisor set up: LOOM_RUNSC is not set")
	}
	var out bytes.Buffer
	if err := patch.Pull(&out); err != nil {
		t.Fatalf("Pull: %v\n%s", err, out.String())
	}
	out.Reset()
	made, err := patch.Diff(runsc, format, view, ws, &out)
	return string(made), out.String(), err
}

// Scenario: Writing a writable file (spec agent-sandbox), the patch's side: a changed file and a
// file added beside it are both in the patch.
func TestWritingWritableFile(t *testing.T) {
	view, ws := workspace(t)
	write(t, ws, "a.txt", "a changed\n")
	write(t, ws, "b.txt", "b added\n")
	p, log, err := diff(t, view, ws)
	if err != nil {
		t.Fatalf("Diff: %v\n%s", err, log)
	}
	for _, want := range []string{"+++ b/a.txt", "+a changed", "+++ b/b.txt", "+b added"} {
		if !strings.Contains(p, want) {
			t.Errorf("patch lacks %q:\n%s", want, p)
		}
	}
}

// Scenario: A link to a secret file (spec agent-sandbox).
func TestLinkToSecretFile(t *testing.T) {
	view, ws := workspace(t)
	// In the workspace's own container path, so that following the link would find the secret.
	write(t, view, "env", "TOKEN=s3cr3t\n")
	write(t, ws, "env", "TOKEN=s3cr3t\n")
	if err := os.Symlink("env", filepath.Join(ws, "notes.txt")); err != nil {
		t.Fatal(err)
	}
	p, log, err := diff(t, view, ws)
	if err != nil {
		t.Fatalf("Diff: %v\n%s", err, log)
	}
	if !strings.Contains(p, "new file mode 120000") || !strings.Contains(p, "\n+env\n") {
		t.Errorf("patch lacks the link notes.txt -> env:\n%s", p)
	}
	if strings.Contains(p, "s3cr3t") {
		t.Errorf("patch holds the target's content:\n%s", p)
	}
}

// Scenario: A .git folder made by the agent (spec agent-sandbox).
func TestGitMadeByAgent(t *testing.T) {
	for name, make := range map[string]func(dir string) error{
		"folder": func(dir string) error { return os.MkdirAll(filepath.Join(dir, ".git", "hooks"), 0o755) },
		"file": func(dir string) error {
			return os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: /proxy\n"), 0o644)
		},
	} {
		t.Run(name, func(t *testing.T) {
			view, ws := workspace(t)
			dir := filepath.Join(ws, "src")
			if err := os.Mkdir(dir, 0o775); err != nil {
				t.Fatal(err)
			}
			if err := make(dir); err != nil {
				t.Fatal(err)
			}
			if p, log, err := diff(t, view, ws); err == nil || p != "" || !strings.Contains(log, "src/.git") {
				t.Errorf("Diff = %q, %v; want no patch and src/.git named in the log:\n%s", p, err, log)
			}
		})
	}
}

// Scenario: Files that would change how git works (spec step-artifacts).
func TestFilesThatWouldChangeHowGitWorks(t *testing.T) {
	view, ws := workspace(t)
	write(t, ws, ".gitignore", "new.txt\n")
	write(t, ws, ".gitattributes", "* filter=upper text eol=crlf -diff\n")
	write(t, ws, ".gitconfig", "[filter \"upper\"]\n\tclean = tr a-z A-Z\n")
	write(t, ws, "new.txt", "new\r\n")
	p, log, err := diff(t, view, ws)
	if err != nil {
		t.Fatalf("Diff: %v\n%s", err, log)
	}
	for _, want := range []string{"+new.txt\n", "+* filter=upper", "+\tclean = tr a-z A-Z\n", "+++ b/new.txt", "+new\r\n"} {
		if !strings.Contains(p, want) {
			t.Errorf("patch lacks %q:\n%s", want, p)
		}
	}
}

// Case (spec step-artifacts, "The patch is made in a container of its own"): the container has no
// network, can write neither folder, and its runsc runs with DirectFS off.
func TestArgs(t *testing.T) {
	bin, calls := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	if err := os.WriteFile(filepath.Join(bin, "podman"), []byte("#!/bin/sh\necho \"$*\" > \"$CALLS\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CALLS", calls)
	if _, err := patch.Diff("/opt/runsc", "sha256", "/the/view", "/the/workspace", os.Stderr); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"--runtime /opt/runsc ", "--runtime-flag directfs=false ", "--network none --runtime-flag network=none ",
		"src=/the/view,dst=/before,ro ", "src=/the/workspace,dst=/after,ro ", "--cap-drop ALL --cap-add DAC_READ_SEARCH ", "--read-only ",
	} {
		if !strings.Contains(string(got), want) {
			t.Errorf("podman's arguments lack %q:\n%s", want, got)
		}
	}
}

// Scenarios: Binary files in a SHA-256 repository, Binary files in a SHA-1 repository (spec
// step-result), in the container for real: a binary file changed, one added and one deleted, and a
// text file changed, in a patch whose object IDs have the repository's format.
func TestBinaryFilesInEveryFormat(t *testing.T) {
	for format, length := range map[string]int{"sha1": 40, "sha256": 64} {
		t.Run(format, func(t *testing.T) {
			view, ws := workspace(t)
			write(t, view, "old.bin", "\x00old\xff")
			write(t, view, "gone.bin", "\x00gone\x80")
			write(t, ws, "old.bin", "\x00old\xff")
			write(t, ws, "gone.bin", "\x00gone\x80")
			write(t, ws, "old.bin", "\x00changed\xff\x00")
			write(t, ws, "new.bin", "\x89PNG\x00new")
			write(t, ws, "a.txt", "a changed\n")
			if err := os.Remove(filepath.Join(ws, "gone.bin")); err != nil {
				t.Fatal(err)
			}
			p, log, err := diffIn(t, format, view, ws)
			if err != nil {
				t.Fatalf("Diff: %v\n%s", err, log)
			}
			for _, line := range strings.Split(p, "\n") {
				if rest, ok := strings.CutPrefix(line, "index "); ok {
					a, b, _ := strings.Cut(rest, " ")
					a, _, _ = strings.Cut(a, "..")
					if _, b, _ = strings.Cut(rest, ".."); len(a) != length || len(strings.Fields(b)[0]) != length {
						t.Errorf("line %q: object IDs aren't %d long", line, length)
					}
				}
			}
			for _, want := range []string{"+++ b/a.txt", "GIT binary patch", "diff --git a/new.bin b/new.bin", "deleted file mode", "diff --git a/old.bin b/old.bin"} {
				if !strings.Contains(p, want) {
					t.Errorf("patch lacks %q:\n%s", want, p)
				}
			}
		})
	}
}
