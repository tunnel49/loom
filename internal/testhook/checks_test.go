package testhook_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/loom/internal/testhook"
)

// standIn is a golangci-lint that prints the file lint.out of the folder it runs in, and fails when that has something, as
// golangci-lint does with findings. It is a stand-in so that the tests don't need the real one.
const standIn = "#!/bin/sh\nif [ -s lint.out ]; then cat lint.out; exit 1; fi\nexit 0\n"

// withLinter puts a golangci-lint with the script on the PATH.
func withLinter(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "golangci-lint"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// lrepo is repo for a repository with a list of linters, and a golangci-lint that reads lint.out.
func lrepo(t *testing.T, files map[string]string) testhook.Hook {
	t.Helper()
	withLinter(t, standIn)
	all := map[string]string{"config/golangci.yaml": "version: \"2\"\n"}
	for k, v := range files {
		all[k] = v
	}
	return repo(t, all)
}

const tallyBase = "package tally\n\nfunc Add(a, b int) int {\n\treturn a + b\n}\n"
const tallyTest = "package tally\n\nimport \"testing\"\n\nfunc TestAdd(t *testing.T) {\n\tif Add(1, 2) != 3 {\n\t\tt.Error(\"no\")\n\t}\n}\n"

var tally = map[string]string{
	"go.mod":                       goMod,
	"internal/tally/tally.go":      tallyBase,
	"internal/tally/tally_test.go": tallyTest,
}

// withSub is tallyBase and a function whose return on line 12 no test runs.
const withSub = tallyBase + "\nfunc Sub(a, b int) int {\n\tif a < 0 {\n\t\treturn 0\n\t}\n\treturn a - b\n}\n"

const subTest = tallyTest + "\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 1) != 2 || Sub(-1, 1) != 0 {\n\t\tt.Error(\"no\")\n\t}\n}\n"

// Scenario: A new line without a test (spec agent-sandbox), with the words of the proposal.
func TestNewLineWithoutTest(t *testing.T) {
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": withSub})
	got := after(t, h, ".")
	// No test calls Sub: lines 8, 9 and 11 are its code.
	for _, want := range []string{"internal/tally/tally.go:8: if a < 0 {", "internal/tally/tally.go:9: return 0", "internal/tally/tally.go:11: return a - b"} {
		if !strings.Contains(got, want) {
			t.Errorf("the agent isn't told %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "tally.go:4") {
		t.Errorf("the agent is told of an old line:\n%s", got)
	}
	if !strings.HasSuffix(got, testhook.AskLeft) || !strings.Contains(testhook.AskLeft, "give your whole report again, with what is left and why") {
		t.Errorf("the agent isn't asked for its report again:\n%s", got)
	}
	if !strings.Contains(last, "passed in .") || !strings.Contains(last, "3 changed lines that no test runs") || !strings.Contains(last, "0 new findings") {
		t.Errorf("the log has %q", last)
	}
}

// Scenario: The agent adds the test (spec agent-sandbox).
func TestAgentAddsTheTest(t *testing.T) {
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": withSub})
	if got := after(t, h, "."); got == "" {
		t.Fatal("the agent isn't told of the lines")
	}
	write(t, h.Root, map[string]string{"internal/tally/tally_test.go": subTest})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told %q", got)
	}
	if !strings.Contains(last, "0 changed lines that no test runs") {
		t.Errorf("the log has %q", last)
	}
}

// Scenario: Old code without a test (spec agent-sandbox).
func TestOldCodeWithoutTest(t *testing.T) {
	h := lrepo(t, map[string]string{"go.mod": goMod, "internal/tally/tally.go": withSub, "internal/tally/tally_test.go": tallyTest})
	write(t, h.Root, map[string]string{"internal/tally/tally.go": strings.Replace(withSub, "return a + b", "return b + a", 1)})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told %q", got)
	}
}

// Scenario: The tests run once for both (spec agent-sandbox): a test notes each run in a file outside of the repository.
func TestTestsRunOnceForBoth(t *testing.T) {
	note := filepath.Join(t.TempDir(), "runs")
	t.Setenv("LOOM_TEST_NOTE", note)
	notes := "package tally\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestNote(t *testing.T) {\n\tf, err := os.OpenFile(os.Getenv(\"LOOM_TEST_NOTE\"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)\n\tif err != nil {\n\t\tt.Fatal(err)\n\t}\n\tf.WriteString(\"run\\n\")\n\tf.Close()\n}\n"
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": withSub, "internal/tally/note_test.go": notes})
	if got := after(t, h, "."); !strings.Contains(got, "tally.go:11") {
		t.Errorf("the agent isn't told of the line:\n%s", got)
	}
	data, _ := os.ReadFile(note)
	if n := strings.Count(string(data), "run"); n != 1 {
		t.Errorf("the tests ran %d times", n)
	}
}

// Scenario: A line in build/ while a test in the root fails (spec agent-sandbox).
func TestLineInBuildWhileRootFails(t *testing.T) {
	h := lrepo(t, map[string]string{"go.mod": goMod, "internal/tally/tally.go": tallyBase, "internal/tally/tally_test.go": tallyTest,
		"build/go.mod": "module example.com/m/build\n\ngo 1.21\n", "build/job.go": "package build\n\nfunc Job() int {\n\treturn 1\n}\n"})
	write(t, h.Root, map[string]string{
		"internal/tally/tally.go":      withSub,
		"internal/tally/tally_test.go": strings.Replace(tallyTest, "!= 3", "!= 4", 1),
		"build/job.go":                 "package build\n\nfunc Job() int {\n\treturn 1\n}\n\nfunc More() int {\n\treturn 2\n}\n",
	})
	got := after(t, h, ".", "build")
	for _, want := range []string{"TestAdd", "build/job.go:8: return 2"} {
		if !strings.Contains(got, want) {
			t.Errorf("the agent isn't told %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "internal/tally/tally.go:") {
		t.Errorf("the agent is told of a line in the root:\n%s", got)
	}
	if !strings.HasSuffix(got, testhook.Ask) {
		t.Errorf("the agent isn't asked as for failing tests:\n%s", got)
	}
	if strings.Index(got, "TestAdd") > strings.Index(got, "job.go:8") {
		t.Errorf("the failing test doesn't come first:\n%s", got)
	}
}

// Scenario: Code that can't be measured (spec agent-sandbox).
func TestCodeThatCantBeMeasured(t *testing.T) {
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": withSub,
		"internal/tally/other.go": "package tally\n\n//line tally.go:1\nfunc Other() {}\n"})
	got := after(t, h, ".")
	if !strings.Contains(got, "internal/tally/other.go") || !strings.Contains(got, "//line") {
		t.Errorf("the agent isn't told which file has the comment:\n%s", got)
	}
	if !strings.Contains(last, "couldn't be looked up") {
		t.Errorf("the log has %q", last)
	}
}

// Scenario: A repository without a list of linters (spec agent-sandbox).
func TestRepositoryWithoutList(t *testing.T) {
	withLinter(t, standIn)
	h := repo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": withSub, "lint.out": "x.go:1:1: bad (errcheck)\n"})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told %q", got)
	}
	if strings.Contains(last, "changed line") || strings.Contains(last, "finding") {
		t.Errorf("the log has %q", last)
	}
}

