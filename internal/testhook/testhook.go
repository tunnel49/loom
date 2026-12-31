// Package testhook is the hook of Claude Code that runs a step's Go tests by themselves (spec agent-sandbox, "The Go tests
// run when the agent says that it is done"). It uses the standard library only: the act job builds it on its own.
//
// It is called as `testhook session-start` before the agent's first turn, which notes what the files are like, and as
// `testhook stop <folder>...` when the agent says that it is done: if the files differ from the last note, it runs the
// tests in the folders. When some fail, it has the agent go on, with the result. Each run is a line on standard error,
// which the job's log has and the agent doesn't, and is followed by a line with the result that finalize and prepare read (result.go).
// Its exit code is always 0.
//
// In a repository with a config/golangci.yaml it also keeps the files as the agent got them, outside the repository, runs the
// tests with the coverage of all packages, and tells the agent of the changed lines that no test runs (the code of
// cmd/untested-lines) and of what golangci-lint finds that wasn't there at the start (spec agent-sandbox).
package testhook

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// Limit is the most characters of the result that the agent gets; Claude Code shows it a preview of more than 10,000.
const Limit = 8000

// Timeout is how long a test may run before Go stops it and names it.
const Timeout = "5m"

// Hook is a call of the hook.
type Hook struct {
	// Root is the folder of the repository, the agent's workspace.
	Root string
	// State is the file where the last note of the files is kept.
	State string
	// Timeout is the time limit given to go test.
	Timeout string
	// LintTimeout is the time limit of each run of golangci-lint; LintLimit when it is zero.
	LintTimeout time.Duration
	// Started is when the hook began its work; no run of golangci-lint starts HookBudget after it, and none runs past it.
	// Zero means no such limit.
	Started time.Time
}

// Main runs the hook for args and gives its exit code. Standard input, which Claude Code fills, is not needed.
// It tests the repository in Workspace, wherever the agent's `cd` has taken the session: Claude Code runs a hook in the
// session's current folder.
func Main(args []string, in io.Reader, out io.Writer) int {
	return MainIn(Workspace, args, in, out)
}

// Workspace is the repository's folder in the agent's container.
const Workspace = "/workspace"

// MainIn is Main for a repository in root.
func MainIn(root string, args []string, _ io.Reader, out io.Writer) int {
	h := Hook{Root: root, State: filepath.Join(os.TempDir(), "loom-testhook-state"), Timeout: Timeout, Started: time.Now()}
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "testhook: session-start or stop")
		return 0
	}
	switch args[0] {
	case "session-start":
		h.SessionStart()
	case "stop":
		h.Stop(args[1:], out, os.Stderr)
	}
	return 0
}

// SessionStart notes what the files are like, unless it did already: Claude Code starts a session again after a
// compaction, and what changed until then is still to be tested.
func (h Hook) SessionStart() {
	if _, err := os.Stat(h.State); err == nil {
		return
	}
	h.copyBase()
	h.note()
}

// Ask is what the agent is told after the result of tests that fail.
const Ask = "Put right what you can. When you are done, give your whole report again, with what still fails: only your last message becomes the report on the pull request."

// AskLeft is what the agent is told after lines and findings, when no test failed.
const AskLeft = "Put right what you can. When you are done, give your whole report again, with what is left and why: only your last message becomes the report on the pull request."

// Stop runs the tests in folders, which are relative to the root, if a file changed since the last note. It writes a line
// on log for the run, and when some tests fail, what Claude Code gives the agent so that it goes on. When all pass, or
// nothing ran, it writes nothing to out and the agent ends.
func (h Hook) Stop(folders []string, out, log io.Writer) {
	old, _ := os.ReadFile(h.State) // a missing note counts as a change
	if string(old) == h.snapshot() {
		return
	}
	o := h.outcome(folders)
	h.note() // what the tests themselves left is not the agent's change
	for _, line := range o.logs {
		fmt.Fprintln(log, "testhook: "+line)
	}
	if len(o.logs) > 0 {
		fmt.Fprintln(log, o.res.Line())
	}
	if o.text == "" {
		return
	}
	ask := AskLeft
	if o.failed {
		ask = Ask
	}
	// Nobody is left to tell when the agent's program has closed the pipe.
	_ = json.NewEncoder(out).Encode(map[string]string{"decision": "block", "reason": o.text + "\n\n" + ask})
}

