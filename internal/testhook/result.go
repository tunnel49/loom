package testhook

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// What a run of the tests came to, for those that read it after the hook: the act job takes it from what Claude Code reports of
// the hook, finalize puts it in the commit's message, and prepare tells it to a reviewer (spec agent-sandbox, "A reviewer is told the
// result of the commit's tests", and step-result, "A built commit carries the result of its tests").

// The statuses of a folder.
const (
	Passed  = "passed"
	Failed  = "failed"
	NoTests = "none" // its packages build, and none has a test
)

// ResultPrefix starts the line that the hook writes to standard error after the line for the log, with the result as JSON.
const ResultPrefix = "testhook-result: "

// maxNames is the most names of tests, and of packages, that a folder's result holds; More counts the others.
const maxNames = 100

// maxName is the most bytes of a name.
const maxName = 500

// Folder is what the tests of one folder came to.
type Folder struct {
	// Folder is relative to the repository's root, which is ".".
	Folder string `json:"folder"`
	Status string `json:"status"`
	// Tests, Packages and NoBuild are what go test named: the failing tests, the failing packages and those of them that didn't build.
	Tests    []string `json:"tests,omitempty"`
	Packages []string `json:"packages,omitempty"`
	NoBuild  []string `json:"nobuild,omitempty"`
	// More is how many names are left out for want of room.
	More int `json:"more,omitempty"`
}

// Result is what the last run of the tests came to, a folder after another.
type Result struct {
	Folders []Folder `json:"folders"`
}

// Line is the line for standard error that holds the result.
func (r Result) Line() string {
	data, _ := json.Marshal(r)
	return ResultPrefix + string(data)
}

// Tested gives the folders that had tests.
func (r Result) Tested() []Folder {
	var tested []Folder
	for _, f := range r.Folders {
		if f.Status != NoTests {
			tested = append(tested, f)
		}
	}
	return tested
}

var (
	folderName = regexp.MustCompile(`^(\.|[A-Za-z0-9._-]+(/[A-Za-z0-9._-]+)*)$`)
	treeID     = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
)

// Validate checks that the result is one that the hook could have written.
func (r Result) Validate() error {
	if len(r.Folders) == 0 {
		return errors.New("no folder")
	}
	var seen []string
	for _, f := range r.Folders {
		if !folderName.MatchString(f.Folder) || slices.Contains(strings.Split(f.Folder, "/"), "..") {
			return fmt.Errorf("%q is not a folder", f.Folder)
		}
		if slices.Contains(seen, f.Folder) {
			return fmt.Errorf("the folder %q twice", f.Folder)
		}
		seen = append(seen, f.Folder)
		switch f.Status {
		case Passed, NoTests:
			if len(f.Tests)+len(f.Packages)+len(f.NoBuild) > 0 || f.More != 0 {
				return fmt.Errorf("the folder %q has names, but didn't fail", f.Folder)
			}
		case Failed:
		default:
			return fmt.Errorf("the folder %q has the status %q", f.Folder, f.Status)
		}
		if f.More < 0 || len(f.Tests) > maxNames || len(f.Packages) > maxNames || len(f.NoBuild) > maxNames {
			return fmt.Errorf("the folder %q has too many names", f.Folder)
		}
		for _, n := range append(append(slices.Clone(f.Tests), f.Packages...), f.NoBuild...) {
			if n == "" || len(n) > maxName || !utf8.ValidString(n) || strings.IndexFunc(n, func(r rune) bool { return r <= ' ' || r == 0x7f }) >= 0 {
				return fmt.Errorf("%q is not a name", n)
			}
		}
	}
	return nil
}

// Parse reads a result as Marshal wrote it, and checks it.
func Parse(data []byte) (Result, error) {
	var r Result
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return Result{}, err
	}
	if dec.More() {
		return Result{}, errors.New("more than one value")
	}
	return r, r.Validate()
}

// FromStderr finds the result in what the hook wrote to standard error in one call. It says whether there was one.
func FromStderr(stderr string) (r Result, found bool, err error) {
	var lines []string
	for _, line := range strings.SplitAfter(stderr, "\n") {
		if rest, ok := strings.CutPrefix(line, ResultPrefix); ok {
			lines = append(lines, rest)
		}
	}
	switch len(lines) {
	case 0:
		return Result{}, false, nil
	case 1:
		r, err = Parse([]byte(lines[0]))
		return r, err == nil, err
	}
	return Result{}, false, errors.New("more than one result line")
}

// cap cuts names to what a folder's result holds and gives how many it left out.
func capNames(names []string) ([]string, int) {
	for i, n := range names {
		if len(n) > maxName {
			cut := maxName
			for cut > 0 && !utf8.RuneStart(n[cut]) {
				cut--
			}
			names[i] = n[:cut]
		}
	}
	if len(names) > maxNames {
		return names[:maxNames], len(names) - maxNames
	}
	return names, 0
}

// The commit's message holds the result like this, after the title, one line for each of its parts:
//
//	Tests-Tree: <the ID of the commit's own tree>
//	Tests-Archived: yes
//	Tests-Folder: build passed
//	Tests-Folder: . failed tests=TestA,TestB packages=example%2Ecom%2Fa nobuild=example%2Ecom%2Fa more=2
//
// A name is written with everything but letters, digits and _ as %XX, so that nothing in it can be a reference, a mention or an
// address that GitHub acts on: the names come from the agent's tests.
const (
	treeKey     = "Tests-Tree: "
	archivedKey = "Tests-Archived: "
	folderKey   = "Tests-Folder: "
	messageLead = "The Go tests that the factory ran when the agent said that it was done:"
)