// Scenario: All tests pass (spec agent-sandbox), in a repository with a list of linters: the agent is told nothing, and the log
// counts none.
func TestAllPassWithList(t *testing.T) {
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": strings.Replace(tallyBase, "a + b", "b + a", 1)})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told %q", got)
	}
	if !strings.HasPrefix(last, "testhook: the Go tests passed in .\n") || !strings.Contains(last, "0 changed lines that no test runs, 0 new findings") {
		t.Errorf("the log has %q", last)
	}
}

const skipping = "package tally\n\nimport \"testing\"\n\nfunc TestNeedsGVisor(t *testing.T) { t.Skip(\"no gVisor set up: LOOM_RUNSC is not set\") }\n\nfunc TestNeedsGVisorToo(t *testing.T) { t.Skip(\"no gVisor set up: LOOM_RUNSC is not set\") }\n"

// Scenario: A test that needs gVisor (spec agent-sandbox), with the words of the proposal.
func TestTestThatNeedsGVisor(t *testing.T) {
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": withSub, "internal/tally/skip_test.go": skipping})
	got := after(t, h, ".")
	line := strings.Index(got, "tally.go:11")
	note := strings.Index(got, "These tests skipped themselves here for want of something. Ci has gVisor and Podman and runs those that need them. If one of these runs a line above, that line needs no other test: name both in your report.\n")
	want := "`internal/tally` (no gVisor set up: LOOM_RUNSC is not set): TestNeedsGVisor, TestNeedsGVisorToo\n"
	if line < 0 || note < line || !strings.Contains(got, want) {
		t.Errorf("the agent isn't told as it should be (line %d, note %d):\n%s", line, note, got)
	}
	if strings.Contains(got, "--- SKIP") || strings.Contains(got, "=== RUN") {
		t.Errorf("the agent gets what -v prints:\n%s", got)
	}
}

// Scenario: No test skipped itself (spec agent-sandbox).
func TestNoTestSkipped(t *testing.T) {
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": withSub})
	got := after(t, h, ".")
	if !strings.Contains(got, "tally.go:11") || strings.Contains(got, "skipped") {
		t.Errorf("the agent is told:\n%s", got)
	}
}

// The agent gets of failing tests what it gets today, with the coverage on and without -v: no line of a passing test.
func TestFailingTestsOutputWithCoverage(t *testing.T) {
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally_test.go": strings.Replace(tallyTest, "!= 3", "!= 4", 1) +
		"\nfunc TestQuiet(t *testing.T) { t.Log(\"quiet\") }\n"})
	got := after(t, h, ".")
	for _, want := range []string{"Failing tests: TestAdd", "Failing packages: example.com/m/internal/tally", "--- FAIL: TestAdd", "tally_test.go:7: no"} {
		if !strings.Contains(got, want) {
			t.Errorf("the agent isn't told %q:\n%s", want, got)
		}
	}
	for _, not := range []string{"=== RUN", "--- PASS", "quiet", "coverage"} {
		if strings.Contains(got, not) {
			t.Errorf("the agent is told %q:\n%s", not, got)
		}
	}
	if strings.Contains(last, "changed line") {
		t.Errorf("the log counts lines of a folder that failed: %q", last)
	}
}

// Scenario: A new finding (spec agent-sandbox), with the words of the proposal.
func TestNewFinding(t *testing.T) {
	h := lrepo(t, tally)
	f := "internal/tally/tally.go:9:14: Error return value of `os.WriteFile` is not checked (errcheck)"
	write(t, h.Root, map[string]string{"lint.out": f + "\n"})
	got := after(t, h, ".")
	if want := "The linters in `config/golangci.yaml` find this in what you changed:\n" + f; !strings.Contains(got, want) {
		t.Errorf("the agent isn't told of the finding:\n%s", got)
	}
	if !strings.HasSuffix(got, testhook.AskLeft) {
		t.Errorf("the agent isn't asked for its report again:\n%s", got)
	}
	if !strings.Contains(last, "1 new finding") {
		t.Errorf("the log has %q", last)
	}
}

