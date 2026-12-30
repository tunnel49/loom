package testhook_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/testhook"
)

const tree = "0123456789abcdef0123456789abcdef01234567"

// twoFolders is a repository whose root passes, and whose build/ has a package with a failing test and one that doesn't build.
var twoFolders = map[string]string{
	"go.mod":                  goMod,
	"a/a.go":                  "package a\n\nfunc One() int { return 1 }\n",
	"a/a_test.go":             passing["a/a_test.go"],
	"build/go.mod":            "module example.com/m/build\n\ngo 1.21\n",
	"build/flow/flow.go":      "package flow\n\nconst Name = \"flow\"\n",
	"build/flow/flow_test.go": "package flow\n\nimport \"testing\"\n\nfunc TestFlowName(t *testing.T) {\n\tif Name != \"other\" {\n\t\tt.Error(\"wrong name\")\n\t}\n}\n",
	"build/run/run.go":        "package run\n\nconst Name = undefinedName\n",
	"build/run/run_test.go":   "package run\n\nimport \"testing\"\n\nfunc TestRun(t *testing.T) {}\n",
}

func resultOf(t *testing.T) testhook.Result {
	t.Helper()
	r, found, err := testhook.FromStderr(last + lastResult)
	if err != nil || !found {
		t.Fatalf("no result in %q: %v", last+lastResult, err)
	}
	return r
}

// Scenario: One of two folders fails (spec agent-sandbox): one line for the run, which says that the tests passed in the root and names
// for build/ the test, both packages, and only the second as one that didn't build.
func TestOneOfTwoFoldersFails(t *testing.T) {
	h := repo(t, twoFolders)
	write(t, h.Root, map[string]string{"a/a.go": "package a\n\n// more\nfunc One() int { return 1 }\n"})
	after(t, h, ".", "build")
	if strings.Count(last, "\n") != 1 || !strings.HasPrefix(last, "testhook: ") {
		t.Errorf("the run has more than one line: %q", last)
	}
	for _, want := range []string{"passed in .", "failed in build", "TestFlowName", "example.com/m/build/flow", "example.com/m/build/run", "didn't build: example.com/m/build/run"} {
		if !strings.Contains(last, want) {
			t.Errorf("the log's line lacks %q: %q", want, last)
		}
	}
	if strings.Contains(last, "didn't build: example.com/m/build/flow") {
		t.Errorf("the log's line says that flow didn't build: %q", last)
	}
	r := resultOf(t)
	want := testhook.Folder{Folder: "build", Status: testhook.Failed, Tests: []string{"TestFlowName"},
		Packages: []string{"example.com/m/build/flow", "example.com/m/build/run"}, NoBuild: []string{"example.com/m/build/run"}}
	if len(r.Folders) != 2 || r.Folders[0].Status != testhook.Passed || r.Folders[0].Folder != "." || strings.Join(r.Folders[1].Tests, "") != "TestFlowName" ||
		strings.Join(r.Folders[1].NoBuild, " ") != "example.com/m/build/run" || strings.Join(r.Folders[1].Packages, " ") != strings.Join(want.Packages, " ") {
		t.Errorf("the result is %+v", r)
	}
}

// Scenario: A run in which the code doesn't build (spec agent-sandbox): the package is in the result as one that didn't build.
func TestResultNamesAPackageThatDidntBuild(t *testing.T) {
	h := repo(t, passing)
	write(t, h.Root, map[string]string{"a/a.go": "package a\n\nfunc One() int { return undefinedName }\n"})
	after(t, h, ".")
	r := resultOf(t)
	if len(r.Folders) != 1 || strings.Join(r.Folders[0].NoBuild, " ") != "example.com/m/a" {
		t.Errorf("the result is %+v", r)
	}
}

// Scenario: A folder without tests (spec agent-sandbox): the line says that the root has no tests, and not that they passed.
func TestFolderWithoutTests(t *testing.T) {
	h := repo(t, map[string]string{"go.mod": goMod, "a/a.go": "package a\n"})
	write(t, h.Root, map[string]string{"a/a.go": "package a\n\n// more\n"})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told %q", got)
	}
	if !strings.Contains(last, "no tests in .") || strings.Contains(last, "passed") {
		t.Errorf("the log's line is %q", last)
	}
	r := resultOf(t)
	if len(r.Folders) != 1 || r.Folders[0].Status != testhook.NoTests || testhook.Told(r, true) != "" || testhook.Message(r, tree, true) != "" {
		t.Errorf("the result is %+v", r)
	}
}

