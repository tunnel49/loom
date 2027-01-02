package result_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tunnel49/loom/internal/definition"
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

// agentPatch gives the patch from files to what change makes of them, as the sandbox hands it back.
func agentPatch(t *testing.T, files map[string]string, change func(workspace string)) []byte {
	t.Helper()
	dir := commit(t, files)
	change(dir)
	if out, err := exec.Command("git", "-C", dir, "add", "--all", "--force").CombinedOutput(); err != nil {
		t.Fatalf("git add: %v: %s", err, out)
	}
	p, err := exec.Command("git", "-C", dir, "diff", "--cached", "--binary", "--no-renames", "--full-index").Output()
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

	r, err := result.Check(onlyTests(t), checkout, p)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if r.Passed() {
		t.Errorf("Check passed a patch changing internal/run/helper.go")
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

	r, err := result.Check(onlyTests(t), checkout, p)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if want := []string{"internal/run/helper.go"}; r.Passed() || !reflect.DeepEqual(r.Outside, want) {
		t.Errorf("Check = %+v, want a failure naming %q", r, want)
	}
}

// Scenario: A patch whose headers name another path (spec step-result): the git header names
// internal/a_test.go, but applying the patch changes internal/a.go.
func TestHeadersNameAnotherPath(t *testing.T) {
	checkout := commit(t, map[string]string{"internal/a.go": "a\n", "internal/a_test.go": "t\n"})
	crafted := []byte("diff --git a/internal/a_test.go b/internal/a_test.go\n" +
		"--- a/internal/a.go\n+++ b/internal/a.go\n@@ -1 +1 @@\n-a\n+b\n")

	r, err := result.Check(onlyTests(t), checkout, crafted)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if want := []string{"internal/a.go"}; r.Passed() || !reflect.DeepEqual(r.Outside, want) {
		t.Errorf("Check = %+v, want a failure naming %q", r, want)
	}
}

// check parses a definition and checks a patch with it on the checkout.
func check(t *testing.T, def string, checkout string, p []byte) result.Result {
	t.Helper()
	d, err := definition.Parse([]byte(def))
	if err != nil {
		t.Fatal(err)
	}
	r, err := result.Check(d, checkout, p)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return r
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

	r, err := result.Check(onlyTests(t), checkout, p)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if left, _ := os.ReadDir(marks); len(left) != 0 {
		t.Errorf("checking ran %d filter or hook (marks left: %v)", len(left), left)
	}
	if want := []string{".gitattributes", ".githooks/pre-commit"}; r.Passed() || !reflect.DeepEqual(r.Outside, want) {
		t.Errorf("Check = %+v, want a failure naming %q", r, want)
	}
}

// Scenario: A write through a link (spec step-result): the step's commit holds a link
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

	r := check(t, "policy:\n  allow: [\"/internal/**/*_test.go\"]\n", checkout, crafted)
	if r.Passed() || !strings.Contains(r.Refused, "internal/data/x_test.go") {
		t.Errorf("Check = %+v, want a refusal naming internal/data/x_test.go", r)
	}
	if left, _ := os.ReadDir(outside); len(left) != 0 {
		t.Errorf("checking wrote %v through the link", left)
	}
}

// Scenario: An executable bit (spec step-result): the agent makes an allowed file and a file
// outside the policy executable; only the policy decides.
func TestExecutableBit(t *testing.T) {
	files := map[string]string{"internal/a_test.go": "a\n", "internal/a.go": "a\n"}
	p := agentPatch(t, files, func(ws string) {
		for _, name := range []string{"internal/a_test.go", "internal/a.go"} {
			if err := os.Chmod(filepath.Join(ws, name), 0o755); err != nil {
				t.Fatal(err)
			}
		}
	})

	r := check(t, "policy:\n  allow: [\"/internal/**/*_test.go\"]\n", commit(t, files), p)
	if want := []string{"internal/a.go"}; r.Passed() || !reflect.DeepEqual(r.Outside, want) {
		t.Errorf("Check = %+v, want a failure naming only %q", r, want)
	}
}