func (h Hook) note() { h.save(h.snapshot()) }

// save drops its error: without the note the tests run once more, and nothing else is lost.
func (h Hook) save(s string) { _ = os.WriteFile(h.State, []byte(s), 0o600) }

// snapshot is a digest of the repository's files: their names, sizes and times of change. A file that is added or deleted
// changes it too.
func (h Hook) snapshot() string {
	sum := sha256.New()
	// The function below passes over what can't be read, so there is no error left to return.
	_ = filepath.WalkDir(h.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() && d.Name() == ".git" {
			return fs.SkipDir
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(h.Root, path)
		fmt.Fprintf(sum, "%s\x00%d\x00%d\x00%v\n", rel, info.Size(), info.ModTime().UnixNano(), info.Mode())
		return nil
	})
	return hex.EncodeToString(sum.Sum(nil))
}

// outcome is what a run of the hook gives: the lines for the log, and what the agent is told, empty when nothing is to be
// put right. failed says that a test failed or the code didn't build.
type outcome struct {
	logs   []string
	text   string
	failed bool
	res    Result // what each folder came to
}

func (h Hook) outcome(folders []string) outcome { //nolint:gocognit // older than the limit
	var mods []string
	for _, f := range folders {
		if _, err := os.Stat(filepath.Join(h.Root, filepath.FromSlash(f), "go.mod")); err == nil {
			mods = append(mods, f)
		}
	}
	if len(mods) == 0 {
		return outcome{}
	}
	checks := h.enabled()
	var kept string // why the checks are left out, when the files as the agent got them couldn't be kept
	if why, err := os.ReadFile(h.baseErrFile()); err == nil && !checks {
		kept = "the checks of lines and linters are left out: the files as the agent got them couldn't be kept: " + short(string(why))
	} else if _, err := os.Stat(filepath.Join(h.Root, filepath.FromSlash(ConfigFile))); err == nil && !checks {
		kept = "the checks of lines and linters are left out: the files as the agent got them are gone"
	}
	tmp, _ := os.MkdirTemp("", "loom-testhook-") // nothing is made of it where checks is false
	defer os.RemoveAll(tmp)
	var passed, none, lines []string
	var failures []failed
	var oks []ran
	var o outcome
	for i, f := range mods {
		dir := filepath.Join(h.Root, filepath.FromSlash(f))
		r := ran{folder: f, dir: dir}
		var out []byte
		var err error
		if checks && h.builds(dir) {
			r.profile = filepath.Join(tmp, fmt.Sprintf("cover-%d.out", i))
			out, r.skips, err = h.testCovered(dir, r.profile)
		} else {
			out, err = h.test(dir)
		}
		switch {
		case err != nil:
			fl := failure(f, h.Timeout, out, err)
			failures = append(failures, fl)
			lines = append(lines, fl.log)
			o.res.Folders = append(o.res.Folders, fl.folderResult)
		case !hasTests(out):
			none = append(none, f)
			oks = append(oks, r)
			o.res.Folders = append(o.res.Folders, Folder{Folder: f, Status: NoTests})
		default:
			passed = append(passed, f)
			oks = append(oks, r)
			o.res.Folders = append(o.res.Folders, Folder{Folder: f, Status: Passed})
		}
	}
	if len(passed) > 0 && len(failures) == 0 {
		lines = append(lines, "the Go tests passed in "+strings.Join(passed, ", "))
	} else if len(passed) > 0 {
		lines = append(lines, "passed in "+strings.Join(passed, ", "))
	}
	if len(none) > 0 {
		lines = append(lines, "no tests in "+strings.Join(none, ", "))
	}
	o.logs = []string{strings.Join(lines, "; ")}
	var failText string
	if len(failures) > 0 {
		o.failed = true
		failText = limit(failures)
	}
	if kept != "" {
		o.logs = append(o.logs, kept)
	}
	if !checks {
		o.text = failText
		return o
	}
	var untested, found []string
	if len(oks) > 0 {
		diffFile := filepath.Join(tmp, "change.diff")
		diffErr := h.diff(diffFile)
		for _, r := range oks {
			r.diff = diffFile
			r.others = nil
			for _, m := range mods {
				if m != r.folder {
					r.others = append(r.others, m)
				}
			}
			c := h.check(r, diffErr)
			o.logs = append(o.logs, c.log)
			if c.lines != "" {
				untested = append(untested, c.lines)
			}
			if c.findings != "" {
				found = append(found, c.findings)
			}
		}
	}
	o.text = compose(failText, append(untested, found...))
	return o
}