// Scenario: A finding that was there before (spec agent-sandbox): its line has moved.
func TestFindingThatWasThere(t *testing.T) {
	old := "internal/tally/tally.go:9:14: Error return value of `os.WriteFile` is not checked (errcheck)\n"
	h := lrepo(t, map[string]string{"go.mod": goMod, "internal/tally/tally.go": tallyBase, "internal/tally/tally_test.go": tallyTest, "lint.out": old})
	write(t, h.Root, map[string]string{
		"internal/tally/tally.go":      "package tally\n\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n" + tallyBase[len("package tally\n"):],
		"internal/tally/tally_test.go": tallyTest + "\nfunc TestSub(t *testing.T) {\n\tif Sub(3, 1) != 2 {\n\t\tt.Error(\"no\")\n\t}\n}\n",
		"lint.out":                     strings.Replace(old, ":9:", ":14:", 1),
	})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told %q", got)
	}
	if !strings.Contains(last, "0 new findings") {
		t.Errorf("the log has %q", last)
	}
}

// Scenario: A function that was too complex and has grown (spec agent-sandbox).
func TestFunctionGrown(t *testing.T) {
	text := "internal/tally/tally.go:3:6: cognitive complexity %d of func `Add` is high (> 30) (gocognit)\n"
	h := lrepo(t, map[string]string{"go.mod": goMod, "internal/tally/tally.go": tallyBase, "internal/tally/tally_test.go": tallyTest, "lint.out": fmt.Sprintf(text, 37)})
	write(t, h.Root, map[string]string{"lint.out": fmt.Sprintf(text, 47)})
	got := after(t, h, ".")
	if !strings.Contains(got, "cognitive complexity 47") || !strings.Contains(got, "(gocognit)") || strings.Contains(got, "37") {
		t.Errorf("the agent isn't told of the function:\n%s", got)
	}
}

// Scenario: A finding in build/ (spec agent-sandbox): told once, with the path from the root.
func TestFindingInBuild(t *testing.T) {
	h := lrepo(t, map[string]string{"go.mod": goMod, "internal/tally/tally.go": tallyBase, "internal/tally/tally_test.go": tallyTest,
		"build/go.mod": "module example.com/m/build\n\ngo 1.21\n", "build/job.go": "package build\n\nfunc Job() int {\n\treturn 1\n}\n"})
	write(t, h.Root, map[string]string{"build/lint.out": "job.go:12:2: Error return value of `os.WriteFile` is not checked (errcheck)\n"})
	got := after(t, h, ".", "build")
	if n := strings.Count(got, "build/job.go:12"); n != 1 {
		t.Errorf("the agent is told %d times:\n%s", n, got)
	}
}

// Scenario: The agent leaves some of it (spec agent-sandbox): the second "done" ends it, and the tests ran once.
func TestAgentLeavesSome(t *testing.T) {
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": withSub, "lint.out": "internal/tally/tally.go:9:14: bad (errcheck)\n"})
	if got := after(t, h, "."); !strings.Contains(got, "tally.go:11") || !strings.Contains(got, "(errcheck)") {
		t.Fatalf("the agent isn't told of both:\n%s", got)
	}
	if again := after(t, h, "."); again != "" || last != "" {
		t.Errorf("a second stop without a change got %q, logged %q", again, last)
	}
}

// Scenario: More than fits (spec agent-sandbox).
func TestMoreThanFits(t *testing.T) {
	var src, lint strings.Builder
	src.WriteString(tallyBase + "\nfunc Many(x int) int {\n")
	for i := 0; i < 300; i++ {
		src.WriteString("\tx += 1\n")
	}
	src.WriteString("\treturn x\n}\n")
	for i := 0; i < 100; i++ {
		fmt.Fprintf(&lint, "internal/tally/tally.go:%d:2: something is wrong (errcheck)\n", i+1)
	}
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": src.String(), "lint.out": lint.String()})
	got := after(t, h, ".")
	if n := len([]rune(strings.TrimSuffix(got, "\n\n"+testhook.AskLeft))); n > 8000 {
		t.Errorf("the agent gets %d characters", n)
	}
	if !strings.Contains(got, "left out") || !strings.HasSuffix(got, testhook.AskLeft) || !strings.Contains(got, "tally.go:8: x += 1") {
		t.Errorf("the agent isn't told as it should be:\n%.400s", got)
	}
	if i := strings.Index(got, "The linters in"); i >= 0 && i < strings.Index(got, "tally.go:8:") {
		t.Errorf("the findings come before the lines")
	}
}

// Scenario: An image without golangci-lint (spec agent-sandbox): the PATH has go and git and no linter.
func TestImageWithoutGolangciLint(t *testing.T) {
	bin := t.TempDir()
	for _, name := range []string{"go", "git"} {
		p, err := exec.LookPath(name)
		if err != nil {
			t.Skip("no " + name)
		}
		if err := os.Symlink(p, filepath.Join(bin, name)); err != nil {
			t.Fatal(err)
		}
	}
	h := lrepo(t, tally)
	t.Setenv("PATH", bin)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": withSub})
	got := after(t, h, ".")
	if !strings.Contains(got, "tally.go:11") || strings.Contains(got, "linters") {
		t.Errorf("the agent is told:\n%s", got)
	}
	if !strings.Contains(last, "golangci-lint is missing") {
		t.Errorf("the log has %q", last)
	}
}