// Scenario: A new file under a hidden file's name (spec step-result): the step's commit holds
// internal/secret_test.go, which the agent's workspace left out, and the agent creates a file
// with that path.
func TestNewFileUnderHiddenName(t *testing.T) {
	checkout := commit(t, map[string]string{"internal/a_test.go": "a\n", "internal/secret_test.go": "s\n"})
	p := agentPatch(t, map[string]string{"internal/a_test.go": "a\n"}, func(ws string) {
		write(t, ws, map[string]string{"internal/secret_test.go": "mine\n"})
	})

	r := check(t, "policy:\n  allow: [\"/internal/**/*_test.go\"]\n", checkout, p)
	if r.Passed() || !strings.Contains(r.Refused, "internal/secret_test.go: already exists") {
		t.Errorf("Check = %+v, want a refusal saying internal/secret_test.go already exists", r)
	}
}

// gitOut runs git in dir and returns its trimmed output.
func gitOut(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// remoteWithBranch makes a bare remote holding the checkout's commit on the step's branch.
func remoteWithBranch(t *testing.T, checkout, branch string) string {
	t.Helper()
	remote := t.TempDir()
	gitOut(t, remote, "init", "--quiet", "--bare")
	gitOut(t, checkout, "push", "--quiet", remote, "HEAD:refs/heads/"+branch)
	return remote
}

// Scenario: The branch moved (spec step-result): case "the branch at the step's commit gets the
// result as a fast-forward".
func TestPushFastForward(t *testing.T) {
	files := map[string]string{"internal/a_test.go": "a\n"}
	checkout := commit(t, files)
	start := gitOut(t, checkout, "rev-parse", "HEAD")
	remote := remoteWithBranch(t, checkout, "implement/1-a")
	p := agentPatch(t, files, func(ws string) { write(t, ws, map[string]string{"internal/a_test.go": "b\n"}) })
	if r := check(t, "policy:\n  allow: [\"/internal/**/*_test.go\"]\n", checkout, p); !r.Passed() {
		t.Fatalf("Check = %+v, want a pass", r)
	}

	if _, err := result.Push(checkout, result.Remote{URL: remote}, "implement/1-a", result.Commit{Name: "t", Email: "t@t", Message: "test: change a"}); err != nil {
		t.Fatalf("Push: %v", err)
	}
	if parent := gitOut(t, remote, "rev-parse", "implement/1-a^"); parent != start {
		t.Errorf("pushed commit's parent = %s, want the step's commit %s", parent, start)
	}
	if got := gitOut(t, remote, "show", "implement/1-a:internal/a_test.go"); got != "b" {
		t.Errorf("pushed internal/a_test.go = %q, want %q", got, "b")
	}
}

// Scenario: The branch moved (spec step-result): the step's branch has a commit the step didn't
// start from.
func TestPushBranchMoved(t *testing.T) {
	files := map[string]string{"internal/a_test.go": "a\n"}
	checkout := commit(t, files)
	remote := remoteWithBranch(t, checkout, "implement/1-a")
	other := commit(t, map[string]string{"internal/a_test.go": "someone else's\n"})
	gitOut(t, other, "push", "--quiet", "--force", remote, "HEAD:refs/heads/implement/1-a")
	moved := gitOut(t, remote, "rev-parse", "implement/1-a")
	p := agentPatch(t, files, func(ws string) { write(t, ws, map[string]string{"internal/a_test.go": "b\n"}) })
	if r := check(t, "policy:\n  allow: [\"/internal/**/*_test.go\"]\n", checkout, p); !r.Passed() {
		t.Fatalf("Check = %+v, want a pass", r)
	}

	_, err := result.Push(checkout, result.Remote{URL: remote}, "implement/1-a", result.Commit{Name: "t", Email: "t@t", Message: "test: change a"})
	if err == nil || !strings.Contains(err.Error(), "rejected") {
		t.Errorf("Push = %v, want git's refusal", err)
	}
	if now := gitOut(t, remote, "rev-parse", "implement/1-a"); now != moved {
		t.Errorf("branch = %s after a refused push, want it left at %s", now, moved)
	}
}

// Scenario: A summary that tries to close its fence (spec step-result): the agent's summary holds
// a fence, a closing keyword and an image link.
func TestSummaryTriesToCloseFence(t *testing.T) {
	summary := "Done.\n```\nCloses #1\n![x](https://example.com/x.png)\n```"

	body := result.PullRequestBody(summary)

	open := strings.Index(body, "\n````text\n")
	if open < 0 {
		t.Fatalf("body has no fence longer than the summary's longest backtick run:\n%s", body)
	}
	inside := body[open+len("\n````text\n"):]
	end := strings.Index(inside, "\n````\n")
	if end < 0 || inside[:end] != summary {
		t.Fatalf("body doesn't hold the summary whole inside its fence:\n%s", body)
	}
	outside := body[:open] + inside[end:]
	for _, s := range []string{"Closes", "#1", "![", "example.com"} {
		if strings.Contains(outside, s) {
			t.Errorf("body shows %q outside the fence:\n%s", s, body)
		}
	}
}

// Scenario: A summary that tries to close its fence (spec step-result): case "a summary over the
// size limit is cut at a whole character, and the body says so".
func TestSummaryOverLimit(t *testing.T) {
	summary := strings.Repeat("é", result.SummaryLimit) // two bytes each

	body := result.PullRequestBody(summary)

	if len(body) > result.SummaryLimit+1024 {
		t.Errorf("body is %d bytes, want the summary cut to %d", len(body), result.SummaryLimit)
	}
	if !utf8.ValidString(body) {
		t.Errorf("body cuts a character in half")
	}
	if !strings.Contains(body, "cut at") {
		t.Errorf("body doesn't say the summary was cut:\n%.300s", body)
	}
}

// Scenario: A patch that changes nothing (spec step-result).
func TestPatchThatChangesNothing(t *testing.T) {
	r := check(t, "policy:\n  allow: [\"/internal/\"]\n", commit(t, map[string]string{"internal/a.go": "a\n"}), nil)
	if r.Passed() || len(r.Changed) > 0 || r.Refused != "" {
		t.Errorf("Check = %+v, want a failure with no change and no refusal", r)
	}
}

// Scenario: A patch within the policy (spec step-result), case: the repository names its objects by
// SHA-256, as loom's does.
func TestSHA256Repository(t *testing.T) {
	t.Setenv("GIT_DEFAULT_HASH", "sha256")
	files := map[string]string{"internal/a_test.go": "a\n"}
	checkout := commit(t, files)
	if got := gitOut(t, checkout, "rev-parse", "--show-object-format"); got != "sha256" {
		t.Fatalf("the checkout's object format is %s", got)
	}
	p := agentPatch(t, files, func(ws string) { write(t, ws, map[string]string{"internal/a_test.go": "b\n"}) })

	r := check(t, "policy:\n  allow: [\"/internal/**/*_test.go\"]\n", checkout, p)
	if want := []string{"internal/a_test.go"}; !r.Passed() || !reflect.DeepEqual(r.Changed, want) {
		t.Errorf("Check = %+v, want a pass that changes %q", r, want)
	}
}

// Scenario: Files deleted, renamed and moved (spec agent-sandbox), case: a patch that deletes one
// allowed file and moves another passes finalize's check, and one that also touches a file outside
// the policy doesn't.
func TestDeleteAndMoveAllowedFiles(t *testing.T) {
	files := map[string]string{"internal/a_test.go": "a\n", "internal/b_test.go": "b\n", "internal/helper.go": "h\n"}
	def := "policy:\n  allow: [\"/internal/**/*_test.go\", \"/cmd/**/*_test.go\"]\n"
	p := agentPatch(t, files, func(ws string) {
		if err := os.Remove(filepath.Join(ws, "internal/a_test.go")); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(ws, "cmd"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(filepath.Join(ws, "internal/b_test.go"), filepath.Join(ws, "cmd/b_test.go")); err != nil {
			t.Fatal(err)
		}
	})
	if r := check(t, def, commit(t, files), p); !r.Passed() {
		t.Errorf("Check = %+v, want a patch that deletes and moves allowed files to pass", r)
	}

	p = agentPatch(t, files, func(ws string) {
		if err := os.Rename(filepath.Join(ws, "internal/helper.go"), filepath.Join(ws, "cmd/helper.go")); err != nil {
			if os.MkdirAll(filepath.Join(ws, "cmd"), 0o755) != nil || os.Rename(filepath.Join(ws, "internal/helper.go"), filepath.Join(ws, "cmd/helper.go")) != nil {
				t.Fatal(err)
			}
		}
	})
	r := check(t, def, commit(t, files), p)
	if want := []string{"cmd/helper.go", "internal/helper.go"}; r.Passed() || !reflect.DeepEqual(r.Outside, want) {
		t.Errorf("Check = %+v, want a failure naming %q", r, want)
	}
}

// Scenario: A script in the commit (spec agent-sandbox), case: a script that Claude Code's Edit
// saves by renaming a new file over it, with the script's mode, is in the patch as a change of
// content only, with no change of mode.
func TestScriptSavedByRename(t *testing.T) {
	files := map[string]string{"internal/run_test.go": "t\n"}
	checkout := commit(t, files)
	write(t, checkout, map[string]string{"internal/run.sh": "echo\n"})
	for _, args := range [][]string{{"add", "."}, {"update-index", "--chmod=+x", "internal/run.sh"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "--quiet", "-m", "script"}} {
		if out, err := exec.Command("git", append([]string{"-C", checkout}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	if err := os.Chmod(filepath.Join(checkout, "internal/run.sh"), 0o775); err != nil {
		t.Fatal(err)
	}
	run := filepath.Join(checkout, "internal/run.sh")
	if err := os.WriteFile(run+".tmp", []byte("echo changed\n"), 0o775); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(run+".tmp", run); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", checkout, "add", "--all", "--force").CombinedOutput(); err != nil {
		t.Fatalf("git add: %v: %s", err, out)
	}
	p, err := exec.Command("git", "-C", checkout, "diff", "--cached", "--binary", "--no-renames", "--full-index").Output()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(p), "mode") || !strings.Contains(string(p), "+echo changed") {
		t.Errorf("patch changes the mode or lacks the change:\n%s", p)
	}
}

// Case (spec approved-change): the index gets files put in and taken out, executable or not, and none of it touches the working tree.
func TestRestage(t *testing.T) {
	dir := commit(t, map[string]string{"dialekt/a.feature": "a\n", "dialekt/b.feature": "b\n", "x.txt": "x\n"})
	if err := result.Restage(dir, []result.Entry{{Path: "dialekt/c.feature", Data: []byte("c\n")}, {Path: "dialekt/run.sh", Data: []byte("r\n"), Executable: true}, {Path: "dialekt/a.feature", Data: []byte("a2\n")}}, []string{"dialekt/b.feature"}); err != nil {
		t.Fatal(err)
	}
	staged, err := result.Staged(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := strings.Join(staged, " "), "dialekt/a.feature dialekt/b.feature dialekt/c.feature dialekt/run.sh"; got != want {
		t.Errorf("staged %q, want %q", got, want)
	}
	if got := gitOut(t, dir, "ls-files", "-s", "dialekt/run.sh"); !strings.HasPrefix(got, "100755") {
		t.Errorf("run.sh is %q in the index, want it executable", got)
	}
	indexed, err := result.Indexed(dir, "dialekt")
	if err != nil || len(indexed) != 3 {
		t.Errorf("indexed %v, %v; want three files", indexed, err)
	}
	if none, err := result.Indexed(dir, "nothing"); err != nil || len(none) != 0 {
		t.Errorf("indexed %v, %v; want none", none, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "dialekt", "c.feature")); err == nil {
		t.Error("the working tree was written")
	}
	// A folder that is no repository gives git's own failures.
	bad := t.TempDir()
	if err := result.Restage(bad, []result.Entry{{Path: "a", Data: []byte("a")}}, []string{"b"}); err == nil {
		t.Error("restaged where there is no index")
	}
	if _, err := result.Indexed(bad, "dialekt"); err == nil {
		t.Error("listed where there is no index")
	}
}
