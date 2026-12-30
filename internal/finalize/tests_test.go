package finalize_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/finalize"
	"github.com/tunnel49/loom/internal/testhook"
)

var (
	rootPassed  = testhook.Folder{Folder: ".", Status: testhook.Passed}
	buildPassed = testhook.Folder{Folder: "build", Status: testhook.Passed}
)

// handed gives the result of the tests as the act job hands it on.
func handed(t *testing.T, folders ...testhook.Folder) string {
	t.Helper()
	data, err := json.Marshal(testhook.Result{Folders: folders})
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// message gives the message of the commit that the first pull request of g has as its head, and the ID of that commit's tree.
func message(t *testing.T, g *gitHub) (text, tree string) {
	t.Helper()
	if len(g.opened) != 1 {
		t.Fatalf("%d pull requests are opened", len(g.opened))
	}
	head := g.opened[0].Head
	return strings.TrimRight(string(git(t, g.repo, "show", "-s", "--format=%B", head)), "\n"), strings.TrimSpace(string(git(t, g.repo, "rev-parse", head+"^{tree}")))
}

// builtChange is the step implement's change that is done: ticked, so that finalize archives it.
var builtChange = building{"implement", "count-words", built(open3, addsRequirement), map[string]string{change + "tasks.md": ticked3}}

// Scenarios: All tests passed, The Change is archived after the run (spec step-result): the first line is the title, the message names the
// commit's own tree and says that the tests of both folders passed, and the pull request holds nothing of it. A reviewer is told so.
func TestMessageHoldsTheResult(t *testing.T) {
	defer finalize.SetToday("2026-12-25")()
	first, g, second, _ := builtChange.runBothWith(t, handed(t, rootPassed, buildPassed))
	if first.code != 0 || second.code != 0 {
		t.Fatalf("exit codes %d and %d:\n%s\n%s", first.code, second.code, first.log, second.log)
	}
	text, tree := message(t, g)
	if title, _, _ := strings.Cut(text, "\n"); title != g.opened[0].Title {
		t.Errorf("the first line is %q, want the title %q", title, g.opened[0].Title)
	}
	result, archived, found, err := testhook.FromMessage(text, tree)
	if err != nil || !found || !archived {
		t.Fatalf("the message holds no result for tree %s: %v, %v, %v:\n%s", tree, found, archived, err, text)
	}
	if len(result.Folders) != 2 || result.Folders[0].Status != testhook.Passed || result.Folders[1].Folder != "build" || result.Folders[1].Status != testhook.Passed {
		t.Errorf("the result is %+v", result)
	}
	if strings.Contains(g.opened[0].Title+g.opened[0].Body, "Tests-") || strings.Contains(g.opened[0].Body, tree) {
		t.Errorf("the pull request holds the result:\n%s\n%s", g.opened[0].Title, g.opened[0].Body)
	}
	checkConventions(t, g.opened[0])
	// "The Change isn't archived": a task isn't ticked.
	unticked := building{"implement", "count-words", built(open3, addsRequirement), map[string]string{"internal/run/a_test.go": "a2\n"}}
	_, g, _, _ = unticked.runBothWith(t, handed(t, rootPassed, buildPassed))
	text, tree = message(t, g)
	if _, archived, found, err := testhook.FromMessage(text, tree); err != nil || !found || archived {
		t.Errorf("found %v, archived %v, %v:\n%s", found, archived, err, text)
	}
}

// Scenario: Handed on with a failing test (spec step-result): the message names the test, the package as one that didn't build, build/ as
// their folder, and the root as a folder in which all passed.
func TestMessageHoldsAFailingTest(t *testing.T) {
	failing := testhook.Folder{Folder: "build", Status: testhook.Failed, Tests: []string{"TestFlowName"},
		Packages: []string{"example.com/loomed/build"}, NoBuild: []string{"example.com/loomed/build"}}
	_, g, _, _ := builtChange.runBothWith(t, handed(t, rootPassed, failing))
	text, tree := message(t, g)
	result, _, found, err := testhook.FromMessage(text, tree)
	if err != nil || !found {
		t.Fatalf("found %v, %v:\n%s", found, err, text)
	}
	told := testhook.Told(result, false)
	for _, want := range []string{"In the root all passed.", "In `build/` these tests failed: `TestFlowName`.", "`example.com/loomed/build` (didn't build)"} {
		if !strings.Contains(told, want) {
			t.Errorf("a reviewer isn't told %q:\n%s", want, told)
		}
	}
	for _, want := range []string{"TestFlowName", "example%2Ecom%2Floomed%2Fbuild"} {
		if !strings.Contains(text, want) {
			t.Errorf("the message lacks %q:\n%s", want, text)
		}
	}
}

// Scenarios: The last run was stopped, Nothing was tested, Another Step (spec step-result): no result for the commit is the title alone.
func TestMessageIsTheTitleAlone(t *testing.T) {
	none := testhook.Folder{Folder: ".", Status: testhook.NoTests}
	for name, b := range map[string]struct {
		building
		tests string
	}{
		"no result was handed on": {builtChange, ""},
		"no folder had tests":     {builtChange, handed(t, none)},
		"another step":            {building{"propose", "count-words", built(ticked3, addsRequirement), map[string]string{change + "tasks.md": ticked3 + "\n"}}, handed(t, rootPassed)},
	} {
		t.Run(name, func(t *testing.T) {
			first, g, second, _ := b.runBothWith(t, b.tests)
			if first.code != 0 || second.code != 0 {
				t.Fatalf("exit codes %d and %d:\n%s\n%s", first.code, second.code, first.log, second.log)
			}
			if text, _ := message(t, g); text != g.opened[0].Title {
				t.Errorf("the message is %q, want the title %q", text, g.opened[0].Title)
			}
		})
	}
}

// Scenario: A test's name that tries to act (spec step-result): the message holds no reference, mention or address, and a reviewer is told
// the names as go test printed them.
func TestNamesThatTryToActAreHarmless(t *testing.T) {
	names := []string{"TestA/closes_loom#12", "TestA/#00", "TestA/@octocat", "TestA/GH-1", "TestA/https://example.com/1"}
	failing := testhook.Folder{Folder: ".", Status: testhook.Failed, Tests: names}
	_, g, _, _ := builtChange.runBothWith(t, handed(t, failing))
	text, tree := message(t, g)
	_, body, _ := strings.Cut(text, "\n")
	for _, bad := range []string{"#", "@", "://", "GH-", "http:", "https:", "www.", "closes "} {
		if strings.Contains(body, bad) {
			t.Errorf("the message holds %q:\n%s", bad, text)
		}
	}
	result, _, found, err := testhook.FromMessage(text, tree)
	if err != nil || !found {
		t.Fatalf("found %v, %v:\n%s", found, err, text)
	}
	told := testhook.Told(result, false)
	for _, name := range names {
		if !strings.Contains(told, "`"+name+"`") {
			t.Errorf("a reviewer isn't told %q:\n%s", name, told)
		}
	}
}

// Scenario: The result can't be read (spec step-result): the pull request is opened, the message is the title alone and the log says why.
func TestUnreadableResultLeavesTheTitleAlone(t *testing.T) {
	for name, tests := range map[string]string{
		"not JSON":   "all passed",
		"no folders": `{"folders":[]}`,
		"a status":   `{"folders":[{"folder":".","status":"fine"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			first, g, second, _ := builtChange.runBothWith(t, tests)
			if first.code != 0 || second.code != 0 || len(g.opened) != 1 {
				t.Fatalf("exit codes %d and %d, %d pull requests:\n%s\n%s", first.code, second.code, len(g.opened), first.log, second.log)
			}
			if text, _ := message(t, g); text != g.opened[0].Title {
				t.Errorf("the message is %q, want the title alone", text)
			}
			if !strings.Contains(second.log, "the result of the tests couldn't be read") {
				t.Errorf("the log doesn't say that the result couldn't be read:\n%s", second.log)
			}
		})
	}
}

// Scenario: The result can't be read (spec step-result): a tests.sealed that can't be opened leaves the title alone, the job goes on and
// its log says why.
func TestUndecryptableResultLeavesTheTitleAlone(t *testing.T) {
	first, g, second, _ := builtChange.runBothSealing(t, "not sealed", false, "")
	if first.code != 0 || second.code != 0 || len(g.opened) != 1 {
		t.Fatalf("exit codes %d and %d, %d pull requests:\n%s\n%s", first.code, second.code, len(g.opened), first.log, second.log)
	}
	if text, _ := message(t, g); text != g.opened[0].Title {
		t.Errorf("the message is %q, want the title alone", text)
	}
	if !strings.Contains(second.log, "the result of the tests couldn't be read") || !strings.Contains(second.log, "decrypting the tests") {
		t.Errorf("the log doesn't say why the result couldn't be read:\n%s", second.log)
	}
}

// Scenario: The result can't be read (spec step-result): what the first run left in RUNNER_TEMP is a folder, not JSON, or a result that
// couldn't be decrypted, and what the first run couldn't keep or remove fails the job. The commit's message is the title alone, with the reason.
func TestKeptResultThatCantBeRead(t *testing.T) {
	for name, kept := range map[string]func(t *testing.T, path string){
		"a folder": func(t *testing.T, path string) { os.Mkdir(path, 0o755) },
		"not JSON": func(t *testing.T, path string) { os.WriteFile(path, []byte("not json"), 0o644) },
		"unreadable": func(t *testing.T, path string) {
			os.WriteFile(path, []byte(`{"unreadable":"Cloud KMS says no"}`), 0o644)
		},
		"not a result": func(t *testing.T, path string) { os.WriteFile(path, []byte(`{"result":"x"}`), 0o644) },
	} {
		t.Run(name, func(t *testing.T) {
			temp := t.TempDir()
			kept(t, filepath.Join(temp, finalize.TestsFile))
			env := map[string]string{"STEP": "implement", "RUNNER_TEMP": temp}
			got, err := finalize.CommitMessage(func(n string) string { return env[n] }, "feat: a title", tree)
			if got != "feat: a title" || err == nil || !strings.Contains(err.Error(), "the result of the tests couldn't be read") {
				t.Errorf("got %q, %v", got, err)
			}
		})
	}
	// A kept result whose folders had no tests holds nothing for the message.
	temp := t.TempDir()
	os.WriteFile(filepath.Join(temp, finalize.TestsFile), []byte(`{"result":"{\"folders\":[{\"folder\":\".\",\"status\":\"none\"}]}"}`), 0o644)
	env := map[string]string{"STEP": "implement", "RUNNER_TEMP": temp}
	if got, err := finalize.CommitMessage(func(n string) string { return env[n] }, "feat: a title", tree); got != "feat: a title" || err != nil {
		t.Errorf("got %q, %v", got, err)
	}
}

const tree = "0123456789abcdef0123456789abcdef01234567"

// Scenario: The result can't be read (spec step-result): a commit whose tree can't be read has the title alone, and the job goes on.
func TestMessageWithoutATree(t *testing.T) {
	env := map[string]string{"STEP": "implement", "COMMIT_DIR": t.TempDir(), "RUNNER_TEMP": t.TempDir()}
	got, warnings := finalize.BuiltMessage(func(n string) string { return env[n] }, "feat: a title")
	if got != "feat: a title" || len(warnings) != 1 || !strings.Contains(warnings[0].Error(), "the commit's tree couldn't be read") {
		t.Errorf("got %q, %v", got, warnings)
	}
}

// Scenario: The result can't be read (spec step-result): what the first run can't remove or write fails it, since a stale result could
// be taken for this one.
func TestResultThatCantBeKept(t *testing.T) {
	artifact := t.TempDir()
	os.WriteFile(filepath.Join(artifact, "tests.sealed"), []byte("x"), 0o644)
	env := map[string]string{"STEP": "implement", "ARTIFACT_DIR": artifact}
	getenv := func(n string) string { return env[n] }
	// The folder isn't there, so nothing can be written in it.
	env["RUNNER_TEMP"] = filepath.Join(t.TempDir(), "missing")
	if err := finalize.KeepTests(getenv, false); err == nil {
		t.Error("no error for a folder that isn't there")
	}
	// What an earlier use left can't be removed.
	env["RUNNER_TEMP"] = t.TempDir()
	stale := filepath.Join(env["RUNNER_TEMP"], finalize.TestsFile)
	os.MkdirAll(filepath.Join(stale, "inside"), 0o755)
	if err := finalize.KeepTests(getenv, false); err == nil {
		t.Error("no error for a stale result that can't be removed")
	}
}

// Scenario: The result can't be read (spec step-result): a job that can't keep the result for its second run fails, and says so.
func TestJobThatCantKeepTheResultFails(t *testing.T) {
	first, _, _, _ := builtChange.runBothSealing(t, handed(t, rootPassed), true, filepath.Join(t.TempDir(), "missing"))
	if first.code == 0 {
		t.Errorf("the job succeeded:\n%s", first.log)
	}
}
