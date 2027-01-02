// Package definition reads a step's sandbox definition (docs/sandbox.md).
package definition

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/tunnel49/loom/internal/checks"
	"go.yaml.in/yaml/v3"
)

// Definition is a step's sandbox definition.
type Definition struct {
	// Instructions tell the step's agent what to do.
	Instructions string `yaml:"instructions"`
	// Model is the model the agent runs on, by its ID; empty: Sonnet.
	Model string `yaml:"model"`
	// Effort is the effort the agent makes, one of Efforts; empty: what Claude Code picks.
	Effort string `yaml:"effort"`
	// Result is what the agent hands back: a patch of what it changed, when empty, Findings, an Answer or Tasks.
	Result      string `yaml:"result"`
	Permissions struct {
		Readable []string `yaml:"readable"`
		Writable []string `yaml:"writable"`
	} `yaml:"permissions"`
	Policy struct {
		Allow []string `yaml:"allow"`
	} `yaml:"policy"`
	// Checks are rules over facts about the result, beside the policy (spec step-checks).
	Checks struct {
		// Collect names the collectors, each with its parameters.
		Collect map[string]map[string]any `yaml:"collect"`
		Rules   []Rule                    `yaml:"rules"`
	} `yaml:"checks"`
	Proxies []string `yaml:"proxies"`
	// Discussion asks for the Task's discussion: the agent is told the issue's title and text and what people with
	// Write in loom wrote on it, after what else it is told (spec agent-sandbox).
	Discussion bool `yaml:"discussion"`
	// SubIssues asks for the issue's sub-issues, open and closed: the agent is told each with its number, state, title and
	// text, after the issue (spec agent-sandbox).
	SubIssues bool `yaml:"sub-issues"`
	// IssueConventions asks for loom's conventions on issues: the agent is told the section "Issues" of docs/conventions.md
	// on loom's main, right after the step's instructions (spec agent-sandbox).
	IssueConventions bool `yaml:"issue-conventions"`
	// Answers asks the agent, besides its changes and its report, for an answer to each open thread of the reviewers on
	// the pull request it works on (spec fix-step, internal/answers).
	Answers bool `yaml:"answers"`
	// PullRequest asks the agent, besides its changes and its report, for the title, the What and the Why of the pull
	// request that the step opens (spec step-result, internal/prtext).
	PullRequest bool `yaml:"pull-request"`
	// TestFolders name the folders, as "/" or "/build/", whose Go tests run by themselves when the agent says that it is done,
	// if a file has changed; a folder without a go.mod is passed over (spec agent-sandbox).
	TestFolders []string `yaml:"test-folders"`
	// LastFix asks, of a step whose result is findings, for what the reviewed commit changed from its parent in fix.diff,
	// and for the findings that were open when that fix began (spec agent-sandbox).
	LastFix bool `yaml:"last-fix"`
	// Image names the file in config/sandbox on loom's main that holds the image the agent runs in, by its digest.
	// Empty: DefaultImage (spec sandbox-definition).
	Image string `yaml:"image"`
	// Scratch is the size of the agent's scratch volume, as 512M or 4G; empty: none.
	Scratch string `yaml:"scratch"`
	// Packages names the kind of package that the prepare job hands on in vendor/: Cargo, for the packages that the
	// Cargo.lock in the root names; empty: the Go modules of the go.mod files that the definition opens (spec step-artifacts).
	Packages string `yaml:"packages"`
}

// Cargo is the Packages of a definition that asks for the Rust packages of the Cargo.lock in the repository's root.
const Cargo = "cargo"

// Rule is a rule in CEL over a step's facts, with the message that says what is wrong when it doesn't give true.
type Rule struct {
	Rule    string `yaml:"rule"`
	Message string `yaml:"message"`
}

// Propose is the name of the step whose agent writes an OpenSpec change for a Task (spec propose-step). Its pull
// request is never merged by the factory, and refers to its issue without closing it.
const Propose = "propose"

// Record is the name of the step whose agent writes the decision record that an issue settles (spec record-step). Its
// pull request closes the issue, and is never merged by the factory: merging it makes the decision.
const Record = "record"

// Fix is the name of the step whose agent puts right a pull request that the step implement opened (spec fix-step). Its
// patch becomes one more commit on that pull request, which it opens none of its own for.
const Fix = "fix"

// Implement is the name of the step whose agent builds what an issue asks for, and whose pull request the step Fix works on.
const Implement = "implement"

// ChangeName is how OpenSpec names a change. The archive's have the date in front, and are in a folder of their own.
var ChangeName = regexp.MustCompile("^[a-z][a-z0-9]*(-[a-z0-9]+)*$")

// DefaultImage is the file in config/sandbox that holds the image of a definition that names none.
const DefaultImage = "agent-image"