// Case: a result that is forged or garbled is not read.
func TestResultCantBeForged(t *testing.T) {
	for name, line := range map[string]string{
		"no folders":      `{"folders":[]}`,
		"a status":        `{"folders":[{"folder":".","status":"fine"}]}`,
		"a folder":        `{"folders":[{"folder":"../x","status":"passed"}]}`,
		"names on a pass": `{"folders":[{"folder":".","status":"passed","tests":["TestA"]}]}`,
		"a field":         `{"folders":[{"folder":".","status":"passed","more_":1}]}`,
		"a name":          `{"folders":[{"folder":".","status":"failed","tests":["a b"]}]}`,
		"not JSON":        `all passed`,
	} {
		if _, found, err := testhook.FromStderr(testhook.ResultPrefix + line + "\n"); found || err == nil {
			t.Errorf("%s: found %v, error %v", name, found, err)
		}
	}
	if _, found, err := testhook.FromStderr("testhook: the Go tests passed in .\n"); found || err != nil {
		t.Errorf("a line for the log is a result: %v, %v", found, err)
	}
}

var fiveNames = []string{"TestA/closes_loom#12", "TestA/#00", "TestA/@octocat", "TestA/GH-1", "TestA/https://example.com/1"}

// Scenario: A test's name that tries to act (spec step-result): the message holds nothing that GitHub acts on, and a reviewer is told the
// names as go test printed them.
func TestNamesThatTryToAct(t *testing.T) {
	r := testhook.Result{Folders: []testhook.Folder{{Folder: ".", Status: testhook.Failed, Tests: fiveNames, Packages: []string{"example.com/m/a"}}}}
	msg := testhook.Message(r, tree, false)
	for _, bad := range []string{"#", "@", "://", "-", "."} {
		if strings.Contains(strings.Replace(msg, "Tests-", "", -1), bad) {
			t.Errorf("the message holds %q:\n%s", bad, msg)
		}
	}
	if regexp.MustCompile(`[A-Za-z0-9_]+/[A-Za-z0-9_]+`).MatchString(msg) {
		t.Errorf("the message holds a path:\n%s", msg)
	}
	got, archived, found, err := testhook.FromMessage("feat: a title\n\n"+msg, tree)
	if err != nil || !found || archived {
		t.Fatalf("found %v, archived %v, error %v", found, archived, err)
	}
	told := testhook.Told(got, false)
	for _, name := range fiveNames {
		if !strings.Contains(told, "`"+name+"`") {
			t.Errorf("the reviewer isn't told %q:\n%s", name, told)
		}
	}
}

const toldPassed = "When the agent that built this commit said that it was done, the factory ran all Go tests in the root and in `build/`. All passed.\n\n" +
	"The tests ran in that agent's sandbox. Tests that lack something there, such as gVisor or a file that the agent wasn't given, skip themselves.\n\n"

const toldArchived = "After that run the factory merged the Change into `openspec/specs/` and moved it to `openspec/changes/archive/`. Tests that read files there have not run on them as they are now.\n\n"

// Scenarios: The tests passed, The Change wasn't archived (spec agent-sandbox): the words of the proposal.
func TestToldThatTheTestsPassed(t *testing.T) {
	r := testhook.Result{Folders: []testhook.Folder{{Folder: ".", Status: testhook.Passed}, {Folder: "build", Status: testhook.Passed}}}
	if got := testhook.Told(r, false); got != toldPassed {
		t.Errorf("told %q", got)
	}
	if got := testhook.Told(r, true); got != toldPassed+toldArchived {
		t.Errorf("told %q", got)
	}
	// Only the folders that had tests are named.
	r.Folders = append([]testhook.Folder{{Folder: "x", Status: testhook.NoTests}}, r.Folders...)
	if got := testhook.Told(r, false); got != toldPassed {
		t.Errorf("told %q", got)
	}
}