// Scenario: golangci-lint fails (spec agent-sandbox): an error of its own, and a run that is stopped.
func TestGolangciLintFails(t *testing.T) {
	for name, script := range map[string]string{
		"error":   "#!/bin/sh\necho 'the config is wrong' >&2\necho '" + strings.Repeat("and so on ", 40) + "' >&2\nexit 3\n",
		"timeout": "#!/bin/sh\nexec sleep 60\n",
	} {
		t.Run(name, func(t *testing.T) {
			h := lrepo(t, tally)
			withLinter(t, script)
			h.LintTimeout = time.Second
			write(t, h.Root, map[string]string{"internal/tally/tally.go": strings.Replace(tallyBase, "a + b", "b + a", 1)})
			start := time.Now()
			if got := after(t, h, "."); got != "" {
				t.Errorf("the agent is told %q", got)
			}
			if time.Since(start) > 30*time.Second {
				t.Errorf("golangci-lint wasn't stopped")
			}
			want := "the config is wrong"
			if name == "timeout" {
				want = "stopped after 1s"
			}
			if !strings.Contains(last, "the linters gave no result") || !strings.Contains(last, want) {
				t.Errorf("the log has %q", last)
			}
		})
	}
}

func TestLintLimitIsTwoMinutes(t *testing.T) {
	if testhook.LintLimit != 2*time.Minute {
		t.Errorf("LintLimit = %v", testhook.LintLimit)
	}
}

// Scenario: The numbers of two runs (spec agent-sandbox): 3 lines and 2 findings, then 1 line and none; the agent isn't told the log's counts.
func TestNumbersOfTwoRuns(t *testing.T) {
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": withSub, "lint.out": "internal/tally/tally.go:1:1: a (errcheck)\ninternal/tally/tally.go:2:1: b (errcheck)\n"})
	told := after(t, h, ".")
	if !strings.Contains(last, "3 changed lines that no test runs, 2 new findings") {
		t.Errorf("the first log has %q", last)
	}
	if strings.Contains(told, "new findings") {
		t.Errorf("the agent is told the log's counts:\n%s", told)
	}
	write(t, h.Root, map[string]string{"internal/tally/tally.go": strings.Replace(withSub, "\tif a < 0 {\n\t\treturn 0\n\t}\n", "", 1), "lint.out": ""})
	told = after(t, h, ".")
	if !strings.Contains(last, "in .: 1 changed line that no test runs, 0 new findings") {
		t.Errorf("the second log has %q (the agent was told %q)", last, told)
	}
}

// Case: what a vendor folder holds isn't the agent's change, and is not looked at.
func TestVendorFolderIsPassedOver(t *testing.T) {
	h := lrepo(t, map[string]string{"go.mod": goMod, "internal/tally/tally.go": tallyBase, "internal/tally/tally_test.go": tallyTest,
		"vendor/example.com/dep/dep.go": "package dep\n\nfunc D() int {\n\treturn 1\n}\n"})
	write(t, h.Root, map[string]string{"vendor/example.com/dep/dep.go": "package dep\n\nfunc D() int {\n\treturn 2\n}\n", "internal/tally/tally.go": strings.Replace(tallyBase, "a + b", "b + a", 1)})
	got := after(t, h, "internal/tally/../..")
	if strings.Contains(got, "dep.go") {
		t.Errorf("the agent is told of the vendor folder:\n%s", got)
	}
	if _, err := os.Stat(h.State + "-base/vendor"); err != nil {
		t.Errorf("the vendor folder isn't linked in the files of the start: %v", err)
	}
}

// Case: git is missing: the lines can't be looked up, which is logged, and the agent is held back no more than for the rest.
func TestGitMissing(t *testing.T) {
	bin := t.TempDir()
	p, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go")
	}
	if err := os.Symlink(p, filepath.Join(bin, "go")); err != nil {
		t.Fatal(err)
	}
	h := lrepo(t, tally)
	t.Setenv("PATH", bin)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": withSub})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told %q", got)
	}
	if !strings.Contains(last, "changed lines couldn't be looked up: git diff") {
		t.Errorf("the log has %q", last)
	}
}

// Case: a Go file that is added and empty has no line to test.
func TestEmptyNewFile(t *testing.T) {
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/empty.go": "package tally\n"})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told %q", got)
	}
}

// Case: the linters can't be run on the files as the agent got them.
func TestLintFailsOnTheStart(t *testing.T) {
	h := lrepo(t, tally)
	withLinter(t, "#!/bin/sh\ncase \"$PWD\" in *-base*) echo 'broken' >&2; exit 3;; esac\necho 'internal/tally/tally.go:1:1: bad (errcheck)'\nexit 1\n")
	write(t, h.Root, map[string]string{"internal/tally/tally.go": strings.Replace(tallyBase, "a + b", "b + a", 1)})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told %q", got)
	}
	if !strings.Contains(last, "the linters gave no result: as the agent got the files: golangci-lint failed") {
		t.Errorf("the log has %q", last)
	}
}

// Case: code that doesn't build, and a skip with no reason, in a folder with checks; and the skips of a package in the root and of
// a folder of its own.
func TestBuildFailureAndSkipsWithChecks(t *testing.T) {
	h := lrepo(t, tally)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": "package tally\n\nfunc Add(a, b int) int {\n\treturn undefinedName\n}\n"})
	got := after(t, h, ".")
	if !strings.Contains(got, "undefined: undefinedName") || !strings.Contains(got, "example.com/m/internal/tally") || strings.Count(got, "undefined: undefinedName") != 1 {
		t.Errorf("the agent isn't told of the build:\n%s", got)
	}
	h = lrepo(t, map[string]string{"go.mod": goMod, "root.go": "package m\n\nfunc F() int {\n\treturn 1\n}\n", "build/go.mod": "module example.com/m/build\n\ngo 1.21\n",
		"build/b.go": "package build\n"})
	write(t, h.Root, map[string]string{
		"root.go":         "package m\n\nfunc F() int {\n\treturn 1\n}\n\nfunc G() int {\n\treturn 1\n}\n",
		"root_test.go":    "package m\n\nimport \"testing\"\n\nfunc TestSkipsQuietly(t *testing.T) { t.Skip() }\n",
		"build/b.go":      "package build\n\nfunc B() int {\n\treturn 1\n}\n",
		"build/b_test.go": "package build\n\nimport \"testing\"\n\nfunc TestB1(t *testing.T) { t.Skip(\"no podman\") }\n\nfunc TestB2(t *testing.T) { t.Skip(\"no gVisor\") }\n",
	})
	got = after(t, h, ".", "build")
	for _, want := range []string{"`.` (no reason given): TestSkipsQuietly", "`build` (no gVisor): TestB2", "`build` (no podman): TestB1", "root.go:8: return 1", "build/b.go:4: return 1"} {
		if !strings.Contains(got, want) {
			t.Errorf("the agent isn't told %q:\n%s", want, got)
		}
	}
	if strings.Index(got, "no gVisor") > strings.Index(got, "no podman") {
		t.Errorf("the skips are not in order:\n%s", got)
	}
}

