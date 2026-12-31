package testhook

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tunnel49/loom/internal/untestedlines"
)

// LintLimit is how long a run of golangci-lint may take before it is stopped.
const LintLimit = 2 * time.Minute

// HookBudget is how long the hook may have been at work when golangci-lint is started or stopped: the hook itself is stopped
// by Claude Code after 900 seconds, and the agent is then told nothing of its failing tests.
const HookBudget = 840 * time.Second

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
// true. It gives the first folder that couldn't be read, and goes on with the others.
func walk(root, rel string, visit func(rel string, d fs.DirEntry) bool) error {
	entries, err := os.ReadDir(filepath.Join(root, rel))
	for _, d := range entries {
		r := filepath.Join(rel, d.Name())
		if visit(r, d) && d.IsDir() {
			if e := walk(root, r, visit); err == nil {
				err = e
			}
		}
	}
	return err
}

// isVendor says whether the entry is a vendor folder of a module: the agent can't change it, and it is large.
func isVendor(root, rel string, d fs.DirEntry) bool {
	_, err := os.Stat(filepath.Join(root, filepath.Dir(rel), "go.mod"))
	return d.IsDir() && d.Name() == "vendor" && err == nil
}

// baseErrFile is where a failure to keep the files as the agent got them is noted, beside the files.
func (h Hook) baseErrFile() string { return h.State + "-base-error" }

// copyBase keeps the repository's files as they are now, in a repository that has a list of linters. A vendor folder is a
// link to the real one. When a file can't be read or written, the copy is dropped and the reason noted: the checks are
// then left out, as they can't tell what the agent changed.
func (h Hook) copyBase() {
	if _, err := os.Stat(filepath.Join(h.Root, filepath.FromSlash(ConfigFile))); err != nil {
		return
	}
	os.RemoveAll(h.baseDir())
	os.Remove(h.baseErrFile())
	if err := h.keepFiles(); err != nil {
		os.RemoveAll(h.baseDir())
		// Without the note, the log says only that the files are gone.
		_ = os.WriteFile(h.baseErrFile(), []byte(err.Error()), 0o600)
	}
}

// keepFiles does the work of copyBase and gives the first error.
func (h Hook) keepFiles() error {
	var failure error
	fail := func(err error) {
		if failure == nil {
			failure = err
		}
	}
	fail(os.MkdirAll(h.baseDir(), 0o700))
	err := walk(h.Root, ".", func(rel string, d fs.DirEntry) bool {
		src, dst := filepath.Join(h.Root, rel), filepath.Join(h.baseDir(), rel)
		switch {
		case isVendor(h.Root, rel, d):
			fail(os.Symlink(src, dst))
		case d.IsDir():
			fail(os.MkdirAll(dst, 0o700))
			return true
		case d.Type().IsRegular():
			data, err := os.ReadFile(src)
			if err != nil {
				fail(err)
				break
			}
			fail(os.WriteFile(dst, data, 0o600))
		}
		return false
	})
	if failure != nil {
		return failure
	}
	return err
}

// goFiles reads the Go files under root, except in vendor folders, by their paths from root. A file that can't be read counts as
// empty: copyBase has left the checks out when a file can't be read.
func goFiles(root string) map[string][]byte {
	files := map[string][]byte{}
	_ = walk(root, ".", func(rel string, d fs.DirEntry) bool {
		if d.IsDir() {
			return !isVendor(root, rel, d)
		}
		if d.Type().IsRegular() && strings.HasSuffix(rel, ".go") {
			files[rel], _ = os.ReadFile(filepath.Join(root, rel))
		}
		return false
	})
	return files
}

// similarity is the share of the lines of the longer of the two files that both have, as git's rename detection takes it.
func similarity(a, b []byte) float64 {
	la, lb := strings.Split(string(a), "\n"), strings.Split(string(b), "\n")
	count := map[string]int{}
	for _, l := range la {
		count[l]++
	}
	common := 0
	for _, l := range lb {
		if count[l] > 0 {
			count[l]--
			common++
		}
	}
	return float64(common) / float64(max(len(la), len(lb)))
}

