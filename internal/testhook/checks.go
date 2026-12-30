package testhook

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/tunnel49/loom/internal/untestedlines"
)

// LintLimit is how long a run of golangci-lint may take before it is stopped.
const LintLimit = 2 * time.Minute

// ConfigFile is the file, from the repository's root, whose presence turns on the checks of lines and linters.
const ConfigFile = "config/golangci.yaml"

// enabled says whether the repository has a list of linters and the files of the agent's start were kept.
func (h Hook) enabled() bool {
	if _, err := os.Stat(filepath.Join(h.Root, filepath.FromSlash(ConfigFile))); err != nil {
		return false
	}
	_, err := os.Stat(h.baseDir())
	return err == nil
}

// baseDir is where the files as the agent got them are kept, beside the note: outside the repository.
func (h Hook) baseDir() string { return h.State + "-base" }

// walk calls visit for each entry under root/rel, deepest last, with its path from root; it goes into a folder when visit says
// true. What can't be read is passed over.
func walk(root, rel string, visit func(rel string, d fs.DirEntry) bool) {
	entries, _ := os.ReadDir(filepath.Join(root, rel))
	for _, d := range entries {
		r := filepath.Join(rel, d.Name())
		if visit(r, d) && d.IsDir() {
			walk(root, r, visit)
		}
	}
}

// isVendor says whether the entry is a vendor folder of a module: the agent can't change it, and it is large.
func isVendor(root, rel string, d fs.DirEntry) bool {
	_, err := os.Stat(filepath.Join(root, filepath.Dir(rel), "go.mod"))
	return d.IsDir() && d.Name() == "vendor" && err == nil
}

// copyBase keeps the repository's files as they are now, in a repository that has a list of linters. A vendor folder is a
// link to the real one.
func (h Hook) copyBase() {
	if _, err := os.Stat(filepath.Join(h.Root, filepath.FromSlash(ConfigFile))); err != nil {
		return
	}
	os.RemoveAll(h.baseDir())
	os.MkdirAll(h.baseDir(), 0o700)
	walk(h.Root, ".", func(rel string, d fs.DirEntry) bool {
		src, dst := filepath.Join(h.Root, rel), filepath.Join(h.baseDir(), rel)
		switch {
		case isVendor(h.Root, rel, d):
			os.Symlink(src, dst)
		case d.IsDir():
			os.MkdirAll(dst, 0o700)
			return true
		case d.Type().IsRegular():
			data, _ := os.ReadFile(src)
			os.WriteFile(dst, data, 0o600)
		}
		return false
	})
}

// diff writes the diff of the Go files that changed since the agent started, as git writes it, to the file.
func (h Hook) diff(file string) error {
	var b bytes.Buffer
	var failure error
	walk(h.Root, ".", func(rel string, d fs.DirEntry) bool {
		if d.IsDir() {
			return !isVendor(h.Root, rel, d)
		}
		if !d.Type().IsRegular() || !strings.HasSuffix(rel, ".go") {
			return false
		}
		old := filepath.Join(h.baseDir(), rel)
		was, err := os.ReadFile(old)
		now, _ := os.ReadFile(filepath.Join(h.Root, rel))
		if err != nil {
			old = "/dev/null"
		}
		if err == nil && bytes.Equal(was, now) {
			return false
		}
		cmd := exec.Command("git", "diff", "--no-index", "--text", "-U0", "--no-color", "--", old, filepath.Join(h.Root, rel))
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.Output()
		var exit *exec.ExitError
		if err != nil && !(errors.As(err, &exit) && exit.ExitCode() == 1) {
			failure = fmt.Errorf("git diff: %v", err)
		}
		// Git's own header names the two folders. The hunks, from the first @@, are what is wanted.
		_, hunks, found := strings.Cut(string(out), "\n@@ ")
		if found {
			rel = filepath.ToSlash(rel)
			fmt.Fprintf(&b, "diff --git a/%s b/%s\n--- a/%s\n+++ b/%s\n@@ %s", rel, rel, rel, rel, hunks)
		}
		return false
	})
	if failure != nil {
		return failure
	}
	return os.WriteFile(file, b.Bytes(), 0o600)
}

// checked is what the checks find in a folder whose tests passed: what the agent is told of lines and of findings, and the
// line for the log.
type checked struct {
	lines, findings, log string
}

var oneLine = regexp.MustCompile(`\s+`)

// short makes a reason fit on one line of the log.
func short(s string) string {
	s = strings.TrimSpace(oneLine.ReplaceAllString(s, " "))
	if r := []rune(s); len(r) > 300 {
		s = string(r[:300]) + "…"
	}
	return s
}

// plural says "1 line" or "3 lines".
func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

var linePrefix = regexp.MustCompile(`^[^\s:][^:]*:\d+(?: \(not measured\))?: `)

