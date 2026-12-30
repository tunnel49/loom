// Package untestedlines names the changed lines of a Go module that no test runs, from the profiles of
// go test -coverprofile and the diff of the change (spec untested-lines). It reads files only: it runs
// neither the tests nor git, and nothing in the repository can leave code out of what it counts.
package untestedlines

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"go/scanner"
	"go/token"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

type list []string

func (l *list) String() string     { return strings.Join(*l, ",") }
func (l *list) Set(s string) error { *l = append(*l, s); return nil }

const usage = "usage: untested-lines [-root DIR] [-module DIR] [-measured-by-itself DIR]... -diff FILE PROFILE..."

// Main runs the command with its arguments, writes to out, and gives the exit code: 0 when tests run every
// changed line that counts, 1 when some is named, 2 when the input can't be read.
//
//	-root DIR               the repository's root (default ".")
//	-module DIR             the folder of the Go module that was tested, from the root (default ".")
//	-measured-by-itself DIR the folder of another module that is measured by itself, from the root; any number
//	-diff FILE              the diff of the whole repository
//
// The rest of the arguments are profiles.
func Main(args []string, out io.Writer) int {
	n, lines, err := run(args)
	if err != nil {
		fmt.Fprintf(out, "untested-lines: %v\n", err)
		return 2
	}
	w := bufio.NewWriter(out)
	defer w.Flush()
	if len(lines) == 0 {
		fmt.Fprintf(w, "Tests run every changed line that counts: %d.\n", n)
		return 0
	}
	notMeasured := false
	for _, l := range lines {
		mark := ""
		if l.NotMeasured {
			mark = " (not measured)"
			notMeasured = true
		}
		fmt.Fprintf(w, "%s:%d%s: %s\n", l.File, l.Line, mark, l.Text)
	}
	if len(lines) == 1 {
		fmt.Fprint(w, "1 changed line is run by no test. Write a test that runs it.")
	} else {
		fmt.Fprintf(w, "%d changed lines are run by no test. Write a test that runs each of them.", len(lines))
	}
	fmt.Fprintln(w, " Where none can, change the code so that the line goes. No line can be exempted.")
	if notMeasured {
		fmt.Fprintln(w, `"Not measured" means that no profile has the line. Look for what keeps it out of the tests' build: a build tag, the folder's name, a go.mod of its own or a //line comment.`)
	}
	return 1
}

// finding is a changed line that no test runs.
type finding struct {
	File        string
	Line        int
	Text        string
	NotMeasured bool
}