// Case: the JSON of go test, with a line that isn't JSON, and a package whose build failed in two variants.
func TestFromJSON(t *testing.T) {
	raw := strings.Join([]string{
		`{"ImportPath":"m/a","Action":"build-output","Output":"a.go:1: broken\n"}`,
		`{"ImportPath":"m/a [m/a.test]","Action":"build-output","Output":"a.go:1: broken\n"}`,
		`not json at all`,
		`{"Action":"output","Package":"m/b","Test":"TestX","Output":"=== RUN   TestX\n"}`,
		`{"Action":"output","Package":"m/b","Test":"TestX","Output":"    x_test.go:3: because\n"}`,
		`{"Action":"output","Package":"m/b","Test":"TestX","Output":"--- SKIP: TestX (0.00s)\n"}`,
		`{"Action":"skip","Package":"m/b","Test":"TestX"}`,
		`{"Action":"output","Package":"m/b","Output":"PASS\n"}`,
	}, "\n")
	plain, skips := testhook.FromJSONForTest(raw)
	if plain != "a.go:1: broken\nnot json at all\n" || len(skips) != 1 || skips[0] != "m/b TestX because" {
		t.Errorf("plain %q, skips %q", plain, skips)
	}
	// A package that has only the plain build output keeps it.
	plain, _ = testhook.FromJSONForTest(`{"ImportPath":"m/a","Action":"build-output","Output":"x\n"}`)
	if plain != "x\n" {
		t.Errorf("plain %q", plain)
	}
}

// Case: the JSON of a failing test, as go test writes it: the "--- FAIL" line before what the test printed, the failing subtest
// inside its parent, the passing tests left out, a blank line kept, and a package with no tests (in one piece or two) gone.
func TestFromJSONWritesAFailureAsGoTestDoes(t *testing.T) {
	ev := func(action, test, out, typ string) string {
		b, _ := json.Marshal(map[string]string{"Action": action, "Package": "m/a", "Test": test, "Output": out, "OutputType": typ})
		return string(b)
	}
	raw := strings.Join([]string{
		ev("output", "TestA", "=== RUN   TestA\n", "frame"),
		ev("output", "TestA", "    a_test.go:4: before\n", ""),
		ev("output", "TestA/sub", "=== RUN   TestA/sub\n", "frame"),
		ev("output", "TestA/sub", "    a_test.go:5: in sub\n", ""),
		ev("output", "TestA/sub", "    a_test.go:5: sub bad\n", "error"),
		ev("output", "TestA/sub", "--- FAIL: TestA/sub (0.00s)\n", "frame"),
		ev("fail", "TestA/sub", "", ""),
		ev("output", "TestA", "\n", ""),
		ev("output", "TestA", "    a_test.go:7: parent bad\n", "error"),
		ev("output", "TestA", "--- FAIL: TestA (0.00s)\n", "frame"),
		ev("fail", "TestA", "", ""),
		ev("output", "TestOk", "=== RUN   TestOk\n", "frame"),
		ev("output", "TestOk", "    a_test.go:9: quiet\n", ""),
		ev("output", "TestOk", "--- PASS: TestOk (0.00s)\n", "frame"),
		ev("pass", "TestOk", "", ""),
		ev("output", "", "\tm/none\t\tcoverage: 0.0% of statements\n", ""),
		ev("output", "", "\tm/split\t", ""),
		ev("output", "", "\tcoverage: 0.0% of statements\n", ""),
		ev("output", "", "coverage: 0.0% of statements in ./...\n", ""),
		ev("output", "", "FAIL\n", "frame"),
	}, "\n")
	want := "--- FAIL: TestA (0.00s)\n    a_test.go:4: before\n    --- FAIL: TestA/sub (0.00s)\n        a_test.go:5: in sub\n        a_test.go:5: sub bad\n\n    a_test.go:7: parent bad\nFAIL\n"
	if plain, _ := testhook.FromJSONForTest(raw); plain != want {
		t.Errorf("plain:\n%q\nwant:\n%q", plain, want)
	}
}

// Case: a subtest whose name holds a "/" belongs to the longest test name before it, as plain go test writes it.
func TestFromJSONSubtestNamesWithSlashes(t *testing.T) {
	ev := func(action, test, out, typ string) string {
		b, _ := json.Marshal(map[string]string{"Action": action, "Package": "m/a", "Test": test, "Output": out, "OutputType": typ})
		return string(b)
	}
	raw := strings.Join([]string{
		ev("run", "TestX", "", ""),
		ev("run", "TestX/GET_/a", "", ""),
		ev("output", "TestX/GET_/a", "    a_test.go:5: get bad\n", "error"),
		ev("fail", "TestX/GET_/a", "", ""),
		ev("run", "TestX/repos/x/y", "", ""),
		ev("run", "TestX/repos/x/y/z", "", ""),
		ev("output", "TestX/repos/x/y/z", "    a_test.go:6: deep bad\n", "error"),
		ev("fail", "TestX/repos/x/y/z", "", ""),
		ev("fail", "TestX/repos/x/y", "", ""),
		ev("fail", "TestX", "", ""),
	}, "\n")
	plain, _ := testhook.FromJSONForTest(raw)
	for _, s := range []string{"get bad", "deep bad"} {
		if !strings.Contains(plain, s) {
			t.Errorf("%q is missing in %q", s, plain)
		}
	}
	if !strings.Contains(plain, "    a_test.go:5: get bad") || !strings.Contains(plain, "        a_test.go:6: deep bad") {
		t.Errorf("the depth is wrong in %q", plain)
	}
}

