package untestedlines_test

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/untestedlines"
)

// root makes a temporary repository whose root is a Go module of the path example.com/m.
func root(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "go.mod", "module example.com/m\n\ngo 1.21\n")
	return dir
}

func write(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// newFile writes a file and gives the diff that adds it whole.
func newFile(t *testing.T, dir, rel, content string) string {
	t.Helper()
	write(t, dir, rel, content)
	lines := strings.Split(strings.TrimSuffix(content, "\n"), "\n")
	var b strings.Builder
	fmt.Fprintf(&b, "diff --git a/%s b/%s\nnew file mode 100644\nindex 0000000..1111111\n--- /dev/null\n+++ b/%s\n@@ -0,0 +1,%d @@\n", rel, rel, rel, len(lines))
	for _, l := range lines {
		b.WriteString("+" + l + "\n")
	}
	return b.String()
}

// addedLines gives the diff that adds the lines of a file that is already written, one hunk for each.
func addedLines(t *testing.T, dir, rel string, nums ...int) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	var b strings.Builder
	fmt.Fprintf(&b, "diff --git a/%s b/%s\nindex 1..2 100644\n--- a/%s\n+++ b/%s\n", rel, rel, rel, rel)
	for _, n := range nums {
		fmt.Fprintf(&b, "@@ -%d,0 +%d,1 @@\n+%s\n", n-1, n, lines[n-1])
	}
	return b.String()
}

// profile writes a profile with a block for each line: whole lines, run or not.
func profile(t *testing.T, dir, name, file string, ran, idle []int) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("mode: set\n")
	for _, n := range ran {
		fmt.Fprintf(&b, "example.com/m/%s:%d.1,%d.1 1 1\n", file, n, n+1)
	}
	for _, n := range idle {
		fmt.Fprintf(&b, "example.com/m/%s:%d.1,%d.1 1 0\n", file, n, n+1)
	}
	write(t, dir, name, b.String())
	return filepath.Join(dir, name)
}

func exec1(t *testing.T, dir, diff string, extra []string, profiles ...string) (int, string) {
	t.Helper()
	write(t, dir, "change.diff", diff)
	args := append([]string{"-root", dir, "-diff", filepath.Join(dir, "change.diff")}, extra...)
	var out bytes.Buffer
	code := untestedlines.Main(append(args, profiles...), &out)
	return code, out.String()
}

func lineOf(t *testing.T, src, needle string) int {
	t.Helper()
	for i, l := range strings.Split(src, "\n") {
		if strings.Contains(l, needle) {
			return i + 1
		}
	}
	t.Fatalf("no line with %q", needle)
	return 0
}

func all(from, to int) []int {
	var r []int
	for i := from; i <= to; i++ {
		r = append(r, i)
	}
	return r
}

const tallySrc = `package tally

import "fmt"

func Sum(a, b int, err error) (int, error) {
	x := a
	y := b
	if err != nil {
		return 0, fmt.Errorf("tally: %w", err)
	}
	return x + y, nil
}
`