func run(args []string) (counted int, found []finding, err error) { //nolint:gocognit // older than the limit
	fs := flag.NewFlagSet("untested-lines", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	root := fs.String("root", ".", "")
	module := fs.String("module", ".", "")
	diffFile := fs.String("diff", "", "")
	var others list
	fs.Var(&others, "measured-by-itself", "")
	if err := fs.Parse(args); err != nil {
		return 0, nil, fmt.Errorf("%v (%s)", err, usage)
	}
	if *diffFile == "" {
		return 0, nil, fmt.Errorf("no diff is given (%s)", usage)
	}
	if fs.NArg() == 0 {
		return 0, nil, fmt.Errorf("no profile is given (%s)", usage)
	}
	modDir := clean(*module)
	modPath, err := modulePath(filepath.Join(*root, filepath.FromSlash(modDir)))
	if err != nil {
		return 0, nil, err
	}
	folders := []string{modDir}
	for _, o := range others {
		o = clean(o)
		if o == modDir {
			return 0, nil, fmt.Errorf("-measured-by-itself %s is the folder of the measured module", o)
		}
		if _, err := os.Stat(filepath.Join(*root, filepath.FromSlash(o), "go.mod")); err != nil {
			return 0, nil, fmt.Errorf("-measured-by-itself %s is not a folder with a go.mod", o)
		}
		folders = append(folders, o)
	}

	prof := profiles{}
	for _, f := range fs.Args() {
		if err := prof.readProfile(f); err != nil {
			return 0, nil, fmt.Errorf("cannot read the profile %s: %v", f, err)
		}
	}
	raw, err := os.ReadFile(*diffFile)
	if err != nil {
		return 0, nil, fmt.Errorf("cannot read the diff %s: %v", *diffFile, err)
	}
	diff, err := parseDiff(string(raw))
	if err != nil {
		return 0, nil, fmt.Errorf("cannot read the diff %s: %v", *diffFile, err)
	}

	files := make([]string, 0, len(diff))
	for f := range diff {
		if strings.HasSuffix(f, ".go") && !strings.HasSuffix(f, "_test.go") && ownedBy(f, folders) == 0 {
			files = append(files, f)
		}
	}
	sort.Strings(files)
	for _, f := range files {
		src, err := os.ReadFile(filepath.Join(*root, filepath.FromSlash(f)))
		if err != nil {
			return 0, nil, fmt.Errorf("the diff does not fit %s: %v", f, errors.Unwrap(err))
		}
		text := strings.Split(string(src), "\n")
		wanted := map[int]bool{}
		for _, a := range diff[f] {
			if a.Number < 1 || a.Number > len(text) || strings.TrimRight(text[a.Number-1], "\r") != strings.TrimRight(a.Text, "\r") {
				return 0, nil, fmt.Errorf("the diff does not fit %s: line %d is not the line that the diff adds", f, a.Number)
			}
			wanted[a.Number] = true
		}
		if other, err := lineCommentNaming(*root, f); err != nil {
			return 0, nil, err
		} else if other != "" {
			return 0, nil, fmt.Errorf("cannot tell which blocks of the profile are of %s: %s has a //line comment that names it", f, other)
		}
		if movesTo(f, src, path.Base(f), true) {
			return 0, nil, fmt.Errorf("cannot tell which blocks of the profile are of %s: a //line comment in it puts its code on other lines", f)
		}
		code, err := codeLines(f, src, wanted)
		if err != nil {
			return 0, nil, fmt.Errorf("cannot read the Go file %s: %v", f, err)
		}
		blocks := prof[profileName(modPath, modDir, f)]
		nums := make([]int, 0, len(code))
		for l := range code {
			nums = append(nums, l)
		}
		sort.Ints(nums)
		for _, l := range nums {
			counted++
			ran, unmeasured := true, false
			for _, p := range code[l] {
				m, r := at(blocks, p.Line, p.Col)
				if !m && p.AltLine != 0 {
					m, r = at(blocks, p.AltLine, p.AltCol)
				}
				if !r {
					ran = false
				}
				if !m {
					unmeasured = true
				}
			}
			if !ran {
				found = append(found, finding{f, l, strings.TrimSpace(text[l-1]), unmeasured})
			}
		}
	}
	return counted, found, nil
}

func clean(p string) string { return path.Clean(filepath.ToSlash(p)) }

// ownedBy gives 0 when the file belongs to the module that is measured (the first folder), else the index of
// the other module's folder that it belongs to. The deepest folder that holds the file owns it.
func ownedBy(file string, folders []string) int {
	best, depth := 0, -1
	for i, d := range folders {
		n := len(d)
		if d == "." {
			n = 0
		} else if !strings.HasPrefix(file, d+"/") {
			continue
		}
		if n > depth {
			best, depth = i, n
		}
	}
	return best
}

// profileName is the name that a profile gives to the file at path f of the repository.
func profileName(modPath, modDir, f string) string {
	rel := f
	if modDir != "." {
		rel = strings.TrimPrefix(f, modDir+"/")
	}
	return modPath + "/" + rel
}

func modulePath(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return "", fmt.Errorf("the module folder %s has no go.mod", dir)
	}
	for _, l := range strings.Split(string(data), "\n") {
		l = strings.TrimSpace(l)
		if rest, ok := strings.CutPrefix(l, "module"); ok && (rest == "" || rest[0] == ' ' || rest[0] == '\t') {
			if i := strings.Index(rest, "//"); i >= 0 {
				rest = rest[:i]
			}
			return strings.Trim(strings.TrimSpace(rest), `"`), nil
		}
	}
	return "", fmt.Errorf("the go.mod in %s has no module line", dir)
}

// lineCommentNaming gives a Go file of the package of f, other than f, that has a //line or /*line comment which
// names f in any form that Go takes, as the blocks of its code are then in the profile under the base name of f
// (go tool cover keeps only that). It gives "" when there is none. Go's scanner follows the comments, so the
// position of each token, as adjusted by them, tells.
func lineCommentNaming(root, f string) (string, error) {
	dir := path.Dir(f)
	siblings, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(dir), "*.go"))
	for _, s := range siblings {
		other := path.Join(dir, filepath.Base(s))
		if strings.HasSuffix(s, "_test.go") || other == f {
			continue
		}
		data, err := os.ReadFile(s)
		if err != nil {
			return "", fmt.Errorf("cannot read the Go file %s: %v", other, errors.Unwrap(err))
		}
		if movesTo(other, data, path.Base(f), false) {
			return other, nil
		}
	}
	return "", nil
}

// movesTo says whether a comment in the source moves the code that follows it to a file with the base name,
// when also to another line if sameFile is true.
func movesTo(name string, src []byte, base string, sameFile bool) bool {
	tf := token.NewFileSet().AddFile(name, -1, len(src))
	var s scanner.Scanner
	s.Init(tf, src, nil, 0)
	for {
		p, tok, _ := s.Scan()
		if tok == token.EOF {
			return false
		}
		adjusted, own := tf.PositionFor(p, true), tf.PositionFor(p, false)
		if path.Base(filepath.ToSlash(adjusted.Filename)) == base && (!sameFile || adjusted.Line != own.Line) {
			return true
		}
	}
}