// Case: no run of golangci-lint starts when the hook has been at work for its budget.
func TestGolangciLintNotStartedLate(t *testing.T) {
	h := lrepo(t, tally)
	withLinter(t, "#!/bin/sh\nexit 0\n")
	h.Started = time.Now().Add(-testhook.HookBudget - time.Second)
	write(t, h.Root, map[string]string{"internal/tally/tally.go": strings.Replace(tallyBase, "a + b", "b + a", 1)})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told %q", got)
	}
	if !strings.Contains(last, "the linters gave no result") || !strings.Contains(last, "not started") {
		t.Errorf("the log has %q", last)
	}
}

// Case: what a timeout or a panic prints is kept when the test it is given to has passed already.
func TestFromJSONKeepsWhatComesAfterAPass(t *testing.T) {
	ev := func(action, test, out string) string {
		b, _ := json.Marshal(map[string]string{"Action": action, "Package": "m/a", "Test": test, "Output": out})
		return string(b)
	}
	raw := strings.Join([]string{
		ev("output", "TestOk", "    a_test.go:9: quiet\n"),
		ev("pass", "TestOk", ""),
		ev("output", "TestOk", "panic: test timed out after 3s\n"),
		ev("output", "TestOk", "running tests:\n\tTestStuck (3s)\n"),
	}, "\n")
	want := "panic: test timed out after 3s\nrunning tests:\n\tTestStuck (3s)\n"
	if plain, _ := testhook.FromJSONForTest(raw); plain != want {
		t.Errorf("plain %q, want %q", plain, want)
	}
}

const sourceOld = "package tally\n\nimport \"os\"\n\nfunc Add(a, b int) int {\n\tos.Remove(\"old\")\n\treturn a + b\n}\n"

// Case: a finding is added above an old one with the same file, linter and text: the new one is named, not the old one.
func TestNewFindingAboveAnOldOne(t *testing.T) {
	text := "Error return value of `os.Remove` is not checked (errcheck)"
	h := lrepo(t, map[string]string{"go.mod": goMod, "internal/tally/tally.go": sourceOld, "internal/tally/tally_test.go": tallyTest,
		"lint.out": "internal/tally/tally.go:6:11: " + text + "\n"})
	write(t, h.Root, map[string]string{
		"internal/tally/tally.go": strings.Replace(sourceOld, "\tos.Remove(\"old\")\n", "\tos.Remove(\"new\")\n\tos.Remove(\"old\")\n", 1),
		"lint.out":                "internal/tally/tally.go:6:11: " + text + "\ninternal/tally/tally.go:7:11: " + text + "\n",
	})
	got := after(t, h, ".")
	if !strings.Contains(got, "internal/tally/tally.go:6:11: "+text) || strings.Contains(got, "tally.go:7:") {
		t.Errorf("the agent is told:\n%s", got)
	}
}

// Case: a Go file that the agent moves is compared with the file it was: its old untested line and its old finding are not new.
func TestMovedFile(t *testing.T) {
	text := "Error return value of `os.Remove` is not checked (errcheck)"
	old := sourceOld + "\nfunc Sub(a, b int) int {\n\treturn a - b\n}\n"
	h := lrepo(t, map[string]string{"go.mod": goMod, "internal/tally/tally.go": old, "internal/tally/tally_test.go": tallyTest,
		"lint.out": "internal/tally/tally.go:6:11: " + text + "\n"})
	if err := os.Remove(filepath.Join(h.Root, "internal/tally/tally.go")); err != nil {
		t.Fatal(err)
	}
	write(t, h.Root, map[string]string{
		"internal/tally/sum.go": "// Package tally adds.\n" + old,
		"lint.out":              "internal/tally/sum.go:7:11: " + text + "\n",
	})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told:\n%s", got)
	}
	if !strings.Contains(last, "0 changed lines that no test runs, 0 new findings") {
		t.Errorf("the log has %q", last)
	}
	// A new line in the moved file is still told of.
	write(t, h.Root, map[string]string{"internal/tally/sum.go": "// Package tally adds.\n" + old + "\nfunc Mul(a, b int) int {\n\treturn a * b\n}\n"})
	if got := after(t, h, "."); !strings.Contains(got, "internal/tally/sum.go:16: ") {
		t.Errorf("the agent isn't told of the new line:\n%s", got)
	}
}

// Case: a file that can't be read when the files are kept: the checks are left out, and the log says so.
func TestFilesThatCantBeKept(t *testing.T) {
	withLinter(t, standIn)
	root := t.TempDir()
	files := map[string]string{"config/golangci.yaml": "version: \"2\"\n", "secret.txt": "x"}
	for k, v := range tally {
		files[k] = v
	}
	write(t, root, files)
	if err := os.Chmod(filepath.Join(root, "secret.txt"), 0); err != nil {
		t.Fatal(err)
	}
	h := testhook.Hook{Root: root, State: filepath.Join(t.TempDir(), "state"), Timeout: "5m"}
	h.SessionStart()
	write(t, root, map[string]string{"internal/tally/tally.go": withSub})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told:\n%s", got)
	}
	if !strings.Contains(last, "the checks of lines and linters are left out: the files as the agent got them couldn't be kept: ") ||
		!strings.Contains(last, "secret.txt") || !strings.Contains(last, "the Go tests passed in .") {
		t.Errorf("the log has %q", last)
	}
}