// compose puts the failures first, then the blocks, with a blank line between, in at most Limit characters in all. It cuts
// at the end of a line, and says when something is left out.
func compose(failText string, blocks []string) string {
	if len(blocks) == 0 {
		return failText
	}
	const note = "[The rest is left out.]"
	var all []string
	if failText != "" {
		all = append(all, strings.Split(failText, "\n")...)
	}
	for _, b := range blocks {
		if len(all) > 0 {
			all = append(all, "")
		}
		all = append(all, strings.Split(b, "\n")...)
	}
	if whole := strings.Join(all, "\n"); utf8.RuneCountInString(whole) <= Limit {
		return whole
	}
	budget := Limit - utf8.RuneCountInString(note) - 1
	var kept []string
	used := 0
	for _, l := range all {
		n := utf8.RuneCountInString(l) + 1
		if used+n > budget {
			break
		}
		kept = append(kept, l)
		used += n
	}
	return strings.Join(append(kept, note), "\n")
}

// ran is a folder whose tests passed.
type ran struct {
	folder, dir, profile, diff string
	others                     []string
	skips                      []skipped
}

// builds says whether the folder's packages build. With -coverpkg=./... every test binary needs every package, so one that
// doesn't build would fail all of them and hide the failures of the others: such a folder is tested without coverage.
func (h Hook) builds(dir string) bool {
	cmd := exec.CommandContext(context.Background(), "go", "build", "-o", os.DevNull, "./...")
	cmd.Dir = dir
	return cmd.Run() == nil
}

// hasTests says whether the output of a run of go test that passed shows a package that has tests: go test prints
// "ok" for it, and "?" for one without. An "ok" with "[no tests to run]" is a package without tests too.
func hasTests(out []byte) bool {
	for _, line := range strings.SplitAfter(string(out), "\n") {
		if strings.HasPrefix(line, "ok  \t") && !strings.Contains(line, "[no tests to run]") {
			return true
		}
	}
	return false
}

func (h Hook) test(dir string) ([]byte, error) {
	cmd := exec.CommandContext(context.Background(), "go", "test", "-timeout", h.Timeout, "./...")
	cmd.Dir = dir
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	return out.Bytes(), err
}

// testCovered runs the tests as ci does, with the coverage of all packages, in JSON, which is the only way that go test
// tells which tests skipped themselves besides -v. It gives the output that go test would have given without it.
func (h Hook) testCovered(dir, profile string) ([]byte, []skipped, error) {
	cmd := exec.CommandContext(context.Background(), "go", "test", "-json", "-timeout", h.Timeout, "-coverpkg=./...", "-coverprofile="+profile, "./...")
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	plain, skips := fromJSON(stdout.Bytes())
	mod := modulePath(dir)
	for i := range skips {
		switch {
		case skips[i].pkg == mod:
			skips[i].pkg = "."
		case mod != "":
			skips[i].pkg = strings.TrimPrefix(skips[i].pkg, mod+"/")
		}
	}
	return append(plain, stderr.Bytes()...), skips, err
}

var (
	failedTest = regexp.MustCompile(`^\s*--- FAIL: (\S+)`)
	failedPkg  = regexp.MustCompile(`^FAIL\s+(\S+)`)
	noBuild    = regexp.MustCompile(`^FAIL\s+(\S+)\s+\[(build|setup) failed\]`)
	running    = regexp.MustCompile(`^\s+(\S+) \(`)
)