// ImageFile gives the name of the file in config/sandbox that holds the image the definition's agent runs in.
func (d Definition) ImageFile() string {
	if d.Image == "" {
		return DefaultImage
	}
	return d.Image
}

// File gives the name of the file in config/sandbox that holds the definition of step when it is started in sandbox, which
// is empty for a step started in none. A sandbox that isn't named like a change could be a path, and gets an error.
func File(step, sandbox string) (string, error) {
	if sandbox == "" {
		return step + ".yaml", nil
	}
	if !ChangeName.MatchString(sandbox) {
		return "", fmt.Errorf("the sandbox %q isn't named like a change: lowercase letters, digits and single hyphens", sandbox)
	}
	return step + "-" + sandbox + ".yaml", nil
}

// Findings is the Result of a step whose agent reviews: a list of what it found (internal/findings).
const Findings = "findings"

// Answer is the Result of a step whose agent answers a discussion: what it says to the people in it (internal/answer).
const Answer = "answer"

// Tasks is the Result of a step whose agent splits a Story: the Tasks it needs and what is unclear (internal/tasks).
const Tasks = "tasks"

// Discuss is the name of the step whose agent answers what people wrote on an issue (spec discuss-step). Its message holds
// the issue's own text, whatever change the issue names.
const Discuss = "discuss"

// Results are the kinds of result a definition may name, beside the patch that it gives by naming none.
var Results = []string{Findings, Answer, Tasks}

// Efforts are the levels of effort that Claude Code takes as --effort.
var Efforts = []string{"low", "medium", "high", "xhigh", "max"}

// testFolder is how a folder in test-folders is written: no wildcards, and nothing a shell would read.
var testFolder = regexp.MustCompile(`^/([A-Za-z0-9._-]+/)*$`)

// TestDirs gives the folders of TestFolders relative to the repository's root, which is ".".
func (d Definition) TestDirs() []string {
	var dirs []string
	for _, f := range d.TestFolders {
		dirs = append(dirs, path.Clean("./"+strings.Trim(f, "/")))
	}
	return dirs
}

// ScratchBytes is the scratch volume's size in bytes, 0 when there is none.
func (d Definition) ScratchBytes() int64 {
	n, _ := scratchBytes(d.Scratch)
	return n
}

// scratchBytes reads a size in whole megabytes or gigabytes above zero, as 512M or 4G.
func scratchBytes(size string) (int64, error) {
	if size == "" {
		return 0, nil
	}
	shift := map[byte]uint{'M': 20, 'G': 30}[size[len(size)-1]]
	digits := size[:len(size)-1]
	n, err := strconv.ParseInt(digits, 10, 64)
	if shift == 0 || err != nil || n <= 0 || strings.TrimLeft(digits, "0123456789") != "" || n > 1<<(63-shift)-1 {
		return 0, fmt.Errorf("sandbox definition: scratch %q is not a size such as 512M or 4G", size)
	}
	return n << shift, nil
}

// Parse reads a definition and rejects it if it is malformed.
func Parse(data []byte) (Definition, error) { //nolint:gocognit // older than the limit
	var d Definition
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true) // anything but a named opening is refused
	if err := dec.Decode(&d); err != nil && !errors.Is(err, io.EOF) {
		return Definition{}, fmt.Errorf("sandbox definition: %w", err)
	}
	if _, err := scratchBytes(d.Scratch); err != nil {
		return Definition{}, err
	}
	if d.Image != "" && !ChangeName.MatchString(d.Image) {
		return Definition{}, fmt.Errorf("sandbox definition: image %q isn't named like a change: lowercase letters, digits and single hyphens", d.Image)
	}
	if d.Packages != "" && d.Packages != Cargo {
		return Definition{}, fmt.Errorf("sandbox definition: packages %q is not %s", d.Packages, Cargo)
	}
	if d.Effort != "" && !slices.Contains(Efforts, d.Effort) {
		return Definition{}, fmt.Errorf("sandbox definition: effort %q is not one of %s", d.Effort, strings.Join(Efforts, ", "))
	}
	if d.Result != "" && !slices.Contains(Results, d.Result) {
		return Definition{}, fmt.Errorf("sandbox definition: result %q is not one of %s", d.Result, strings.Join(Results, ", "))
	}
	if d.Answers && d.Result != "" {
		return Definition{}, errors.New("sandbox definition: answers is for a step whose result is a patch")
	}
	if d.LastFix && d.Result != Findings {
		return Definition{}, errors.New("sandbox definition: last-fix is for a step whose result is findings")
	}
	if d.PullRequest && (d.Result != "" || d.Answers) {
		return Definition{}, errors.New("sandbox definition: pull-request is for a step whose result is a patch, and that has no answers")
	}
	if err := d.checkChecks(); err != nil {
		return Definition{}, err
	}
	for _, f := range d.TestFolders {
		if !testFolder.MatchString(f) {
			return Definition{}, fmt.Errorf("sandbox definition: test-folders: %q is not a folder of the repository, such as / or /build/", f)
		}
		if err := checkPattern(f); err != nil {
			return Definition{}, fmt.Errorf("sandbox definition: test-folders: %q %s", f, err)
		}
	}
	lists := []struct {
		name     string
		patterns []string
	}{
		{"permissions.readable", d.Permissions.Readable},
		{"permissions.writable", d.Permissions.Writable},
		{"policy.allow", d.Policy.Allow},
	}
	for _, l := range lists {
		for _, p := range l.patterns {
			if err := checkPattern(p); err != nil {
				return Definition{}, fmt.Errorf("sandbox definition: %s: pattern %q %s", l.name, p, err)
			}
			if l.name == "permissions.writable" && d.Result == Findings {
				continue
			}
			if l.name != "permissions.readable" && matchesEverything(p) {
				return Definition{}, fmt.Errorf("sandbox definition: %s: pattern %q opens every path; name the paths instead", l.name, p)
			}
		}
	}
	return d, nil
}