// Case: failing output cut to the limit and an untested line in another folder: the agent still gets the failing test.
func TestLongFailureKeepsItsTestsBesideALine(t *testing.T) {
	h := lrepo(t, map[string]string{"go.mod": goMod, "internal/tally/tally.go": tallyBase, "internal/tally/tally_test.go": tallyTest,
		"build/go.mod": "module example.com/m/build\n\ngo 1.21\n", "build/job.go": "package build\n\nfunc Job() int {\n\treturn 1\n}\n"})
	var noisy strings.Builder
	noisy.WriteString("\t\tfor i := 0; i < 400; i++ {\n\t\t\tt.Log(\"a long line of output that fills the room the agent has, number\", i)\n\t\t}\n")
	write(t, h.Root, map[string]string{
		"internal/tally/tally_test.go": strings.Replace(tallyTest, "!= 3 {", "!= 4 {\n"+noisy.String(), 1),
		"build/job.go":                 "package build\n\nfunc Job() int {\n\treturn 1\n}\n\nfunc More() int {\n\treturn 2\n}\n",
	})
	got := after(t, h, ".", "build")
	if !strings.Contains(got, "TestAdd") || !strings.Contains(got, "a long line of output") {
		t.Errorf("the agent isn't told of the failing test:\n%.600s", got)
	}
	if n := len([]rune(got)); n > 8000+len(testhook.Ask)+2 {
		t.Errorf("the agent gets %d characters", n)
	}
}

// Case: a skip reason of several lines, and a log around it, are given whole.
func TestFromJSONGivesTheWholeSkipReason(t *testing.T) {
	ev := func(action, test, out string) string {
		b, _ := json.Marshal(map[string]string{"Action": action, "Package": "m/a", "Test": test, "Output": out})
		return string(b)
	}
	raw := strings.Join([]string{
		ev("output", "TestX", "    a_test.go:3: before\n"),
		ev("output", "TestX", "    a_test.go:4: no gVisor set up:\n        LOOM_RUNSC is not set\n"),
		ev("output", "TestX", "    a_test.go:9: after\n"),
		ev("skip", "TestX", ""),
	}, "\n")
	if _, skips := testhook.FromJSONForTest(raw); len(skips) != 1 || skips[0] != "m/a TestX before no gVisor set up: LOOM_RUNSC is not set after" {
		t.Errorf("skips %q", skips)
	}
}

// Case: a package that ends its output without a newline, and a test that prints before its "run" event, keep what they print.
func TestFromJSONPartialLinesAndUnannouncedTests(t *testing.T) {
	ev := func(action, test, out string) string {
		b, _ := json.Marshal(map[string]string{"Action": action, "Package": "m/a", "Test": test, "Output": out})
		return string(b)
	}
	raw := strings.Join([]string{
		ev("output", "TestA", "    a_test.go:1: bad\n"),
		ev("fail", "TestA", ""),
		ev("output", "TestHung", "panic: test timed out\n"),
		ev("output", "", "FAIL m/a"),
	}, "\n")
	if plain, _ := testhook.FromJSONForTest(raw); !strings.Contains(plain, "FAIL m/a\n") || !strings.Contains(plain, "panic: test timed out\n") || !strings.Contains(plain, "a_test.go:1: bad") {
		t.Errorf("plain %q", plain)
	}
}

// Case: two files that the agent moves, the more alike one first, and findings of one text nearest to their old lines.
func TestTwoMovedFilesAndNearestFindings(t *testing.T) {
	text := "Error return value of `os.Remove` is not checked (errcheck)"
	a := "package tally\n\nimport \"os\"\n\nfunc A() {\n\tos.Remove(\"a\")\n\tos.Remove(\"a2\")\n}\n"
	b := "package tally\n\nimport \"os\"\n\nfunc B() {\n\tos.Remove(\"b\")\n}\n"
	files := map[string]string{"go.mod": goMod, "internal/tally/tally.go": tallyBase, "internal/tally/tally_test.go": tallyTest,
		"internal/tally/a.go": a, "internal/tally/b.go": b, "internal/tally/c.go": strings.Replace(b, "B()", "C()", 1),
		"lint.out": "internal/tally/a.go:6:11: " + text + "\ninternal/tally/a.go:7:11: " + text + "\ninternal/tally/b.go:6:11: " + text + "\n"}
	h := lrepo(t, files)
	for _, f := range []string{"a", "b", "c"} {
		if err := os.Rename(filepath.Join(h.Root, "internal/tally/"+f+".go"), filepath.Join(h.Root, "internal/tally/"+f+"2.go")); err != nil {
			t.Fatal(err)
		}
	}
	write(t, h.Root, map[string]string{"lint.out": "internal/tally/a2.go:6:11: " + text + "\ninternal/tally/a2.go:8:11: " + text + "\ninternal/tally/b2.go:6:11: " + text + "\n"})
	if got := after(t, h, "."); strings.Contains(got, "a2.go") || strings.Contains(got, "b2.go") {
		t.Errorf("the agent is told of old findings:\n%s", got)
	}
}