// failure is what a folder's failing run tells: the names, then its output.
func failure(folder, timeout string, out []byte, err error) failed {
	var names []string
	add := func(n string) {
		if !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	var kept []string
	var timedOut, inRunning bool
	for _, line := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
		if m := failedTest.FindStringSubmatch(line); m != nil {
			add(m[1])
		}
		if strings.Contains(line, "test timed out after") {
			timedOut = true
		}
		if strings.TrimSpace(line) == "running tests:" {
			inRunning = true
		} else if m := running.FindStringSubmatch(line); inRunning && m != nil {
			add(m[1])
		} else {
			inRunning = false
		}
		if strings.HasPrefix(line, "ok  \t") || strings.HasPrefix(line, "?   \t") {
			continue
		}
		kept = append(kept, line)
	}
	var pkgs, unbuilt []string
	for _, line := range kept {
		if m := failedPkg.FindStringSubmatch(line); m != nil && !slices.Contains(pkgs, m[1]) {
			pkgs = append(pkgs, m[1])
		}
		if m := noBuild.FindStringSubmatch(line); m != nil && !slices.Contains(unbuilt, m[1]) {
			unbuilt = append(unbuilt, m[1])
		}
	}
	sort.Strings(pkgs)
	sort.Strings(unbuilt)
	var b strings.Builder
	if len(names) > 0 {
		fmt.Fprintf(&b, "Failing tests: %s\n", strings.Join(names, ", "))
	}
	if len(pkgs) > 0 {
		fmt.Fprintf(&b, "Failing packages: %s\n", strings.Join(pkgs, ", "))
	}
	if len(unbuilt) > 0 {
		fmt.Fprintf(&b, "Packages that didn't build: %s\n", strings.Join(unbuilt, ", "))
	}
	if timedOut {
		fmt.Fprintf(&b, "A test ran out of time and was stopped (the limit is %s).\n", timeout)
	}
	if len(kept) == 0 {
		fmt.Fprintf(&b, "go test failed: %v\n", err)
	}
	// The log's line has the names only, so that it stays one line.
	details := strings.TrimRight(b.String(), "\n")
	l := fmt.Sprintf("the Go tests failed in %s: %s", folder, strings.ReplaceAll(details, "\n", " "))
	tests, more1 := capNames(slices.Clone(names))
	packages, more2 := capNames(slices.Clone(pkgs))
	didntBuild, more3 := capNames(slices.Clone(unbuilt))
	res := Folder{Folder: folder, Status: Failed, Tests: tests, Packages: packages, NoBuild: didntBuild, More: more1 + more2 + more3}
	return failed{folder: folder, head: fmt.Sprintf("The Go tests in %s fail.\n%s", folder, details), output: strings.Join(kept, "\n"), log: l, folderResult: res}
}

// failed is what a folder's failing run tells: head has the names, output the rest, log the line for the log.
type failed struct {
	folder, head, output, log string
	folderResult              Folder
}

// limit joins the failures of all folders: the heads, with their names, first, then each folder's output, cut so that
// the whole is at most Limit characters and every folder has a share. It says when something is left out.
func limit(fs []failed) string {
	const note = "\n[The rest of the output is left out.]"
	var heads []string
	for _, f := range fs {
		heads = append(heads, f.head)
	}
	head := strings.Join(heads, "\n\n")
	total := utf8.RuneCountInString(head)
	for _, f := range fs {
		total += utf8.RuneCountInString(f.output) + utf8.RuneCountInString(f.folder) + 20
	}
	if total <= Limit {
		var b strings.Builder
		b.WriteString(head)
		for _, f := range fs {
			fmt.Fprintf(&b, "\n\nOutput of %s:\n%s", f.folder, f.output)
		}
		return b.String()
	}
	r := []rune(head)
	if len(r) > Limit-len([]rune(note)) {
		return strings.TrimRight(string(r[:Limit-len([]rune(note))]), "\n") + note
	}
	left := Limit - len(r) - len([]rune(note))
	var b strings.Builder
	b.WriteString(head)
	for i, f := range fs {
		title := fmt.Sprintf("\n\nOutput of %s:\n", f.folder)
		share := left/(len(fs)-i) - utf8.RuneCountInString(title)
		if share < 0 {
			share = 0
		}
		o := []rune(f.output)
		if len(o) > share {
			o = o[:share]
		}
		left -= utf8.RuneCountInString(title) + len(o)
		b.WriteString(title)
		b.WriteString(string(o))
	}
	return strings.TrimRight(b.String(), "\n") + note
}

var moduleLine = regexp.MustCompile(`(?m)^module\s+"?([^\s"]+)`)

// modulePath is the path that the go.mod in dir gives its module. The folder has a go.mod with a module line, or go test
// would have failed before.
func modulePath(dir string) string {
	data, _ := os.ReadFile(filepath.Join(dir, "go.mod"))
	return append(moduleLine.FindStringSubmatch(string(data)), "", "")[1]
}
