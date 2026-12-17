package result_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/patch"
	"github.com/tunnel49/loom/internal/result"
)

// onlyTests is a definition whose policy allows only Go tests.
func onlyTests(t *testing.T) definition.Definition {
	t.Helper()
	d, err := definition.Parse([]byte("policy:\n  allow: [\"/internal/**/*_test.go\"]\n"))
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// write writes files under dir, making their folders.
func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// commit makes a checkout of a commit holding files, as finalize checks out the step's commit.
func commit(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, files)
	for _, args := range [][]string{
		{"init", "--quiet"}, {"add", "."},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "--quiet", "-m", "step's commit"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	return dir
}

// agentPatch hands the agent a workspace holding files, lets it change them and returns the
// patch the sandbox hands back.
func agentPatch(t *testing.T, files map[string]string, change func(workspace string)) []byte {
	t.Helper()
	workspace, store := t.TempDir(), t.TempDir()
	write(t, workspace, files)
	if err := patch.Record(workspace, store); err != nil {
		t.Fatal(err)
	}
	change(workspace)
	p, err := patch.Diff(workspace, store)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Scenario: One file outside the policy (spec step-result).
func TestOneFileOutsidePolicy(t *testing.T) {
	files := map[string]string{
		"internal/run/a_test.go": "a\n", "internal/run/b_test.go": "b\n",
		"internal/run/c_test.go": "c\n", "internal/run/helper.go": "h\n",
	}
	checkout := commit(t, files)
	p := agentPatch(t, files, func(ws string) {
		write(t, ws, map[string]string{
			"internal/run/a_test.go": "a2\n", "internal/run/b_test.go": "b2\n",
			"internal/run/c_test.go": "c2\n", "internal/run/helper.go": "h2\n",
		})
	})

	r, err := result.Judge(onlyTests(t), checkout, p)
	if err != nil {
		t.Fatalf("Judge: %v", err)
	}
	if r.Passed() {
		t.Errorf("Judge passed a patch changing internal/run/helper.go")
	}
	if want := []string{"internal/run/helper.go"}; !reflect.DeepEqual(r.Outside, want) {
		t.Errorf("Outside = %q, want %q", r.Outside, want)
	}
}

// Scenario: A deleted file (spec step-result): the agent deletes a readable file in a folder it
// owns, and the policy doesn't allow that path.
func TestDeletedFile(t *testing.T) {
	files := map[string]string{"internal/run/a_test.go": "a\n", "internal/run/helper.go": "h\n"}
	checkout := commit(t, files)
	p := agentPatch(t, files, func(ws string) {
		if err := os.Remove(filepath.Join(ws, "internal/run/helper.go")); err != nil {
			t.Fatal(err)
		}
	})

	r, err := result.Judge(onlyTests(t), checkout, p)
	if err != nil {
		t.Fatalf("Judge: %v", err)
	}
	if want := []string{"internal/run/helper.go"}; r.Passed() || !reflect.DeepEqual(r.Outside, want) {
		t.Errorf("Judge = %+v, want a failure naming %q", r, want)
	}
}

// Scenario: A patch whose headers name another path (spec step-result): the git header names
// internal/a_test.go, but applying the patch changes internal/a.go.
func TestHeadersNameAnotherPath(t *testing.T) {
	checkout := commit(t, map[string]string{"internal/a.go": "a\n", "internal/a_test.go": "t\n"})
	crafted := []byte("diff --git a/internal/a_test.go b/internal/a_test.go\n" +
		"--- a/internal/a.go\n+++ b/internal/a.go\n@@ -1 +1 @@\n-a\n+b\n")

	r, err := result.Judge(onlyTests(t), checkout, crafted)
	if err != nil {
		t.Fatalf("Judge: %v", err)
	}
	if want := []string{"internal/a.go"}; r.Passed() || !reflect.DeepEqual(r.Outside, want) {
		t.Errorf("Judge = %+v, want a failure naming %q", r, want)
	}
}

// judge parses a definition and judges a patch with it on the checkout.
func judge(t *testing.T, def string, checkout string, p []byte) result.Result {
	t.Helper()
	d, err := definition.Parse([]byte(def))
	if err != nil {
		t.Fatal(err)
	}
	r, err := result.Judge(d, checkout, p)
	if err != nil {
		t.Fatalf("Judge: %v", err)
	}
	return r
}

// Scenario: A protected name in another case (spec sandbox-definition): broad patterns match
// docs/.Claude/settings.json and Claude.MD, but only a pattern naming the exact path allows a
// protected name.
func TestProtectedNameInAnotherCase(t *testing.T) {
	files := map[string]string{"docs/a.md": "a\n"}
	checkout := commit(t, files)
	p := agentPatch(t, files, func(ws string) {
		write(t, ws, map[string]string{"docs/.Claude/settings.json": "{}\n", "Claude.MD": "x\n", "docs/a.md": "b\n"})
	})

	r := judge(t, "policy:\n  allow: [\"/docs/\", \"*.md\", \"*.MD\"]\n", checkout, p)
	if want := []string{"Claude.MD", "docs/.Claude/settings.json"}; r.Passed() || !reflect.DeepEqual(r.Outside, want) {
		t.Errorf("Judge = %+v, want a failure naming %q", r, want)
	}

	named := judge(t, "policy:\n  allow: [\"/docs/a.md\", \"/Claude.MD\", \"/docs/.Claude/settings.json\"]\n", commit(t, files), p)
	if !named.Passed() {
		t.Errorf("Judge = %+v, want a pass when the exact paths are named", named)
	}
}

// Scenario: A patch adding a git hook and a filter (spec step-result): finalize's checkout knows a
// filter and has a hook that would leave a mark if git ran them; the patch asks for the filter
// in .gitattributes and adds a hooks folder.
func TestPatchAddingHookAndFilter(t *testing.T) {
	files := map[string]string{"internal/a_test.go": "a\n"}
	checkout := commit(t, files)
	marks := t.TempDir()
	for _, args := range [][]string{
		{"config", "filter.evil.clean", "touch " + marks + "/clean; cat"},
		{"config", "filter.evil.smudge", "touch " + marks + "/smudge; cat"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", checkout}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	hook := "#!/bin/sh\ntouch " + marks + "/hook\n"
	for _, name := range []string{"post-index-change", "post-checkout", "pre-commit"} {
		if err := os.WriteFile(filepath.Join(checkout, ".git/hooks", name), []byte(hook), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	p := agentPatch(t, files, func(ws string) {
		write(t, ws, map[string]string{
			".gitattributes": "* filter=evil\n", ".githooks/pre-commit": hook, "internal/a_test.go": "b\n",
		})
	})

	r, err := result.Judge(onlyTests(t), checkout, p)
	if err != nil {
		t.Fatalf("Judge: %v", err)
	}
	if left, _ := os.ReadDir(marks); len(left) != 0 {
		t.Errorf("judging ran %d filter or hook (marks left: %v)", len(left), left)
	}
	if want := []string{".gitattributes", ".githooks/pre-commit"}; r.Passed() || !reflect.DeepEqual(r.Outside, want) {
		t.Errorf("Judge = %+v, want a failure naming %q", r, want)
	}
}

// Scenario: A symlink (spec step-result): at paths the policy allows, the agent adds a link to a
// file in the repository and links that lead out of it, are absolute, or reach .git or a
// protected name; the definition names none of them. Only the link inside passes on the policy.
func TestSymlink(t *testing.T) {
	files := map[string]string{"internal/run/a_test.go": "a\n"}
	links := map[string]string{
		"internal/run/b_test.go": "a_test.go",
		"internal/run/c_test.go": "../../../etc/passwd",
		"internal/run/d_test.go": "/etc/passwd",
		"internal/run/e_test.go": "../../.git/config",
		"internal/run/f_test.go": "../../Claude.md",
	}
	p := agentPatch(t, files, func(ws string) {
		for name, target := range links {
			if err := os.Symlink(target, filepath.Join(ws, name)); err != nil {
				t.Fatal(err)
			}
		}
	})

	r := judge(t, "policy:\n  allow: [\"/internal/**/*_test.go\"]\n", commit(t, files), p)
	want := []result.Entry{
		{Path: "internal/run/c_test.go", Kind: "symlink"}, {Path: "internal/run/d_test.go", Kind: "symlink"},
		{Path: "internal/run/e_test.go", Kind: "symlink"}, {Path: "internal/run/f_test.go", Kind: "symlink"},
	}
	if r.Passed() || !reflect.DeepEqual(r.Unsafe, want) || len(r.Outside) != 0 {
		t.Errorf("Judge = %+v, want a failure naming only the links %q", r, want)
	}

	named := judge(t, "policy:\n  allow: [\"/internal/run/b_test.go\", \"/internal/run/c_test.go\", "+
		"\"/internal/run/d_test.go\", \"/internal/run/e_test.go\", \"/internal/run/f_test.go\"]\n", commit(t, files), p)
	if !named.Passed() {
		t.Errorf("Judge = %+v, want a pass when the definition names the links' paths", named)
	}
}

// Scenario: A symlink (spec step-result), a write through a link: the step's commit holds a link
// to a folder outside the checkout, and a crafted patch adds a file under it.
func TestWriteThroughLink(t *testing.T) {
	checkout := commit(t, map[string]string{"internal/a_test.go": "a\n"})
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(checkout, "internal/data")); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"add", "internal/data"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "--quiet", "-m", "link"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", checkout}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	crafted := []byte("diff --git a/internal/data/x_test.go b/internal/data/x_test.go\nnew file mode 100644\n" +
		"--- /dev/null\n+++ b/internal/data/x_test.go\n@@ -0,0 +1 @@\n+x\n")

	r := judge(t, "policy:\n  allow: [\"/internal/**/*_test.go\"]\n", checkout, crafted)
	if r.Passed() || !strings.Contains(r.Refused, "internal/data/x_test.go") {
		t.Errorf("Judge = %+v, want a refusal naming internal/data/x_test.go", r)
	}
	if left, _ := os.ReadDir(outside); len(left) != 0 {
		t.Errorf("judging wrote %v through the link", left)
	}
}

// Scenario: A symlink (spec step-result), a submodule: a crafted patch adds a submodule at a path
// the policy allows, and the definition doesn't name that path.
func TestSubmodule(t *testing.T) {
	files := map[string]string{"internal/a_test.go": "a\n"}
	id := "1111111111111111111111111111111111111111"
	crafted := []byte("diff --git a/internal/sub_test.go b/internal/sub_test.go\nnew file mode 160000\n" +
		"index 0000000000000000000000000000000000000000.." + id + "\n" +
		"--- /dev/null\n+++ b/internal/sub_test.go\n@@ -0,0 +1 @@\n+Subproject commit " + id + "\n")

	r := judge(t, "policy:\n  allow: [\"/internal/**/*_test.go\"]\n", commit(t, files), crafted)
	if want := []result.Entry{{Path: "internal/sub_test.go", Kind: "submodule"}}; r.Passed() || !reflect.DeepEqual(r.Unsafe, want) {
		t.Errorf("Judge = %+v, want a failure naming the submodule %q", r, want)
	}

	named := judge(t, "policy:\n  allow: [\"/internal/sub_test.go\"]\n", commit(t, files), crafted)
	if !named.Passed() {
		t.Errorf("Judge = %+v, want a pass when the definition names the submodule's path", named)
	}
}

// Scenario: An executable bit (spec step-result): the agent makes an allowed file executable and
// adds a new executable one; the definition names neither. A change to the content of a file
// that was already executable is not a new executable.
func TestExecutableBit(t *testing.T) {
	files := map[string]string{"internal/a_test.go": "a\n", "internal/c_test.go": "c\n"}
	checkout := commit(t, files)
	if err := os.Chmod(filepath.Join(checkout, "internal/c_test.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"add", "internal/c_test.go"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "--quiet", "-m", "x"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", checkout}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	p := agentPatch(t, files, func(ws string) {
		write(t, ws, map[string]string{"internal/b_test.go": "b\n", "internal/c_test.go": "c2\n"})
		for _, name := range []string{"internal/a_test.go", "internal/b_test.go", "internal/c_test.go"} {
			if err := os.Chmod(filepath.Join(ws, name), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	})

	r := judge(t, "policy:\n  allow: [\"/internal/**/*_test.go\"]\n", checkout, p)
	want := []result.Entry{{Path: "internal/a_test.go", Kind: "executable"}, {Path: "internal/b_test.go", Kind: "executable"}}
	if r.Passed() || !reflect.DeepEqual(r.Unsafe, want) {
		t.Errorf("Judge = %+v, want a failure naming %q", r, want)
	}
}