// checkChecks rejects checks that can't be used: a collector or a parameter loom doesn't have, a rule that isn't
// valid CEL, or a rule without a message.
func (d Definition) checkChecks() error {
	for name, params := range d.Checks.Collect {
		if name != "lines" {
			return fmt.Errorf("sandbox definition: checks.collect: %q is not a collector loom has (lines is the only one)", name)
		}
		for param := range params {
			if param != "of" {
				return fmt.Errorf("sandbox definition: checks.collect.lines: %q is not a parameter of it (of is the only one)", param)
			}
		}
		of, ok := d.LinesOf()
		if !ok || len(of) == 0 {
			return errors.New("sandbox definition: checks.collect.lines: of must be a list of patterns, and name at least one")
		}
		for _, p := range of {
			if err := checkPattern(p); err != nil {
				return fmt.Errorf("sandbox definition: checks.collect.lines.of: pattern %q %s", p, err)
			}
		}
	}
	for i, r := range d.Checks.Rules {
		if strings.TrimSpace(r.Message) == "" {
			return fmt.Errorf("sandbox definition: checks.rules[%d] has no message", i)
		}
		if err := checks.Validate(r.Rule); err != nil {
			return fmt.Errorf("sandbox definition: checks.rules[%d] (%s): the rule is not usable: %w", i, r.Message, err)
		}
	}
	return nil
}

// LinesOf gives the patterns of the collector lines' parameter of, and whether the definition names that collector
// with a list of strings.
func (d Definition) LinesOf() ([]string, bool) {
	params, ok := d.Checks.Collect["lines"]
	if !ok {
		return nil, false
	}
	list, ok := params["of"].([]any)
	if !ok {
		return nil, false
	}
	var of []string
	for _, v := range list {
		s, ok := v.(string)
		if !ok {
			return nil, false
		}
		of = append(of, s)
	}
	return of, true
}

// Matches reports whether patterns, in the form of policy.allow, match a file at a repository path.
func Matches(patterns []string, file string) bool { return matches(patterns, file) }

// isGit reports whether a path segment names .git in any case, or as git's core.protectHFS
// (characters HFS+ ignores) or core.protectNTFS (trailing dots and spaces, the short name
// git~1) would see it.
func isGit(seg string) bool {
	seg = strings.Map(func(r rune) rune {
		if hfsIgnored(r) {
			return -1
		}
		return r
	}, seg)
	seg = strings.ToLower(strings.TrimRight(seg, ". "))
	return seg == ".git" || seg == "git~1"
}

// hfsIgnored holds the code points git's is_hfs_dotgit skips (utf8.c, next_hfs_char).
func hfsIgnored(r rune) bool {
	return (r >= 0x200c && r <= 0x200f) || (r >= 0x202a && r <= 0x202e) ||
		(r >= 0x206a && r <= 0x206f) || r == 0xfeff
}

// matchesEverything reports whether a pattern matches every path: "/" or nothing but wildcard
// segments.
func matchesEverything(p string) bool {
	if strings.HasPrefix(p, "!") {
		return false
	}
	for _, seg := range strings.Split(strings.Trim(p, "/"), "/") {
		if strings.Trim(seg, "*") != "" {
			return false
		}
	}
	return true
}

// checkPattern holds a pattern to repository paths in .gitignore form: relative to the
// repository root, with no ".." and no empty segment.
func checkPattern(p string) error {
	path := strings.TrimPrefix(p, "!")
	if path == "/" {
		return nil
	}
	path = strings.TrimSuffix(strings.TrimPrefix(path, "/"), "/")
	for _, seg := range strings.Split(path, "/") {
		switch seg {
		case "":
			return fmt.Errorf("has an empty segment")
		case "..":
			return fmt.Errorf("has a %q segment", "..")
		}
		if isGit(seg) {
			return fmt.Errorf("names .git, which is never opened")
		}
	}
	return nil
}