// SkipNote starts what the agent is told of tests that skipped themselves.
const SkipNote = "These tests skipped themselves here for want of something. Ci has gVisor and Podman and runs those that need them. If one of these runs a line above, that line needs no other test: name both in your report."

// FindingsNote starts what the agent is told of findings.
const FindingsNote = "The linters in `config/golangci.yaml` find this in what you changed:"

// check looks up the lines that no test runs and the new findings of a folder whose tests passed. diffErr is the error that
// kept the diff of the change from being made, if one did.
func (h Hook) check(r ran, diffErr error) checked {
	var c checked
	var parts []string
	lines, told, err := h.untested(r, diffErr)
	switch {
	case err != nil:
		parts = append(parts, "changed lines couldn't be looked up: "+short(err.Error()))
	case lines < 0:
		parts = append(parts, "changed lines couldn't be looked up: "+short(told))
		c.lines = told
	case lines == 0:
		parts = append(parts, "0 changed lines that no test runs")
	default:
		parts = append(parts, plural(lines, "changed line that no test runs", "changed lines that no test runs"))
		c.lines = told
		if len(r.skips) > 0 {
			c.lines += "\n\n" + skipNote(r)
		}
	}
	found, err := h.newFindings(r)
	if err != nil {
		parts = append(parts, "the linters gave no result: "+short(err.Error()))
	} else {
		parts = append(parts, plural(len(found), "new finding", "new findings"))
		if len(found) > 0 {
			c.findings = FindingsNote + "\n" + strings.Join(found, "\n")
		}
	}
	c.log = "in " + r.folder + ": " + strings.Join(parts, ", ")
	return c
}

// skipNote says which tests skipped themselves, with a line for each package and reason.
func skipNote(r ran) string {
	names := map[string][]string{}
	var heads []string
	for _, s := range r.skips {
		pkg := s.pkg
		if r.folder != "." {
			pkg = strings.TrimSuffix(r.folder+"/"+pkg, "/.")
		}
		head := fmt.Sprintf("`%s` (%s): ", pkg, s.reason)
		if _, ok := names[head]; !ok {
			heads = append(heads, head)
		}
		names[head] = append(names[head], s.test)
	}
	sort.Strings(heads)
	lines := []string{SkipNote}
	for _, head := range heads {
		lines = append(lines, head+strings.Join(names[head], ", "))
	}
	return strings.Join(lines, "\n")
}

// untested asks the code of cmd/untested-lines. It gives the number of lines, and what the command wrote when it found some
// (told). When the command says that it can't tell, it gives -1 and what it wrote; an error is a failure of the hook's own.
func (h Hook) untested(r ran, diffErr error) (n int, told string, err error) {
	if diffErr != nil {
		return 0, "", diffErr
	}
	args := []string{"-root", h.Root, "-module", r.folder, "-diff", r.diff}
	for _, o := range r.others {
		args = append(args, "-measured-by-itself", o)
	}
	args = append(args, r.profile)
	var out bytes.Buffer
	switch code := untestedlines.Main(args, &out); code {
	case 0:
		return 0, "", nil
	case 1:
		told = strings.TrimSpace(out.String())
		for _, l := range strings.Split(told, "\n") {
			if linePrefix.MatchString(l) {
				n++
			}
		}
		return n, told, nil
	default:
		return -1, strings.TrimSpace(out.String()), nil
	}
}

// finding is a line of golangci-lint's output.
type finding struct {
	file, text, linter string
	line, col          int
}

func (f finding) String() string {
	return fmt.Sprintf("%s:%d:%d: %s (%s)", f.file, f.line, f.col, f.text, f.linter)
}

var findingLine = regexp.MustCompile(`^(\S+\.go):(\d+):(\d+): (.*) \((\w+)\)$`)

// errMissing is the reason when the image has no golangci-lint.
var errMissing = errors.New("golangci-lint is missing")

// lint runs golangci-lint with the repository's list in dir, without --fix, and gives what it finds, with paths from the
// repository's root.
func (h Hook) lint(dir, folder string) ([]finding, error) {
	bin, err := exec.LookPath("golangci-lint")
	if err != nil {
		return nil, errMissing
	}
	limit := h.LintTimeout
	if limit == 0 {
		limit = LintLimit
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "run", "--config", filepath.Join(h.Root, filepath.FromSlash(ConfigFile)), "./...")
	cmd.Dir = dir
	cmd.WaitDelay = 5 * time.Second
	cmd.Env = os.Environ()
	if os.Getenv("GOLANGCI_LINT_CACHE") == "" {
		cmd.Env = append(cmd.Env, "GOLANGCI_LINT_CACHE="+h.State+"-lint-cache")
	}
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	err = cmd.Run()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("golangci-lint was stopped after %s", limit)
	}
	var found []finding
	for _, l := range strings.Split(out.String(), "\n") {
		if m := findingLine.FindStringSubmatch(l); m != nil {
			var f finding
			f.file, f.text, f.linter = m[1], m[4], m[5]
			fmt.Sscan(m[2], &f.line)
			fmt.Sscan(m[3], &f.col)
			if folder != "." {
				f.file = folder + "/" + f.file
			}
			found = append(found, f)
		}
	}
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit) && exit.ExitCode() == 1 && len(found) > 0:
	default:
		return nil, fmt.Errorf("golangci-lint failed (%v): %s", err, strings.TrimSpace(errs.String()))
	}
	return found, nil
}