// Case: findings of one text on lines of one text, and on lines that were edited: each old finding is taken by the nearest.
func TestNearestOldFinding(t *testing.T) {
	text := "Error return value of `os.Remove` is not checked (errcheck)"
	two := "package tally\n\nimport \"os\"\n\nfunc A() {\n\tos.Remove(\"x\")\n\tos.Remove(\"x\")\n}\n\nfunc Add(a, b int) int { return a + b }\n"
	h := lrepo(t, map[string]string{"go.mod": goMod, "internal/tally/tally.go": two, "internal/tally/tally_test.go": tallyTest,
		"lint.out": "internal/tally/tally.go:6:11: " + text + "\ninternal/tally/tally.go:7:11: " + text + "\n"})
	// The same lines, moved down by one, and an edit of both lines: the findings are old.
	write(t, h.Root, map[string]string{
		"internal/tally/tally.go": strings.Replace(strings.Replace(two, "import \"os\"\n", "import \"os\"\n\nvar _ = 1\n", 1), "\"x\"", "\"y\"", 2),
		"lint.out":                "internal/tally/tally.go:8:11: " + text + "\ninternal/tally/tally.go:9:11: " + text + "\n",
	})
	if got := after(t, h, "."); strings.Contains(got, "(errcheck)") {
		t.Errorf("the agent is told of old findings:\n%s", got)
	}
	// Two of them on lines that are the same as before, and one more.
	write(t, h.Root, map[string]string{
		"internal/tally/tally.go": strings.Replace(strings.Replace(two, "import \"os\"\n", "import \"os\"\n\nvar _ = 1\n", 1), "\"x\"", "\"y\"", 2) + "\nfunc B() {\n\tos.Remove(\"y\")\n}\n",
		"lint.out":                "internal/tally/tally.go:8:11: " + text + "\ninternal/tally/tally.go:9:11: " + text + "\ninternal/tally/tally.go:13:11: " + text + "\n",
	})
	if got := after(t, h, "."); !strings.Contains(got, "tally.go:13:11") {
		t.Errorf("the agent isn't told of the new finding:\n%s", got)
	}
}

// Case: a started hook with time left runs golangci-lint and the agent is told what it finds.
func TestGolangciLintStartedWithTimeLeft(t *testing.T) {
	h := lrepo(t, tally)
	h.Started = time.Now()
	write(t, h.Root, map[string]string{
		"internal/tally/tally.go": strings.Replace(tallyBase, "a + b", "b + a", 1),
		"lint.out":                "internal/tally/tally.go:4:9: something odd (testlint)\n",
	})
	if got := after(t, h, "."); !strings.Contains(got, "something odd (testlint)") {
		t.Errorf("the agent is told %q", got)
	}
}

// Case: a package that doesn't build doesn't hide the failing tests of the others.
func TestBrokenPackageDoesNotHideFailingTests(t *testing.T) {
	h := lrepo(t, map[string]string{
		"go.mod":                       goMod,
		"internal/tally/tally.go":      tallyBase,
		"internal/tally/tally_test.go": tallyTest,
		"internal/other/other.go":      "package other\n\nfunc F() int { return 1 }\n",
		"internal/other/other_test.go": "package other\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) {\n\tif F() != 1 {\n\t\tt.Error(\"no\")\n\t}\n}\n",
	})
	write(t, h.Root, map[string]string{
		"internal/other/other.go": "package other\n\nfunc F() int { return 2 }\n",
		"internal/tally/tally.go": tallyBase + "\nfunc Bad() int { return missing }\n",
	})
	got := after(t, h, ".")
	if !strings.Contains(got, "TestF") {
		t.Errorf("the failing test is hidden in %q", got)
	}
}

// Case: a module with one package, a command, gets no program written into it.
func TestTheBuildLeavesNoProgram(t *testing.T) {
	h := lrepo(t, map[string]string{"go.mod": goMod, "main.go": "package main\n\nfunc main() {}\n"})
	write(t, h.Root, map[string]string{"main.go": "package main\n\nfunc main() { println() }\n"})
	before, _ := os.ReadDir(h.Root)
	after(t, h, ".")
	if now, _ := os.ReadDir(h.Root); len(now) != len(before) {
		t.Errorf("the folder has %v after the tests, had %v", now, before)
	}
}

// Case: the agent emptied /tmp, and with it the files as it got them: the checks are left out, and the log says so.
func TestKeptFilesAreGone(t *testing.T) {
	h := lrepo(t, tally)
	for _, f := range []string{h.State + "-base", h.State} {
		if err := os.RemoveAll(f); err != nil {
			t.Fatal(err)
		}
	}
	write(t, h.Root, map[string]string{"internal/tally/tally.go": withSub})
	if got := after(t, h, "."); got != "" {
		t.Errorf("the agent is told:\n%s", got)
	}
	if !strings.Contains(last, "the checks of lines and linters are left out: the files as the agent got them are gone") {
		t.Errorf("the log has %q", last)
	}
}

// Case: a run that also measures lines gives the reviewers the same result as one that doesn't, also in a folder without tests.
func TestResultOfAMeasuredRun(t *testing.T) {
	h := lrepo(t, map[string]string{"go.mod": goMod, "internal/tally/tally.go": tallyBase, "internal/tally/tally_test.go": tallyTest,
		"build/go.mod": "module example.com/m/build\n\ngo 1.21\n", "build/job.go": "package build\n\nfunc Job() int {\n\treturn 1\n}\n"})
	write(t, h.Root, map[string]string{"build/job.go": "package build\n\nfunc Job() int {\n\treturn 2\n}\n"})
	after(t, h, ".", "build")
	measured := lastResult
	if err := os.Remove(filepath.Join(h.Root, "config", "golangci.yaml")); err != nil {
		t.Fatal(err)
	}
	after(t, h, ".", "build")
	if measured == "" || measured != lastResult || !strings.Contains(measured, testhook.NoTests) {
		t.Errorf("measured, the result is %q, else %q", measured, lastResult)
	}
}