// Readable reports whether the definition's readable patterns match a file at a repository
// path (relative, with no leading "/").
func (d Definition) Readable(file string) bool { return matches(d.Permissions.Readable, file) }

// Writable reports whether the definition's writable patterns match a file at a repository path.
func (d Definition) Writable(file string) bool { return matches(d.Permissions.Writable, file) }

// WritableFolder reports whether the definition's writable patterns match a folder at a repository
// path, and with it everything in it.
func (d Definition) WritableFolder(folder string) bool {
	return matchesFolder(d.Permissions.Writable, strings.Split(folder, "/"))
}

// WritableBeside reports whether a writable file's folder is open for more than that file: whether a
// writable pattern matches the file without being its name.
func (d Definition) WritableBeside(file string) bool {
	others := slices.DeleteFunc(slices.Clone(d.Permissions.Writable), func(p string) bool { return p == "/"+file })
	return matches(others, file)
}

// Allowed reports whether the policy's allow patterns match a changed path.
func (d Definition) Allowed(file string) bool { return matches(d.Policy.Allow, file) }

// matches reports whether patterns match a file as .gitignore would: the last pattern that
// matches a name decides, and a file under a matched folder is matched whatever follows, since
// an exception can't re-include a file under a folder already matched. "/" matches every file.
func matches(patterns []string, file string) bool {
	segs := strings.Split(file, "/")
	return matchesFolder(patterns, segs[:len(segs)-1]) || lastMatch(patterns, segs, false)
}

// matchesFolder reports whether patterns match the folder at segs or one it is in.
func matchesFolder(patterns []string, segs []string) bool {
	for i := 1; i <= len(segs); i++ {
		if lastMatch(patterns, segs[:i], true) {
			return true
		}
	}
	return false
}

func lastMatch(patterns []string, segs []string, isDir bool) bool {
	matched := false
	for _, p := range patterns {
		neg := strings.HasPrefix(p, "!")
		p = strings.TrimPrefix(p, "!")
		if p == "/" {
			matched = !neg
			continue
		}
		dirOnly := strings.HasSuffix(p, "/")
		p = strings.TrimSuffix(p, "/")
		if dirOnly && !isDir {
			continue
		}
		var ok bool
		if strings.Contains(p, "/") {
			ok = globSegs(strings.Split(strings.TrimPrefix(p, "/"), "/"), segs)
		} else {
			ok, _ = path.Match(p, segs[len(segs)-1])
		}
		if ok {
			matched = !neg
		}
	}
	return matched
}

// globSegs matches path segments against pattern segments, where "**" stands for any number of
// segments (at least one when it ends the pattern, so "a/**" matches what is inside a).
func globSegs(pat, segs []string) bool {
	if len(pat) == 0 {
		return len(segs) == 0
	}
	if pat[0] == "**" {
		min := 0
		if len(pat) == 1 {
			min = 1
		}
		for i := min; i <= len(segs); i++ {
			if globSegs(pat[1:], segs[i:]) {
				return true
			}
		}
		return false
	}
	if len(segs) == 0 {
		return false
	}
	if ok, _ := path.Match(pat[0], segs[0]); !ok {
		return false
	}
	return globSegs(pat[1:], segs[1:])
}

// Visibility is a repository's or a proxy's visibility on GitHub.
type Visibility string

// Visibilities, from most to least public.
const (
	Public   Visibility = "public"
	Internal Visibility = "internal"
	Private  Visibility = "private"
)

// Proxy is what the pipeline knows about a named proxy.
type Proxy struct {
	Visibility Visibility // the most private thing it can read
}

// Proxies are the named proxies a definition may name, by name.
type Proxies map[string]Proxy

// CheckTarget rejects the definition for a repository with the given visibility.
// Whatever the agent writes is published by the push, so a definition that opens anything
// non-public may only target a repository at least as private.
func (d Definition) CheckTarget(target Visibility, proxies Proxies) error {
	for _, name := range d.Proxies {
		if target != Public && target != Internal && target != Private {
			return fmt.Errorf("sandbox definition: proxy %q can't be checked for a repository of unknown visibility %q", name, target)
		}
		p, ok := proxies[name]
		if !ok {
			return fmt.Errorf("sandbox definition: proxy %q is not known", name)
		}
		if rank(p.Visibility) > rank(target) {
			return fmt.Errorf("sandbox definition: proxy %q reads %s data, more private than the %s repository the step works on", name, p.Visibility, target)
		}
	}
	return nil
}

// rank orders visibilities from public (0) to private; an unknown one ranks as private.
func rank(v Visibility) int {
	switch v {
	case Public:
		return 0
	case Internal:
		return 1
	}
	return 2
}