// newFindings gives the findings of the folder that weren't there when the agent started, as lines of text. A finding was
// there when the file, the linter and the text are the same, wherever its line is.
func (h Hook) newFindings(r ran) ([]string, error) {
	now, err := h.lint(r.dir, r.folder)
	if err != nil || len(now) == 0 {
		return nil, err
	}
	before, err := h.lint(filepath.Join(h.baseDir(), filepath.FromSlash(r.folder)), r.folder)
	if err != nil {
		return nil, fmt.Errorf("as the agent got the files: %v", err)
	}
	type key struct{ file, linter, text string }
	had := map[key]int{}
	for _, f := range before {
		had[key{f.file, f.linter, f.text}]++
	}
	var out []string
	for _, f := range now {
		k := key{f.file, f.linter, f.text}
		if had[k] > 0 {
			had[k]--
			continue
		}
		out = append(out, f.String())
	}
	return out, nil
}

// skipped is a test that skipped itself, with its package (without the module's path) and the reason it gave.
type skipped struct{ pkg, test, reason string }

type event struct {
	Action, Package, Test, Output, ImportPath string
}

var (
	runLine    = regexp.MustCompile(`^=== (RUN|PAUSE|CONT|NAME)\b`)
	resultLine = regexp.MustCompile(`^\s*--- (PASS|SKIP)\b`)
	skipSource = regexp.MustCompile(`^\s*\S+\.go:\d+: `)
)

// fromJSON gives what `go test` writes without -json (what failing tests print, in the order they printed it), and the tests that
// skipped themselves. Only what a test prints that fails, and what is not a test's, is kept: -json prints also what the passing
// and skipping ones do, as -v does.
func fromJSON(raw []byte) ([]byte, []skipped) {
	type item struct {
		e   event
		raw string
		ok  bool
	}
	var items []item
	status := map[[2]string]string{}
	for _, l := range strings.Split(string(raw), "\n") {
		if l == "" {
			continue
		}
		var e event
		if json.Unmarshal([]byte(l), &e) != nil {
			items = append(items, item{raw: l})
			continue
		}
		items = append(items, item{e: e, ok: true})
		if e.Test != "" && (e.Action == "pass" || e.Action == "fail" || e.Action == "skip") {
			status[[2]string{e.Package, e.Test}] = e.Action
		}
	}
	// A package whose test build failed has output for the package and for the test's variant of it: only the latter is kept.
	variant := map[string]bool{}
	for _, it := range items {
		if it.ok && it.e.Action == "build-output" {
			if i := strings.Index(it.e.ImportPath, " ["); i >= 0 {
				variant[it.e.ImportPath[:i]] = true
			}
		}
	}
	var plain strings.Builder
	reasons := map[[2]string]string{}
	for _, it := range items {
		if !it.ok {
			plain.WriteString(it.raw + "\n")
			continue
		}
		e := it.e
		switch e.Action {
		case "build-output":
			if !strings.Contains(e.ImportPath, " [") && variant[e.ImportPath] {
				continue
			}
			plain.WriteString(e.Output)
		case "output":
			st := status[[2]string{e.Package, e.Test}]
			for _, l := range strings.SplitAfter(e.Output, "\n") {
				text := strings.TrimRight(l, "\n")
				if text == "" || runLine.MatchString(text) || resultLine.MatchString(text) || (e.Test == "" && (text == "PASS" || strings.HasPrefix(text, "coverage: "))) {
					continue
				}
				if e.Test != "" && st != "fail" && st != "" {
					if st == "skip" {
						reasons[[2]string{e.Package, e.Test}] = skipSource.ReplaceAllString(text, "")
					}
					continue
				}
				plain.WriteString(l)
			}
		}
	}
	var skips []skipped
	for _, it := range items {
		if it.ok && it.e.Action == "skip" && it.e.Test != "" {
			reason := strings.TrimSpace(reasons[[2]string{it.e.Package, it.e.Test}])
			if reason == "" {
				reason = "no reason given"
			}
			skips = append(skips, skipped{it.e.Package, it.e.Test, reason})
		}
	}
	return []byte(plain.String()), skips
}