// Scenario: Some tests failed (spec agent-sandbox).
func TestToldWhichTestsFailed(t *testing.T) {
	r := testhook.Result{Folders: []testhook.Folder{{Folder: ".", Status: testhook.Passed}, {Folder: "build", Status: testhook.Failed,
		Tests:    []string{"TestFlowName", "TestQueue/empty"},
		Packages: []string{"example.com/loomed/build", "example.com/loomed/build/cmd/run"}, NoBuild: []string{"example.com/loomed/build", "example.com/loomed/build/cmd/run"}}}}
	want := "In the root all passed. In `build/` these tests failed: `TestFlowName`, `TestQueue/empty`. These packages failed: `example.com/loomed/build` (didn't build), `example.com/loomed/build/cmd/run` (didn't build)."
	if got := testhook.Told(r, false); !strings.Contains(got, want) || strings.Contains(got, "All passed") {
		t.Errorf("told %q, want %q in it", got, want)
	}
	r.Folders[1].NoBuild = []string{"example.com/loomed/build/cmd/run"}
	got := testhook.Told(r, false)
	if want := "These packages failed: `example.com/loomed/build`, `example.com/loomed/build/cmd/run` (didn't build)."; !strings.Contains(got, want) {
		t.Errorf("told %q, want %q in it", got, want)
	}
	// Names with backticks are shown as code that they can't close, and packages alone are told as such.
	r.Folders[1] = testhook.Folder{Folder: "build", Status: testhook.Failed, Tests: []string{"Test`a", "Test``b`c"}}
	if got := testhook.Told(r, false); !strings.Contains(got, "`` Test`a ``, ``` Test``b`c ```.") {
		t.Errorf("told %q", got)
	}
	r.Folders[1] = testhook.Folder{Folder: "build", Status: testhook.Failed, Packages: []string{"example.com/m/b"}}
	if got := testhook.Told(r, false); !strings.Contains(got, "In `build/` these packages failed: `example.com/m/b`.") {
		t.Errorf("told %q", got)
	}
	// A package that didn't build and is missing from the failing packages is added, with its mark.
	r.Folders[1] = testhook.Folder{Folder: "build", Status: testhook.Failed, Packages: []string{"example.com/m/a"}, NoBuild: []string{"example.com/m/b"}}
	if got := testhook.Told(r, false); !strings.Contains(got, "In `build/` these packages failed: `example.com/m/a`, `example.com/m/b` (didn't build).") {
		t.Errorf("told %q", got)
	}
	r.Folders[1] = testhook.Folder{Folder: "build", Status: testhook.Failed}
	if got := testhook.Told(r, false); !strings.Contains(got, "In `build/` the tests failed.") {
		t.Errorf("told %q", got)
	}
}

// Case: the message round trip, and what isn't a result of the commit.
func TestMessageRoundTrip(t *testing.T) {
	r := testhook.Result{Folders: []testhook.Folder{{Folder: ".", Status: testhook.Passed}, {Folder: "build", Status: testhook.Failed,
		Tests: []string{"TestFlowName"}, Packages: []string{"example.com/m/b"}, NoBuild: []string{"example.com/m/b"}, More: 3}}}
	msg := "feat: a title\n\n" + testhook.Message(r, tree, true)
	got, archived, found, err := testhook.FromMessage(msg, tree)
	if err != nil || !found || !archived || testhook.Told(got, true) != testhook.Told(r, true) || got.Folders[1].More != 3 {
		t.Fatalf("got %+v, %v, %v, %v", got, archived, found, err)
	}
	other := strings.Repeat("f", 40)
	if _, _, found, err := testhook.FromMessage(msg, other); found || err != nil {
		t.Errorf("another tree: found %v, error %v", found, err)
	}
	if _, _, found, err := testhook.FromMessage("feat: a title\n", tree); found || err != nil {
		t.Errorf("no result: found %v, error %v", found, err)
	}
	for name, garbled := range map[string]string{
		"a folder":      strings.Replace(msg, "build failed", "build", 1),
		"a status":      strings.Replace(msg, " failed ", " fine ", 1),
		"a name":        strings.Replace(msg, "TestFlowName", "Test Flow", 1),
		"an escape":     strings.Replace(msg, "TestFlowName", "Test%2", 1),
		"a count":       strings.Replace(msg, "more=3", "more=x", 1),
		"archived":      strings.Replace(msg, "Tests-Archived: yes\n", "", 1),
		"an unknown":    msg + "Tests-Other: 1\n",
		"twice":         msg + "Tests-Tree: " + tree + "\n",
		"a dash":        strings.Replace(msg, "TestFlowName", "Test-Flow", 1),
		"a hex":         strings.Replace(msg, "TestFlowName", "Test%zz", 1),
		"lower hex":     strings.Replace(msg, "TestFlowName", "Test%2f", 1),
		"two answers":   msg + "Tests-Archived: no\n",
		"an answer":     strings.Replace(msg, "Tests-Archived: yes", "Tests-Archived: maybe", 1),
		"no tests":      msg + "Tests-Folder: x none\n",
		"no status":     msg + "Tests-Folder: x\n",
		"a folder name": msg + "Tests-Folder: %zz passed\n",
		"a key":         strings.Replace(msg, "tests=", "other=", 1),
		"a list":        strings.Replace(msg, "tests=TestFlowName", "tests=", 1),
	} {
		if _, _, found, err := testhook.FromMessage(garbled, tree); !found || err == nil {
			t.Errorf("%s: found %v, error %v", name, found, err)
		}
	}
}