// escape writes s with every byte but letters, digits and _ as %XX.
func escape(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// unescape reads what escape wrote.
func unescape(s string) (string, error) {
	var b []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '%':
			if i+2 >= len(s) {
				return "", fmt.Errorf("%q ends in a percent sign", s)
			}
			v, err := strconv.ParseUint(s[i+1:i+3], 16, 8)
			if err != nil || strings.ToUpper(s[i+1:i+3]) != s[i+1:i+3] {
				return "", fmt.Errorf("%q has a bad escape", s)
			}
			b = append(b, byte(v))
			i += 2
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_':
			b = append(b, c)
		default:
			return "", fmt.Errorf("%q holds a character that isn't escaped", s)
		}
	}
	return string(b), nil
}

func escapeAll(names []string) string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = escape(n)
	}
	return strings.Join(out, ",")
}

func unescapeAll(list string) ([]string, error) {
	var names []string
	for _, n := range strings.Split(list, ",") {
		name, err := unescape(n)
		if err != nil || name == "" {
			return nil, fmt.Errorf("%q is not a list of names", list)
		}
		names = append(names, name)
	}
	return names, nil
}

// Message gives the lines for a commit's message that hold r, for the commit whose tree is tree, and whether the Change was archived
// after the run. It is empty when no folder had tests.
func Message(r Result, tree string, archived bool) string {
	tested := r.Tested()
	if len(tested) == 0 {
		return ""
	}
	yes := "no"
	if archived {
		yes = "yes"
	}
	lines := []string{messageLead, treeKey + tree, archivedKey + yes}
	for _, f := range tested {
		line := folderKey + escape(f.Folder) + " " + f.Status
		for _, part := range []struct {
			key   string
			names []string
		}{{"tests", f.Tests}, {"packages", f.Packages}, {"nobuild", f.NoBuild}} {
			if len(part.names) > 0 {
				line += " " + part.key + "=" + escapeAll(part.names)
			}
		}
		if f.More > 0 {
			line += " more=" + strconv.Itoa(f.More)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n") + "\n"
}

// FromMessage reads the result from the message of the commit whose tree is tree. It says whether the message names that tree: when it
// doesn't, there is no result for the commit, and no error. When it does and the result can't be read, the error says why.
func FromMessage(message, tree string) (r Result, archived, found bool, err error) {
	var trees []string
	for _, line := range strings.SplitAfter(message, "\n") {
		if v, ok := strings.CutPrefix(strings.TrimRight(line, "\r\n"), treeKey); ok {
			trees = append(trees, v)
		}
	}
	if !slices.Contains(trees, tree) {
		return Result{}, false, false, nil
	}
	if len(trees) > 1 {
		return Result{}, false, true, errors.New("the message names a tree more than once")
	}
	if !treeID.MatchString(tree) {
		return Result{}, false, true, errors.New("the tree isn't an ID")
	}
	sawArchived := false
	for _, line := range strings.SplitAfter(message, "\n") {
		line = strings.TrimRight(line, "\r\n")
		switch {
		case strings.HasPrefix(line, treeKey):
		case strings.HasPrefix(line, archivedKey):
			if sawArchived {
				return Result{}, false, true, errors.New("the message says twice whether the Change was archived")
			}
			sawArchived = true
			switch line[len(archivedKey):] {
			case "yes":
				archived = true
			case "no":
			default:
				return Result{}, false, true, fmt.Errorf("%q isn't yes or no", line[len(archivedKey):])
			}
		case strings.HasPrefix(line, folderKey):
			f, err := parseFolder(line[len(folderKey):])
			if err != nil {
				return Result{}, false, true, err
			}
			r.Folders = append(r.Folders, f)
		case strings.HasPrefix(line, "Tests-"):
			return Result{}, false, true, fmt.Errorf("%q isn't a line of a result", line)
		}
	}
	if !sawArchived {
		return Result{}, false, true, errors.New("the message doesn't say whether the Change was archived")
	}
	if err := r.Validate(); err != nil {
		return Result{}, false, true, err
	}
	for _, f := range r.Folders {
		if f.Status == NoTests {
			return Result{}, false, true, errors.New("a folder without tests")
		}
	}
	return r, archived, true, nil
}

func parseFolder(s string) (Folder, error) {
	fields := strings.Split(s, " ")
	if len(fields) < 2 {
		return Folder{}, fmt.Errorf("%q isn't a folder's result", s)
	}
	name, err := unescape(fields[0])
	if err != nil {
		return Folder{}, err
	}
	f := Folder{Folder: name, Status: fields[1]}
	for _, field := range fields[2:] {
		key, value, ok := strings.Cut(field, "=")
		if !ok {
			return Folder{}, fmt.Errorf("%q isn't a part of a folder's result", field)
		}
		if key == "more" {
			if f.More, err = strconv.Atoi(value); err != nil || f.More <= 0 || strconv.Itoa(f.More) != value {
				return Folder{}, fmt.Errorf("more=%s isn't a count", value)
			}
			continue
		}
		names, err := unescapeAll(value)
		if err != nil {
			return Folder{}, err
		}
		switch key {
		case "tests":
			f.Tests = names
		case "packages":
			f.Packages = names
		case "nobuild":
			f.NoBuild = names
		default:
			return Folder{}, fmt.Errorf("%q isn't a part of a folder's result", key)
		}
	}
	return f, nil
}