// Scenario: A changed line without a test (spec untested-lines).
func TestChangedLineWithoutTest(t *testing.T) {
	dir := root(t)
	write(t, dir, "internal/tally/tally.go", tallySrc)
	ret := lineOf(t, tallySrc, "return 0")
	diff := addedLines(t, dir, "internal/tally/tally.go", 6, 7, 8, ret)
	p := profile(t, dir, "p.out", "internal/tally/tally.go", []int{5, 6, 7, 8}, []int{ret})
	code, out := exec1(t, dir, diff, nil, p)
	want := "internal/tally/tally.go:9: return 0, fmt.Errorf(\"tally: %w\", err)\n" +
		"1 changed line is run by no test. Write a test that runs it. Where none can, change the code so that the line goes. No line can be exempted.\n"
	if code != 1 || out != want {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: Tests run every changed line (spec untested-lines).
// Scenario: Nothing to put right (spec untested-lines).
func TestTestsRunEveryChangedLine(t *testing.T) {
	dir := root(t)
	diff := newFile(t, dir, "internal/tally/tally.go", tallySrc)
	p := profile(t, dir, "p.out", "internal/tally/tally.go", all(5, 11), nil)
	code, out := exec1(t, dir, diff, nil, p)
	// Lines with code: x, y, if, return, return = 5, plus nothing else.
	if code != 0 || out != "Tests run every changed line that counts: 5.\n" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: Old code without a test (spec untested-lines).
func TestOldCodeWithoutTest(t *testing.T) {
	dir := root(t)
	write(t, dir, "a.go", tallySrc)
	diff := addedLines(t, dir, "a.go", 6)
	p := profile(t, dir, "p.out", "a.go", []int{6}, []int{9})
	code, out := exec1(t, dir, diff, nil, p)
	if code != 0 || out != "Tests run every changed line that counts: 1.\n" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: Two profiles of one commit, also when one profile has the same block several times (spec untested-lines).
func TestTwoProfiles(t *testing.T) {
	dir := root(t)
	src := "package a\n\nfunc F() {\n\tg()\n\tg()\n\tg()\n\tg()\n}\n\nfunc g() {}\n"
	write(t, dir, "a.go", src)
	diff := addedLines(t, dir, "a.go", 4, 6, 7)
	p1 := profile(t, dir, "p1.out", "a.go", []int{4}, []int{6, 7})
	p2 := profile(t, dir, "p2.out", "a.go", []int{6}, []int{4, 7})
	// the same block again, not run, in the first profile
	f, _ := os.OpenFile(p1, os.O_APPEND|os.O_WRONLY, 0)
	fmt.Fprintln(f, "example.com/m/a.go:4.1,5.1 1 0")
	f.Close()
	code, out := exec1(t, dir, diff, nil, p1, p2)
	if code != 1 || !strings.HasPrefix(out, "a.go:7: g()\n1 changed line is run") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: Two pieces of code on one line (spec untested-lines).
func TestTwoPiecesOnOneLine(t *testing.T) {
	dir := root(t)
	src := "package a\n\nfunc F() (n int) {\n\tdefer func() { n++ }()\n\treturn 1\n}\n"
	write(t, dir, "a.go", src)
	diff := addedLines(t, dir, "a.go", 4)
	// the defer runs (4.2 to 4.17), n++ (4.18) doesn't
	write(t, dir, "p.out", "mode: set\nexample.com/m/a.go:3.20,4.17 1 1\nexample.com/m/a.go:4.17,4.22 1 0\n")
	code, out := exec1(t, dir, diff, nil, filepath.Join(dir, "p.out"))
	if code != 1 || !strings.HasPrefix(out, "a.go:4: defer func() { n++ }()\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: No Go code changed, also for a diff that is empty and for a Go file that is deleted (spec untested-lines).
func TestNoGoCodeChanged(t *testing.T) {
	dir := root(t)
	write(t, dir, "README.md", "hello\n")
	p := profile(t, dir, "p.out", "a.go", []int{1}, nil)
	readme := "diff --git a/README.md b/README.md\n--- a/README.md\n+++ b/README.md\n@@ -1 +1 @@\n-hi\n+hello\n"
	deleted := "diff --git a/old.go b/old.go\ndeleted file mode 100644\n--- a/old.go\n+++ /dev/null\n@@ -1,2 +0,0 @@\n-package old\n-func F() {}\n"
	for name, diff := range map[string]string{"readme": readme, "empty": "", "deleted": deleted} {
		code, out := exec1(t, dir, diff, nil, p)
		if code != 0 || out != "Tests run every changed line that counts: 0.\n" {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
}

// Case: the profile is one that go test wrote, and one package is tested only from another.
func TestProfileFromGoTest(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command")
	}
	dir := root(t)
	a := "package a\n\nfunc F(x int) int {\n\tif x > 0 {\n\t\treturn 1\n\t}\n\treturn 0\n}\n"
	b := "package b\n\nimport \"example.com/m/a\"\n\nfunc G() int { return a.F(1) }\n"
	bt := "package b\n\nimport \"testing\"\n\nfunc TestG(t *testing.T) {\n\tif G() != 1 {\n\t\tt.Fatal(1)\n\t}\n}\n"
	diff := newFile(t, dir, "a/a.go", a) + newFile(t, dir, "b/b.go", b)
	write(t, dir, "b/b_test.go", bt)
	cmd := exec.Command("go", "test", "-coverpkg=./...", "-coverprofile="+filepath.Join(dir, "cover.out"), "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off", "GOTOOLCHAIN=local")
	if o, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("go test does not run here: %v\n%s", err, o)
	}
	code, out := exec1(t, dir, diff, nil, filepath.Join(dir, "cover.out"))
	if code != 1 || !strings.HasPrefix(out, "a/a.go:7: return 0\n1 changed line") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Case: a file that is new, one that is renamed and changed, one whose path git writes in quotes, and one without a newline at its end.
func TestDiffForms(t *testing.T) {
	dir := root(t)
	src := "package a\n\nfunc F() {\n\tg()\n}\n\nfunc g() {}"
	write(t, dir, "new.go", src)
	write(t, dir, "ü.go", src)
	write(t, dir, "a b.go", src)
	diff := "diff --git a/old.go b/new.go\nsimilarity index 80%\nrename from old.go\nrename to new.go\nindex 1..2 100644\n--- a/old.go\n+++ b/new.go\n@@ -3,3 +3,3 @@ x\n func F() {\n-\th()\n+\tg()\n }\n" +
		"diff --git \"a/\\303\\274.go\" \"b/\\303\\274.go\"\nindex 1..2 100644\n--- \"a/\\303\\274.go\"\n+++ \"b/\\303\\274.go\"\n@@ -6,0 +7,1 @@\n+func g() {}\n\\ No newline at end of file\n" +
		"diff --git a/a b.go b/a b.go\nindex 1..2 100644\n--- a/a b.go\t\n+++ b/a b.go\t\n@@ -3,3 +3,3 @@\n func F() {\n-\th()\n+\tg()\n }\n"
	write(t, dir, "p.out", "mode: set\nexample.com/m/new.go:3.10,5.1 1 0\nexample.com/m/ü.go:3.10,5.1 1 1\nexample.com/m/a b.go:3.10,5.1 1 1\n")
	code, out := exec1(t, dir, diff, nil, filepath.Join(dir, "p.out"))
	if code != 1 || !strings.HasPrefix(out, "new.go:4: g()\n1 changed line is run") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

const multiSrc = `package a

import "errors"

type T struct{ A, B, C int }

func F(f func() int) T {
	if f() > 0 {
		return T{
			A: 1,
			B: 2,
			// a comment
			C: 3,
		}
	}
	_ = errors.New(
		"x")
	return T{}
}
`

// Scenario: A statement over several lines (spec untested-lines).
func TestStatementOverSeveralLines(t *testing.T) {
	dir := root(t)
	write(t, dir, "a.go", multiSrc)
	b := lineOf(t, multiSrc, "B: 2")
	c := lineOf(t, multiSrc, "// a comment")
	diff := addedLines(t, dir, "a.go", b, c)
	p := profile(t, dir, "p.out", "a.go", []int{8}, []int{9})
	code, out := exec1(t, dir, diff, nil, p)
	want := fmt.Sprintf("a.go:%d: B: 2,\n1 changed line", b)
	if code != 1 || !strings.HasPrefix(out, want) {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: A statement over several lines, also for the lines after a function that is written inside the statement (spec untested-lines).
func TestLinesAfterFunctionInStatement(t *testing.T) {
	dir := root(t)
	src := "package a\n\nfunc F() {\n\tg(func() {\n\t\th()\n\t}, 2)\n\th()\n}\n\nfunc g(f func(), n int) {}\nfunc h()                {}\n"
	write(t, dir, "a.go", src)
	diff := addedLines(t, dir, "a.go", 6)
	// The blocks end before the closure and begin after it: nothing covers line 6, and the call begins in the first.
	write(t, dir, "p.out", "mode: set\nexample.com/m/a.go:3.10,4.12 1 1\nexample.com/m/a.go:4.12,5.1 1 0\nexample.com/m/a.go:7.1,7.5 1 1\n")
	code, out := exec1(t, dir, diff, nil, filepath.Join(dir, "p.out"))
	if code != 0 || out != "Tests run every changed line that counts: 1.\n" {
		t.Fatalf("ran: code %d, output:\n%s", code, out)
	}
	write(t, dir, "q.out", "mode: set\nexample.com/m/a.go:3.10,4.12 1 0\n")
	code, out = exec1(t, dir, diff, nil, filepath.Join(dir, "q.out"))
	if code != 1 || !strings.HasPrefix(out, "a.go:6: }, 2)\n") {
		t.Fatalf("not run: code %d, output:\n%s", code, out)
	}
}

// Scenario: Lines without code (spec untested-lines).
func TestLinesWithoutCode(t *testing.T) {
	dir := root(t)
	src := "package a\n\nfunc F(x int) {\n\t// comment\n\n\tif x > 0 {\n\t\tx++\n\t} else {\n\t\tx--\n\t}\n}\n"
	write(t, dir, "a.go", src)
	diff := addedLines(t, dir, "a.go", 4, 5, 8, 10)
	p := profile(t, dir, "p.out", "a.go", nil, []int{6, 7, 9})
	code, out := exec1(t, dir, diff, nil, p)
	if code != 0 || out != "Tests run every changed line that counts: 0.\n" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: Lines that a profile doesn't measure (spec untested-lines).
func TestLinesNotMeasuredByProfile(t *testing.T) {
	dir := root(t)
	src := "package a\n\ntype T struct{ A int }\n\nconst C = 1\n\nfunc F(\n\ta int,\n\tb string,\n) {\n\tswitch b {\n\tcase \"a\", \"b\":\n\t\ta++\n\tdefault:\n\t}\n}\n"
	write(t, dir, "a.go", src)
	diff := addedLines(t, dir, "a.go", 3, 5, 8, 12, 14)
	p := profile(t, dir, "p.out", "a.go", nil, []int{11, 13})
	code, out := exec1(t, dir, diff, nil, p)
	if code != 0 || out != "Tests run every changed line that counts: 0.\n" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: A test file (spec untested-lines).
func TestTestFile(t *testing.T) {
	dir := root(t)
	diff := newFile(t, dir, "internal/tally/tally_test.go", "package tally\n\nfunc helper() {\n\tprintln(1)\n}\n")
	p := profile(t, dir, "p.out", "x.go", []int{1}, nil)
	code, out := exec1(t, dir, diff, nil, p)
	if code != 0 || out != "Tests run every changed line that counts: 0.\n" {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: A main that only calls Main, with os.Exit and without it (spec untested-lines).
func TestMainOnlyCallsMain(t *testing.T) {
	for name, body := range map[string]string{
		"exit":    "os.Exit(tally.Main(os.Args[1:], os.Getenv, os.Stderr))",
		"no exit": "tally.Main(os.Args[1:])",
	} {
		dir := root(t)
		src := "package main\n\nimport (\n\t\"os\"\n\n\t\"example.com/m/tally\"\n)\n\nfunc main() { " + body + " }\n"
		if name == "no exit" {
			src = strings.Replace(src, "main() { ", "main() {\n\t", 1)
		}
		diff := newFile(t, dir, "cmd/tally/main.go", src)
		p := profile(t, dir, "p.out", "x.go", []int{1}, nil)
		code, out := exec1(t, dir, diff, nil, p)
		if code != 0 || out != "Tests run every changed line that counts: 0.\n" {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
}

// Scenario: A main that does more (spec untested-lines).
func TestMainDoesMore(t *testing.T) {
	bodies := map[string]string{
		"chooses":  "if len(os.Args) > 1 {\n\t\tos.Exit(tally.Main(nil))\n\t}\n\tos.Exit(tally.Check(nil))",
		"report":   "tally.Report()",
		"own Main": "Main()",
		"function": "os.Exit(tally.Main(func() {}))",
	}
	for name, body := range bodies {
		dir := root(t)
		src := "package main\n\nimport (\n\t\"os\"\n\n\t\"example.com/m/tally\"\n)\n\nfunc main() {\n\t" + body + "\n}\n"
		diff := newFile(t, dir, "cmd/tally/main.go", src)
		p := profile(t, dir, "p.out", "x.go", []int{1}, nil)
		code, out := exec1(t, dir, diff, nil, p)
		if code != 1 || !strings.Contains(out, "cmd/tally/main.go:10") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
}

// Scenario: A package that no profile has (spec untested-lines).
func TestPackageNoProfileHas(t *testing.T) {
	dir := root(t)
	diff := newFile(t, dir, "internal/new/new.go", "package new\n\nfunc F() {\n\tprintln(1)\n}\n")
	p := profile(t, dir, "p.out", "x.go", []int{1}, nil)
	code, out := exec1(t, dir, diff, nil, p)
	if code != 1 || !strings.HasPrefix(out, "internal/new/new.go:4 (not measured): println(1)\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: A file that the tests' build leaves out (spec untested-lines).
func TestFileLeftOutByBuild(t *testing.T) {
	dir := root(t)
	src := "//go:build windows\n\npackage tally\n\nfunc Now() int {\n\treturn now()\n}\n"
	diff := newFile(t, dir, "internal/tally/clock_windows.go", src)
	p := profile(t, dir, "p.out", "internal/tally/tally.go", []int{3}, nil)
	code, out := exec1(t, dir, diff, nil, p)
	if code != 1 || !strings.HasPrefix(out, "internal/tally/clock_windows.go:6 (not measured): return now()\n1 changed line") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: A line comment that names another file (spec untested-lines).
func TestLineComment(t *testing.T) {
	dir := root(t)
	src := "package tally\n\nfunc A() {\n\tprintln(1)\n}\n\n//line other.go:100\nfunc B() {\n\tprintln(2)\n}\n"
	write(t, dir, "internal/tally/tally.go", src)
	diff := addedLines(t, dir, "internal/tally/tally.go", 7, 8, 9, 10)
	write(t, dir, "p.out", "mode: set\nexample.com/m/internal/tally/tally.go:3.10,5.1 1 1\nexample.com/m/other.go:100.10,101.1 1 1\n")
	code, out := exec1(t, dir, diff, nil, filepath.Join(dir, "p.out"))
	if code != 1 || !strings.HasPrefix(out, "internal/tally/tally.go:9 (not measured): println(2)\n1 changed line") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: A comment that asks to be left out, each case (spec untested-lines).
func TestCommentAsksToBeLeftOut(t *testing.T) {
	for name, src := range map[string]string{
		"nolint":    "package a\n\nfunc F() {\n\tprintln(1) //nolint // can't be tested\n}\n",
		"generated": "// Code generated by hand. DO NOT EDIT.\n\npackage a\n\nfunc F() {\n\tprintln(1)\n}\n",
	} {
		dir := root(t)
		diff := newFile(t, dir, "a.go", src)
		p := profile(t, dir, "p.out", "a.go", nil, []int{1})
		code, out := exec1(t, dir, diff, nil, p)
		if code != 1 || !strings.Contains(out, "println(1)") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
}

// Scenario: A module that is measured by itself, from the root and from the inner module (spec untested-lines).
func TestModuleMeasuredByItself(t *testing.T) {
	dir := root(t)
	write(t, dir, "build/go.mod", "module example.com/m/build\n\ngo 1.21\n")
	src := "package x\n\nfunc F() {\n\tprintln(1)\n}\n"
	diff := newFile(t, dir, "build/job.go", src) + newFile(t, dir, "internal/tally/tally.go", src)
	p := profile(t, dir, "p.out", "x.go", []int{1}, nil)
	code, out := exec1(t, dir, diff, []string{"-measured-by-itself", "build"}, p)
	if code != 1 || !strings.HasPrefix(out, "internal/tally/tally.go:4 (not measured): println(1)\n1 changed line") {
		t.Fatalf("root: code %d, output:\n%s", code, out)
	}
	write(t, dir, "q.out", "mode: set\nexample.com/m/build/job.go:3.10,5.1 1 0\n")
	code, out = exec1(t, dir, diff, []string{"-module", "build", "-measured-by-itself", "."}, filepath.Join(dir, "q.out"))
	if code != 1 || !strings.HasPrefix(out, "build/job.go:4: println(1)\n1 changed line") {
		t.Fatalf("build: code %d, output:\n%s", code, out)
	}
}

// Scenario: A module that nobody measures (spec untested-lines).
func TestModuleNobodyMeasures(t *testing.T) {
	dir := root(t)
	diff := newFile(t, dir, "internal/tally/go.mod", "module example.com/tally\n") +
		newFile(t, dir, "internal/tally/tally.go", "package tally\n\nfunc F() {\n\tprintln(1)\n}\n")
	p := profile(t, dir, "p.out", "x.go", []int{1}, nil)
	code, out := exec1(t, dir, diff, nil, p)
	if code != 1 || !strings.HasPrefix(out, "internal/tally/tally.go:4 (not measured): println(1)\n") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: Lines to put right, with the words of the proposal, also for a single line (spec untested-lines).
func TestLinesToPutRight(t *testing.T) {
	dir := root(t)
	diff := newFile(t, dir, "internal/tally/clock_windows.go", "//go:build windows\n\npackage tally\n\nfunc F() int {\n\treturn now()\n}\n") +
		newFile(t, dir, "internal/tally/tally.go", "package tally\n\nimport \"fmt\"\n\nfunc G(err error) (int, error) {\n\tif err != nil {\n\t\treturn 0, fmt.Errorf(\"tally: %w\", err)\n\t}\n\treturn 1, nil\n}\n")
	p := profile(t, dir, "p.out", "internal/tally/tally.go", []int{6, 9}, []int{7})
	code, out := exec1(t, dir, diff, nil, p)
	want := `internal/tally/clock_windows.go:6 (not measured): return now()
internal/tally/tally.go:7: return 0, fmt.Errorf("tally: %w", err)
2 changed lines are run by no test. Write a test that runs each of them. Where none can, change the code so that the line goes. No line can be exempted.
"Not measured" means that no profile has the line. Look for what keeps it out of the tests' build: a build tag, the folder's name, a go.mod of its own or a //line comment.
`
	if code != 1 || out != want {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: A profile that can't be read, each case (spec untested-lines).
func TestProfileCannotBeRead(t *testing.T) {
	dir := root(t)
	write(t, dir, "a.go", "package a\n")
	good := profile(t, dir, "good.out", "a.go", []int{1}, nil)
	write(t, dir, "empty.out", "")
	write(t, dir, "nomode.out", "example.com/m/a.go:1.1,2.1 1 1\n")
	write(t, dir, "badline.out", "mode: set\nnot a block\n")
	cases := map[string][]string{
		"none":    nil,
		"missing": {good, filepath.Join(dir, "missing.out")},
		"empty":   {good, filepath.Join(dir, "empty.out")},
		"no mode": {good, filepath.Join(dir, "nomode.out")},
		"bad":     {good, filepath.Join(dir, "badline.out")},
	}
	for name, ps := range cases {
		code, out := exec1(t, dir, "", nil, ps...)
		if code != 2 || strings.Contains(out, "Tests run every") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
		if len(ps) > 1 && !strings.Contains(out, ps[1]) {
			t.Errorf("%s: output does not name the profile:\n%s", name, out)
		}
	}
}

// Scenario: A diff that can't be read, each case (spec untested-lines).
func TestDiffCannotBeRead(t *testing.T) {
	dir := root(t)
	p := profile(t, dir, "p.out", "a.go", []int{1}, nil)
	hunk := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n"
	cases := map[string]string{
		"text":     "this is not a diff\n",
		"cut":      hunk + "@@ -1,0 +1,3 @@\n+a\n+b\n",
		"merge":    "diff --cc a.go\nindex 1,2..3\n--- a/a.go\n+++ b/a.go\n@@@ -1,1 -1,1 +1,2 @@@\n  a\n++b\n",
		"header":   hunk + "@@ nonsense\n",
		"too many": hunk + "@@ -1,0 +1,1 @@\n+a\n+b\n",
	}
	for name, diff := range cases {
		code, out := exec1(t, dir, diff, nil, p)
		if code != 2 || !strings.Contains(out, "cannot read the diff") || strings.Contains(out, "Tests run every") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
	var out bytes.Buffer
	code := untestedlines.Main([]string{"-root", dir, "-diff", filepath.Join(dir, "missing.diff"), p}, &out)
	if code != 2 || !strings.Contains(out.String(), "cannot read the diff") {
		t.Errorf("missing: code %d, output:\n%s", code, out.String())
	}
}

// Scenario: A diff of another commit (spec untested-lines).
func TestDiffOfAnotherCommit(t *testing.T) {
	dir := root(t)
	write(t, dir, "a.go", "package a\n\nfunc F() {\n\tprintln(2)\n}\n")
	p := profile(t, dir, "p.out", "a.go", []int{4}, nil)
	other := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -3,0 +4,1 @@\n+\tprintln(1)\n"
	gone := "diff --git a/b.go b/b.go\n--- a/b.go\n+++ b/b.go\n@@ -3,0 +4,1 @@\n+\tprintln(1)\n"
	for name, diff := range map[string]string{"other text": other, "no file": gone} {
		code, out := exec1(t, dir, diff, nil, p)
		if code != 2 || !strings.Contains(out, "the diff does not fit") || strings.Contains(out, "Tests run every") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
}

// Case: a folder without a go.mod, a Go file that can't be parsed, and arguments that are missing or unknown fail the command.
func TestBadArguments(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "p.out", "mode: set\n")
	write(t, dir, "d.diff", "")
	p, d := filepath.Join(dir, "p.out"), filepath.Join(dir, "d.diff")
	cases := map[string]struct {
		args []string
		want string
	}{
		"no go.mod":   {[]string{"-root", dir, "-diff", d, p}, "has no go.mod"},
		"no diff":     {[]string{"-root", dir, p}, "no diff is given"},
		"unknown":     {[]string{"-nope", "-diff", d, p}, "nope"},
		"no profiles": {[]string{"-root", dir, "-diff", d}, "no profile is given"},
	}
	for name, c := range cases {
		var out bytes.Buffer
		if code := untestedlines.Main(c.args, &out); code != 2 || !strings.Contains(out.String(), c.want) {
			t.Errorf("%s: code %d, output:\n%s", name, code, out.String())
		}
	}
	dir = root(t)
	diff := newFile(t, dir, "a.go", "package a\n\nfunc F( {\n")
	p = profile(t, dir, "p.out", "a.go", []int{1}, nil)
	code, out := exec1(t, dir, diff, nil, p)
	if code != 2 || !strings.Contains(out, "cannot read the Go file a.go") {
		t.Errorf("parse: code %d, output:\n%s", code, out)
	}
}

// Scenario: A diff that can't be read, for a Go file that git writes as binary (spec untested-lines).
func TestBinaryGoFile(t *testing.T) {
	dir := root(t)
	p := profile(t, dir, "p.out", "a.go", []int{1}, nil)
	bin := func(l string) string { return "diff --git a/x.go b/x.go\nindex 1..2 100644\n" + l + "\n" }
	for name, l := range map[string]string{
		"go":     "Binary files a/x.go and b/x.go differ",
		"quoted": `Binary files "a/x.go" and "b/x.go" differ`,
	} {
		code, out := exec1(t, dir, bin(l), nil, p)
		if code != 2 || !strings.Contains(out, "x.go") || !strings.Contains(out, "git diff --text") || strings.Contains(out, "Tests run every") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
	for name, l := range map[string]string{
		"not a binary line": "Binary files nonsense",
		"bad quote":         `Binary files "a/x.go and "b/x\q.go" differ`,
		"no b/":             "Binary files a/x.go and c/x.go differ",
	} {
		code, out := exec1(t, dir, bin(l), nil, p)
		if code != 2 || !strings.Contains(out, "cannot read the diff") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
	for name, l := range map[string]string{
		"image":   "Binary files a/x.png and b/x.png differ",
		"test":    "Binary files a/x_test.go and b/x_test.go differ",
		"deleted": "Binary files a/x.go and /dev/null differ",
	} {
		code, out := exec1(t, dir, bin(l), nil, p)
		if code != 0 || out != "Tests run every changed line that counts: 0.\n" {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
}

// Scenario: A diff that can't be read, for a header that is wrong or cut off (spec untested-lines).
func TestDiffHeader(t *testing.T) {
	dir := root(t)
	p := profile(t, dir, "p.out", "a.go", []int{1}, nil)
	head := "diff --git a/a.go b/a.go\n"
	bad := map[string]string{
		"cut after +++":      head + "--- a/a.go\n+++ b/a.go\n",
		"cut after ---":      head + "--- a/a.go\n",
		"+++ then next file": head + "--- a/a.go\n+++ b/a.go\n" + head + "new mode 100755\n",
		"arbitrary text":     head + "this is not a header\n",
		"bad +++ path":       head + "--- a/a.go\n+++ \"b/\\q\"\n@@ -0,0 +1,0 @@\n",
		"no b/":              head + "--- a/a.go\n+++ c/a.go\n@@ -0,0 +1,0 @@\n",
	}
	for name, diff := range bad {
		code, out := exec1(t, dir, diff, nil, p)
		if code != 2 || !strings.Contains(out, "cannot read the diff") || strings.Contains(out, "Tests run every") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
	good := map[string]string{
		"mode":      head + "old mode 100644\nnew mode 100755\n",
		"rename":    head + "similarity index 100%\nrename from a.go\nrename to b.go\n",
		"copy":      head + "dissimilarity index 10%\ncopy from a.go\ncopy to b.go\n",
		"empty new": head + "new file mode 100644\nindex 0000000..e69de29\n",
		"deleted":   head + "deleted file mode 100644\nindex e69de29..0000000\n",
		"two":       head + "new mode 100755\n" + "diff --git a/b.go b/b.go\nold mode 100644\n",
	}
	for name, diff := range good {
		code, out := exec1(t, dir, diff, nil, p)
		if code != 0 || out != "Tests run every changed line that counts: 0.\n" {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
}

// Scenario: A diff that can't be read, for a hunk that doesn't fit its header (spec untested-lines).
func TestDiffHunkCounts(t *testing.T) {
	dir := root(t)
	p := profile(t, dir, "p.out", "a.go", []int{1}, nil)
	head := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n"
	for name, hunk := range map[string]string{
		"adds too many":    "@@ -1,1 +1,0 @@\n+a\n",
		"removes too many": "@@ -1,0 +1,1 @@\n-a\n",
		"context too many": "@@ -1,0 +1,1 @@\n a\n",
		"foreign line":     "@@ -1,1 +1,1 @@\n?a\n",
		"line after":       "@@ -1,0 +1,1 @@\n+a\nstray\n",
	} {
		code, out := exec1(t, dir, head+hunk, nil, p)
		if code != 2 || !strings.Contains(out, "cannot read the diff") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
}

const labelSrc = `package a

func F(n int) int {
	i := 0
retry:
	i++
	if i < n {
		goto retry
	}
	return i
}
`

// Scenario: Lines that a profile doesn't measure, for a label (spec untested-lines).
func TestLabelIsNoCode(t *testing.T) {
	dir := root(t)
	diff := newFile(t, dir, "a.go", labelSrc)
	// A profile has no block over a label.
	p := profile(t, dir, "p.out", "a.go", []int{4, 6, 7, 8, 10}, nil)
	code, out := exec1(t, dir, diff, nil, p)
	if code != 0 || out != "Tests run every changed line that counts: 5.\n" {
		t.Errorf("code %d, output:\n%s", code, out)
	}
	// A label in the body of a statement is not the statement's own code either.
	src := "package a\n\nfunc F(n int) {\n\tif n > 0 {\n\tL:\n\t\tfor {\n\t\t\tbreak L\n\t\t}\n\t}\n}\n"
	diff = newFile(t, dir, "b.go", src)
	p = profile(t, dir, "q.out", "b.go", []int{6, 7}, []int{4})
	code, out = exec1(t, dir, diff, nil, p)
	if code != 1 || !strings.Contains(out, "b.go:4: if n > 0 {") || strings.Contains(out, "b.go:5") {
		t.Errorf("code %d, output:\n%s", code, out)
	}
}

// Scenario: Nothing in the repository leaves code out, for -measured-by-itself (spec untested-lines).
func TestMeasuredByItselfNeedsGoMod(t *testing.T) {
	dir := root(t)
	src := "package tally\n\nfunc F() {\n\tprintln(1)\n}\n"
	diff := newFile(t, dir, "internal/tally/tally.go", src)
	p := profile(t, dir, "p.out", "x.go", []int{1}, nil)
	for name, folder := range map[string]string{"package folder": "internal/tally", "missing": "nowhere", "own folder": "."} {
		code, out := exec1(t, dir, diff, []string{"-measured-by-itself", folder}, p)
		if code != 2 || !strings.Contains(out, "-measured-by-itself") || strings.Contains(out, "Tests run every") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
	// A folder of the measured module's own, named from the inner module's run, fails too.
	write(t, dir, "build/go.mod", "module example.com/m/build\n")
	code, out := exec1(t, dir, diff, []string{"-module", "build", "-measured-by-itself", "build"}, p)
	if code != 2 || !strings.Contains(out, "the folder of the measured module") {
		t.Errorf("same: code %d, output:\n%s", code, out)
	}
}

// Scenario: A line comment that puts other code in a changed file's place, in a file next to it (spec untested-lines).
func TestLineCommentOfASibling(t *testing.T) {
	for name, comment := range map[string]string{
		"line":   "//line a.go:1\n",
		"column": "//line a.go:1:5\n",
		"path":   "//line internal/tally/a.go:1\n",
		"block":  "/*line a.go:1*/\n",
	} {
		dir := root(t)
		diff := newFile(t, dir, "internal/tally/a.go", "package tally\n\nfunc A() {\n\tprintln(1)\n}\n")
		write(t, dir, "internal/tally/b.go", "package tally\n\n"+comment+"func B() {\n\tprintln(2)\n}\n")
		p := profile(t, dir, "p.out", "internal/tally/a.go", []int{4}, nil)
		code, out := exec1(t, dir, diff, nil, p)
		if code != 2 || !strings.Contains(out, "internal/tally/b.go has a //line comment that names it") || strings.Contains(out, "Tests run every") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
	dir := root(t)
	diff := newFile(t, dir, "internal/tally/a.go", "package tally\n\nfunc A() {\n\tprintln(1)\n}\n")
	p := profile(t, dir, "p.out", "internal/tally/a.go", []int{4}, nil)
	// Other names, a test file and a note that is no comment are no fault.
	write(t, dir, "internal/tally/b.go", "package tally\n\n//line c.go:1\n//line\nfunc B() {\n\tprintln(\"//line a.go:1\")\n}\n")
	write(t, dir, "internal/tally/c_test.go", "package tally\n\n//line a.go:1\n")
	write(t, dir, "internal/tally/d.go", "package tally\n\n//line sub/a.go:1:x\n")
	if code, out := exec1(t, dir, diff, nil, p); code != 0 {
		t.Errorf("fine: code %d, output:\n%s", code, out)
	}
	// A file that can't be read can't be told.
	if err := os.Symlink(filepath.Join(dir, "missing.go"), filepath.Join(dir, "internal/tally/e.go")); err != nil {
		t.Skip("no symlinks")
	}
	code, out := exec1(t, dir, diff, nil, p)
	if code != 2 || !strings.Contains(out, "cannot read the Go file internal/tally/e.go") {
		t.Errorf("unreadable: code %d, output:\n%s", code, out)
	}
}

// Scenario: A main that does more (spec untested-lines).
func TestMainNotOfAnImportedPackage(t *testing.T) {
	const imp = "package main\n\nimport (\n\t\"os\"\n\n\ttally \"example.com/m/tally\"\n)\n\n"
	cases := map[string]struct {
		src  string
		line int // the line that counts, or 0 when none does
	}{
		"not imported":     {"package main\n\nfunc main() {\n\ttally.Main()\n}\n", 4},
		"a variable":       {"package main\n\nfunc main() {\n\ttally := T{}\n\ttally.Main()\n}\n", 4},
		"os not imported":  {"package main\n\nimport \"example.com/m/tally\"\n\nfunc main() {\n\tos.Exit(tally.Main())\n}\n", 6},
		"exit two args":    {imp + "func main() {\n\tos.Exit(tally.Main(), 1)\n}\n", 10},
		"exit no call":     {imp + "func main() {\n\tos.Exit(1)\n}\n", 10},
		"not a call":       {imp + "func main() {\n\t<-tally.C\n}\n", 10},
		"not a statement":  {imp + "func main() {\n\tx := 1\n}\n", 10},
		"not a selector":   {imp + "func main() {\n\tx[0]()\n}\n", 10},
		"deep selector":    {imp + "func main() {\n\ttally.A.Main()\n}\n", 10},
		"other name":       {imp + "func main() {\n\ttally.Check()\n}\n", 10},
		"a method":         {"package main\n\nfunc (T) main() {\n\ttally.Main()\n}\n", 4},
		"named import":     {imp + "func main() {\n\tos.Exit(tally.Main(os.Args))\n}\n", 0},
		"versioned import": {"package main\n\nimport \"example.com/m/tally/v2\"\n\nfunc main() {\n\ttally.Main()\n}\n", 0},
	}
	for name, c := range cases {
		dir := root(t)
		diff := newFile(t, dir, "cmd/tally/main.go", c.src)
		p := profile(t, dir, "p.out", "x.go", []int{1}, nil)
		code, out := exec1(t, dir, diff, nil, p)
		if c.line == 0 && (code != 0 || out != "Tests run every changed line that counts: 0.\n") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
		if c.line != 0 && (code != 1 || !strings.Contains(out, fmt.Sprintf("cmd/tally/main.go:%d", c.line))) {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
}

// Scenario: Only the code of a function counts, for a select and a raw string (spec untested-lines).
func TestSelectAndRawString(t *testing.T) {
	dir := root(t)
	src := "package a\n\nfunc F(c chan int) string {\n\tselect {\n\tcase <-c:\n\t\tprintln(1)\n\tcase c <- 1:\n\t}\n\treturn `a\nb\nc`\n}\n"
	diff := newFile(t, dir, "a.go", src)
	p := profile(t, dir, "p.out", "a.go", []int{4, 6, 9}, nil)
	code, out := exec1(t, dir, diff, nil, p)
	if code != 0 || out != "Tests run every changed line that counts: 5.\n" {
		t.Errorf("code %d, output:\n%s", code, out)
	}
	p = profile(t, dir, "q.out", "a.go", []int{4, 6}, []int{9})
	code, out = exec1(t, dir, diff, nil, p)
	if code != 1 || !strings.Contains(out, "a.go:10: b") || !strings.Contains(out, "a.go:11: c`") {
		t.Errorf("code %d, output:\n%s", code, out)
	}
}

// Case: a go.mod that names the module in quotes, or not at all (spec untested-lines).
func TestGoModForms(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "go.mod", "// c\nmodule \"example.com/m\" // here\n")
	write(t, dir, "d.diff", "")
	write(t, dir, "p.out", "mode: set\n")
	var out bytes.Buffer
	args := []string{"-root", dir, "-diff", filepath.Join(dir, "d.diff"), filepath.Join(dir, "p.out")}
	if code := untestedlines.Main(args, &out); code != 0 {
		t.Errorf("quoted: code %d, output:\n%s", code, out.String())
	}
	write(t, dir, "go.mod", "go 1.21\n")
	out.Reset()
	if code := untestedlines.Main(args, &out); code != 2 || !strings.Contains(out.String(), "has no module line") {
		t.Errorf("none: code %d, output:\n%s", code, out.String())
	}
}

// Scenario: A line comment that puts other code in a changed file's place, in the forms that Go takes (spec untested-lines).
func TestLineCommentOfASiblingInOtherForms(t *testing.T) {
	for name, b := range map[string]string{
		"folder":  "package tally\n\n//line sub/a.go:1\nfunc B() {\n\tprintln(2)\n}\n",
		"midline": "package tally\n\nfunc B() {\n\tprintln(2)\n}\n\nvar _ = 1 /*line a.go:1:1*/ + 1\n",
		"before":  "package tally\n\n/*line a.go:1*/ func B() {\n\tprintln(2)\n}\n",
	} {
		dir := root(t)
		diff := newFile(t, dir, "internal/tally/a.go", "package tally\n\nfunc A() {\n\tprintln(1)\n}\n")
		write(t, dir, "internal/tally/b.go", b)
		p := profile(t, dir, "p.out", "internal/tally/a.go", []int{4}, nil)
		code, out := exec1(t, dir, diff, nil, p)
		if code != 2 || !strings.Contains(out, "internal/tally/b.go has a //line comment that names it") {
			t.Errorf("%s: code %d, output:\n%s", name, code, out)
		}
	}
}

// Scenario: A line comment that puts other code in a changed file's place, in the file itself (spec untested-lines).
func TestLineCommentNamingItself(t *testing.T) {
	dir := root(t)
	src := "package tally\n\nfunc A() {\n\tprintln(1)\n}\n\n//line a.go:1\nfunc B() {\n\tprintln(2)\n}\n"
	diff := newFile(t, dir, "internal/tally/a.go", src)
	p := profile(t, dir, "p.out", "internal/tally/a.go", []int{1, 2, 3, 4}, nil)
	code, out := exec1(t, dir, diff, nil, p)
	if code != 2 || !strings.Contains(out, "internal/tally/a.go: a //line comment in it puts its code on other lines") || strings.Contains(out, "Tests run every") {
		t.Errorf("code %d, output:\n%s", code, out)
	}
}

// Scenario: Tests run every changed line (spec untested-lines).
// Case: a loop whose header holds a function literal, with a profile that go test wrote: Go has no block for
// the post statement, and the line is run when the loop's body is.
func TestPostStatementAfterFunctionLiteral(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command")
	}
	dir := root(t)
	a := "package a\n\nfunc f(xs []int, g func(int) bool) bool { return g(len(xs)) }\n\nfunc Loop(xs []int) int {\n\tn := 0\n" +
		"\tfor i := 0; f(xs, func(x int) bool { return x > i }); i++ {\n\t\tn++\n\t\tbreak\n\t}\n\treturn n\n}\n\n" +
		"func Idle(xs []int) int {\n\tn := 0\n\tfor i := 0; f(xs, func(x int) bool { return x > i }); i++ {\n\t}\n\treturn n\n}\n"
	diff := newFile(t, dir, "a.go", a)
	write(t, dir, "a_test.go", "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n\tif Loop([]int{1, 2}) != 1 {\n\t\tt.Fatal(1)\n\t}\n}\n")
	cmd := exec.Command("go", "test", "-coverprofile="+filepath.Join(dir, "cover.out"), ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off", "GOTOOLCHAIN=local")
	if o, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("go test does not run here: %v\n%s", err, o)
	}
	code, out := exec1(t, dir, diff, nil, filepath.Join(dir, "cover.out"))
	// Line 7 is run. Line 16 is the loop of Idle, which no test runs: its post statement has no body to go by.
	if code != 1 || strings.Contains(out, "a.go:7") || !strings.Contains(out, "a.go:16 (not measured)") && !strings.Contains(out, "a.go:16:") {
		t.Fatalf("code %d, output:\n%s", code, out)
	}
}

// Scenario: Tests run every changed line (spec untested-lines): the
// post statement of a loop is looked up at its own place first, with a profile that go test wrote.
// Case: a loop that ran over nothing, a body that begins with a block or a label, each with and without a
// function literal in the header, and a loop with a literal that no test runs.
func TestPostStatementPlace(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("no go command")
	}
	dir := root(t)
	a := `package a

func f(xs []int, g func(int) bool) bool { return g(len(xs)) }

func Plain(xs []int) int {
	n := 0
	for i := 0; i < len(xs); i++ { // plain
		n++
	}
	return n
}

func BlockBody(xs []int) int {
	n := 0
	for i := 0; i < len(xs); i++ { // blockbody
		{
			n++
		}
	}
	return n
}

func LabelBody(xs []int) int {
	n := 0
	for i := 0; i < len(xs); i++ { // labelbody
	L:
		n++
		if n < 0 {
			goto L
		}
	}
	return n
}

func LitBlock(xs []int) int {
	n := 0
	for i := 0; f(xs, func(x int) bool { return x > i }); i++ { // litblock
		{
			n++
			break
		}
	}
	return n
}

func LitLabel(xs []int) int {
	n := 0
	for i := 0; f(xs, func(x int) bool { return x > i }); i++ { // litlabel
	L:
		n++
		if n < 0 {
			goto L
		}
		break
	}
	return n
}

func LitEmpty(xs []int) int {
	n := 0
	for i := 0; f(xs, func(x int) bool { return x > i }); i++ { // litempty
		{
		}
	}
	return n
}

func LitIdle(xs []int) int {
	n := 0
	for i := 0; f(xs, func(x int) bool { return x > i }); i++ { // litidle
		n++
	}
	return n
}
`
	diff := newFile(t, dir, "a.go", a)
	write(t, dir, "a_test.go", `package a

import "testing"

func TestA(t *testing.T) {
	Plain(nil)
	BlockBody([]int{1})
	LabelBody([]int{1})
	LitBlock([]int{1, 2})
	LitLabel([]int{1, 2})
	LitEmpty(nil)
}
`)
	cmd := exec.Command("go", "test", "-coverprofile="+filepath.Join(dir, "cover.out"), ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=", "GOWORK=off", "GOTOOLCHAIN=local")
	if o, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("go test does not run here: %v\n%s", err, o)
	}
	code, out := exec1(t, dir, diff, nil, filepath.Join(dir, "cover.out"))
	for _, name := range []string{"plain", "blockbody", "labelbody", "litblock", "litlabel", "litempty"} {
		if strings.Contains(out, "// "+name) {
			t.Errorf("the header of %s is named:\n%s", name, out)
		}
	}
	// Only the header of LitIdle, which no test runs, and its body.
	if code != 1 || !strings.Contains(out, "a.go:"+strconv.Itoa(lineOf(t, a, "// litidle"))+":") {
		t.Errorf("code %d, output:\n%s", code, out)
	}
}

// Scenario: A changed line without a test (spec untested-lines).
// Case: git ends the path with a tab when it holds a space, also after a quoted path.
func TestPathWithSpaceAndQuotes(t *testing.T) {
	dir := root(t)
	write(t, dir, "docs/\u00dcberblick neu.go", "package docs\n\nfunc F() {\n\tprintln(1)\n}\n")
	readme := "diff --git \"a/docs/\\303\\234berblick neu.md\" \"b/docs/\\303\\234berblick neu.md\"\nnew file mode 100644\n--- /dev/null\n+++ \"b/docs/\\303\\234berblick neu.md\"\t\n@@ -0,0 +1 @@\n+hi\n"
	if code, out := exec1(t, dir, readme, nil, profile(t, dir, "p.out", "x.go", []int{1}, nil)); code != 0 {
		t.Fatalf("md: code %d, output:\n%s", code, out)
	}
	goDiff := "diff --git \"a/docs/\\303\\234berblick neu.go\" \"b/docs/\\303\\234berblick neu.go\"\nnew file mode 100644\n--- /dev/null\n+++ \"b/docs/\\303\\234berblick neu.go\"\t\n@@ -0,0 +1,5 @@\n+package docs\n+\n+func F() {\n+\tprintln(1)\n+}\n"
	code, out := exec1(t, dir, goDiff, nil, profile(t, dir, "p.out", "x.go", []int{1}, nil))
	if code != 1 || !strings.Contains(out, "docs/\u00dcberblick neu.go:4 (not measured)") {
		t.Fatalf("go: code %d, output:\n%s", code, out)
	}
}