// Case: a message that names a tree that isn't an ID is garbled.
func TestMessageNamesATreeThatIsNoID(t *testing.T) {
	if _, _, found, err := testhook.FromMessage("feat: a title\n\nTests-Tree: abc\n", "abc"); !found || err == nil {
		t.Errorf("found %v, error %v", found, err)
	}
}

// Case: a folder's names are cut to what a result holds.
func TestNamesAreCut(t *testing.T) {
	long := strings.Repeat("a", 499) + "é" // the second byte of é is at 500, which is no start of a character
	many := make([]string, 101)
	for i := range many {
		many[i] = "T"
	}
	many[0] = long
	got, more := testhook.CapNames(many)
	if len(got) != 100 || more != 1 || got[0] != strings.Repeat("a", 499) {
		t.Errorf("got %d names, %d more, first %d bytes", len(got), more, len(got[0]))
	}
}

// Case: a package that go test says has no tests to run is a package without tests, and a cached "ok" is one with tests.
func TestPackageWithoutTestsToRun(t *testing.T) {
	for out, want := range map[string]bool{
		"ok  \texample.com/m/a\t0.004s [no tests to run]\n":                                  false,
		"?   \texample.com/m/b\t[no test files]\n":                                           false,
		"ok  \texample.com/m/a\t0.004s [no tests to run]\nok  \texample.com/m/c\t(cached)\n": true,
		"ok  \texample.com/m/c\t(cached)\n":                                                  true,
	} {
		if got := testhook.HasTests([]byte(out)); got != want {
			t.Errorf("%q: %v", out, got)
		}
	}
	// A folder whose only package has a test file without a test.
	h := repo(t, map[string]string{"go.mod": goMod, "a/a.go": "package a\n", "a/a_test.go": "package a\n\nimport \"testing\"\n\nvar _ = testing.Short\n"})
	write(t, h.Root, map[string]string{"a/a.go": "package a\n\n// more\n"})
	after(t, h, ".")
	if r := resultOf(t); len(r.Folders) != 1 || r.Folders[0].Status != testhook.NoTests {
		t.Errorf("the result is %+v (%q)", r, last)
	}
}

// Scenario: A result that is garbled (spec agent-sandbox): a result with too many names, or a negative count, isn't read.
func TestParseLimitsNames(t *testing.T) {
	many := func(n int) string {
		names := make([]string, n)
		for i := range names {
			names[i] = `"TestA"`
		}
		return strings.Join(names, ",")
	}
	for name, fields := range map[string]string{
		"tests":    `"tests":[` + many(101) + `]`,
		"packages": `"packages":[` + many(101) + `]`,
		"nobuild":  `"nobuild":[` + many(101) + `]`,
		"more":     `"more":-1`,
	} {
		if _, err := testhook.Parse([]byte(`{"folders":[{"folder":".","status":"failed",` + fields + `}]}`)); err == nil {
			t.Errorf("%s: a result over the limit was read", name)
		}
	}
	if _, err := testhook.Parse([]byte(`{"folders":[{"folder":".","status":"failed","tests":[` + many(100) + `]}]}`)); err != nil {
		t.Errorf("100 names: %v", err)
	}
}