// renames gives, for each Go file that the agent added, the file it was before when one was removed that is at least half the
// same, with paths from the root. Each removed file is taken once, the most alike first.
func (h Hook) renames() map[string]string {
	now, base := goFiles(h.Root), goFiles(h.baseDir())
	type pair struct {
		added, removed string
		score          float64
	}
	var pairs []pair
	for a, ad := range now {
		if _, ok := base[a]; ok || len(bytes.TrimSpace(ad)) == 0 {
			continue
		}
		for r, rd := range base {
			if _, ok := now[r]; ok {
				continue
			}
			if s := similarity(rd, ad); s >= 0.5 {
				pairs = append(pairs, pair{a, r, s})
			}
		}
	}
	slices.SortFunc(pairs, func(a, b pair) int {
		return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.added, b.added), cmp.Compare(a.removed, b.removed))
	})
	out := map[string]string{}
	taken := map[string]bool{}
	for _, p := range pairs {
		if _, ok := out[p.added]; ok || taken[p.removed] {
			continue
		}
		out[p.added] = p.removed
		taken[p.removed] = true
	}
	return out
}

// diff writes the diff of the Go files that changed since the agent started, as git writes it, to the file. A file that the
// agent moved is compared with the file it was.
func (h Hook) diff(file string) error {
	moved := h.renames()
	var b bytes.Buffer
	var failure error
	// A folder that can't be read counts as empty, as in goFiles.
	_ = walk(h.Root, ".", func(rel string, d fs.DirEntry) bool {
		if d.IsDir() {
			return !isVendor(h.Root, rel, d)
		}
		if !d.Type().IsRegular() || !strings.HasSuffix(rel, ".go") {
			return false
		}
		old := filepath.Join(h.baseDir(), rel)
		was, err := os.ReadFile(old)
		if err != nil && moved[rel] != "" {
			old = filepath.Join(h.baseDir(), moved[rel])
			was, err = os.ReadFile(old)
		}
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
	if !h.Started.IsZero() {
		left := time.Until(h.Started.Add(HookBudget))
		if left <= 0 {
			return nil, fmt.Errorf("golangci-lint was not started: the hook has been at work for %s", HookBudget)
		}
		limit = min(limit, left)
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
			f.line, _ = strconv.Atoi(m[2]) // digits, as findingLine asks
			f.col, _ = strconv.Atoi(m[3])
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

// sourceLines holds the lines of files, each read once.
type sourceLines map[string][]string

// text is the text of a line of a file, without the space around it.
func (c sourceLines) text(path string, line int) string {
	lines, ok := c[path]
	if !ok {
		data, _ := os.ReadFile(path)
		lines = strings.Split(string(data), "\n")
		c[path] = lines
	}
	if line < 1 || line > len(lines) {
		return ""
	}
	return strings.TrimSpace(lines[line-1])
}

func abs(n int) int { return max(n, -n) }

// newFindings gives the findings of the folder that weren't there when the agent started, as lines of text. A finding was
// there when the file (or the file it was before a move), the linter and the text are the same, wherever its line is. Of
// findings with all three the same, the old ones are those on the same source line, or else the nearest.
func (h Hook) newFindings(r ran) ([]string, error) { //nolint:gocognit // older than the limit
	now, err := h.lint(r.dir, r.folder)
	if err != nil || len(now) == 0 {
		return nil, err
	}
	before, err := h.lint(filepath.Join(h.baseDir(), filepath.FromSlash(r.folder)), r.folder)
	if err != nil {
		return nil, fmt.Errorf("as the agent got the files: %v", err)
	}
	was := map[string]string{} // a moved file's old path to its new one
	for added, removed := range h.renames() {
		was[filepath.ToSlash(removed)] = filepath.ToSlash(added)
	}
	type key struct{ file, linter, text string }
	type old struct {
		line int
		src  string
		used bool
	}
	src := sourceLines{}
	had := map[key][]*old{}
	for _, f := range before {
		o := &old{line: f.line, src: src.text(filepath.Join(h.baseDir(), filepath.FromSlash(f.file)), f.line)}
		file := f.file
		if n, ok := was[file]; ok {
			file = n
		}
		k := key{file, f.linter, f.text}
		had[k] = append(had[k], o)
	}
	matched := make([]bool, len(now))
	pending := map[key][]int{}
	for i, f := range now {
		k := key{f.file, f.linter, f.text}
		text := src.text(filepath.Join(h.Root, filepath.FromSlash(f.file)), f.line)
		var best *old
		for _, o := range had[k] {
			if !o.used && text != "" && o.src == text && (best == nil || abs(o.line-f.line) < abs(best.line-f.line)) {
				best = o
			}
		}
		if best != nil {
			best.used = true
			matched[i] = true
			continue
		}
		pending[k] = append(pending[k], i)
	}
	// What is left: an old finding whose line has changed is taken by the nearest finding now.
	for k, idx := range pending {
		for {
			bi, bj := -1, -1
			for j, o := range had[k] {
				if o.used {
					continue
				}
				for _, i := range idx {
					if !matched[i] && (bi < 0 || abs(o.line-now[i].line) < abs(had[k][bj].line-now[bi].line)) {
						bi, bj = i, j
					}
				}
			}
			if bi < 0 {
				break
			}
			matched[bi] = true
			had[k][bj].used = true
		}
	}
	var out []string
	for i, f := range now {
		if !matched[i] {
			out = append(out, f.String())
		}
	}
	return out, nil
}

// skipped is a test that skipped itself, with its package (without the module's path) and the reason it gave.
type skipped struct{ pkg, test, reason string }

type event struct {
	Action, Package, Test, Output, OutputType, ImportPath string
}

var (
	runLine    = regexp.MustCompile(`^=== (RUN|PAUSE|CONT|NAME)\b`)
	resultLine = regexp.MustCompile(`^\s*--- (PASS|SKIP)\b`)
	failLine   = regexp.MustCompile(`^\s*--- FAIL: `)
	// coverageLine is what go test writes of coverage outside of a package's "ok" line: for the package, and for one that has no tests.
	coverageLine = regexp.MustCompile(`^(\s*coverage: |\s+\S+\s+coverage: ).*% of statements`)
	skipSource   = regexp.MustCompile(`^\s*\S+\.go:\d+:\s*`)
)

// fromJSON gives what `go test` writes without -json (what failing tests print, in the order they finish), and the tests that
// skipped themselves. Only what a test prints that fails, and what is not a test's, is kept: -json prints also what the passing
// and skipping ones do, as -v does. A failing test is written as go test writes it: its "--- FAIL" line first, then what it
// printed, with its failing subtests inside it, each one deeper.
func fromJSON(raw []byte) ([]byte, []skipped) { //nolint:gocognit // older than the limit
	type test struct {
		evs     []event
		seqs    []int
		done    string
		failSeq int
	}
	var plain strings.Builder
	var skips []skipped
	tests := map[[2]string]*test{}
	var order [][2]string
	get := func(key [2]string) *test {
		if tests[key] == nil {
			tests[key] = &test{}
			order = append(order, key)
		}
		return tests[key]
	}
	// A package whose test build failed has output for the package and for the test's variant of it: only the latter is kept.
	var items []event
	for _, l := range strings.Split(string(raw), "\n") {
		if l == "" {
			continue
		}
		var e event
		if json.Unmarshal([]byte(l), &e) != nil {
			e = event{Action: "raw", Output: l + "\n"}
		}
		items = append(items, e)
	}
	variant := map[string]bool{}
	for _, e := range items {
		if e.Action == "build-output" {
			if i := strings.Index(e.ImportPath, " ["); i >= 0 {
				variant[e.ImportPath[:i]] = true
			}
		}
	}
	isFrame := func(e event, text string) bool {
		return e.OutputType == "frame" || runLine.MatchString(text) || resultLine.MatchString(text)
	}
	// keep writes what an event prints, except for the frame lines of go test.
	keep := func(e event) {
		for _, l := range strings.SplitAfter(e.Output, "\n") {
			if l != "" && !isFrame(e, strings.TrimRight(l, "\n")) {
				plain.WriteString(l)
			}
		}
	}
	// What a package prints is cut into lines: go test may write one line in several pieces.
	pending := map[string]string{}
	packageLine := func(l string) {
		text := strings.TrimRight(l, "\n")
		if text == "PASS" || coverageLine.MatchString(text) {
			return
		}
		plain.WriteString(l)
	}
	// parent is the longest name among the tests of the package that the name starts with, followed by "/": a subtest's name may
	// hold a "/" itself, as t.Run("GET /a") does. It is empty for a test that has none.
	parent := func(key [2]string) [2]string {
		var best [2]string
		for k := range tests {
			if k[0] == key[0] && len(k[1]) > len(best[1]) && strings.HasPrefix(key[1], k[1]+"/") {
				best = k
			}
		}
		return best
	}
	var render func(key [2]string, depth int)
	render = func(key [2]string, depth int) {
		t := tests[key]
		type part struct {
			seq   int
			text  string
			child [2]string
		}
		var parts []part
		indent := strings.Repeat("    ", depth)
		for i, e := range t.evs {
			for _, l := range strings.SplitAfter(e.Output, "\n") {
				if l == "" {
					continue
				}
				text := strings.TrimRight(l, "\n")
				switch {
				case failLine.MatchString(text):
					parts = append(parts, part{seq: -1, text: indent + strings.TrimLeft(l, " ")})
				case isFrame(e, text):
				case text == "":
					parts = append(parts, part{seq: t.seqs[i], text: l})
				default:
					parts = append(parts, part{seq: t.seqs[i], text: indent + l})
				}
			}
		}
		for k, c := range tests {
			if c.done == "fail" && parent(k) == key {
				parts = append(parts, part{seq: c.failSeq, child: k})
			}
		}
		sort.SliceStable(parts, func(i, j int) bool { return parts[i].seq < parts[j].seq })
		for _, p := range parts {
			if p.child != ([2]string{}) {
				render(p.child, depth+1)
			} else {
				plain.WriteString(p.text)
			}
		}
	}
	for seq, e := range items {
		key := [2]string{e.Package, e.Test}
		switch e.Action {
		case "raw":
			plain.WriteString(e.Output)
		case "build-output":
			if !strings.Contains(e.ImportPath, " [") && variant[e.ImportPath] {
				continue
			}
			plain.WriteString(e.Output)
		case "run":
			if e.Test != "" {
				get(key)
			}
		case "output":
			if e.Test == "" {
				pending[e.Package] += e.Output
				for {
					l, rest, ok := strings.Cut(pending[e.Package], "\n")
					if !ok {
						break
					}
					pending[e.Package] = rest
					packageLine(l + "\n")
				}
				continue
			}
			t := get(key)
			if t.done != "" {
				// A test's own output comes before its result: this is not its, as a timeout or a panic.
				keep(e)
				continue
			}
			t.evs = append(t.evs, e)
			t.seqs = append(t.seqs, seq)
		case "pass", "fail", "skip":
			if e.Test == "" {
				continue
			}
			t := get(key)
			t.done, t.failSeq = e.Action, seq
			switch e.Action {
			case "skip":
				// The whole of what the test printed: a reason may have several lines, and a test may log around it.
				var lines []string
				for _, o := range t.evs {
					for _, l := range strings.Split(o.Output, "\n") {
						if l = strings.TrimSpace(l); l != "" && !isFrame(o, l) {
							lines = append(lines, skipSource.ReplaceAllString(l, ""))
						}
					}
				}
				reason := strings.Join(lines, " ")
				if reason == "" {
					reason = "no reason given"
				}
				skips = append(skips, skipped{e.Package, e.Test, reason})
			case "fail":
				if parent(key) == ([2]string{}) {
					render(key, 0)
				}
			}
		}
	}
	var pkgs []string
	for pkg := range pending {
		pkgs = append(pkgs, pkg)
	}
	sort.Strings(pkgs)
	for _, pkg := range pkgs {
		if pending[pkg] != "" {
			packageLine(pending[pkg] + "\n")
		}
	}
	// A test that never finished: what it printed may be a timeout's or a panic's.
	for _, key := range order {
		if t := tests[key]; t.done == "" {
			for _, e := range t.evs {
				keep(e)
			}
		}
	}
	return []byte(plain.String()), skips
}
