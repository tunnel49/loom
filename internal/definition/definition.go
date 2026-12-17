// Package definition reads a step's sandbox definition (docs/sandbox.md).
package definition

import (
	"bytes"
	"fmt"
	"io"
	"path"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Definition is a step's sandbox definition.
type Definition struct {
	Permissions struct {
		Readable []string `yaml:"readable"`
		Writable []string `yaml:"writable"`
	} `yaml:"permissions"`
	Policy struct {
		Allow []string `yaml:"allow"`
	} `yaml:"policy"`
	Proxies []string `yaml:"proxies"`
	// Scratch is the size of the agent's scratch volume, as 512M or 4G; empty: none.
	Scratch string `yaml:"scratch"`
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
func Parse(data []byte) (Definition, error) {
	var d Definition
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true) // anything but a named opening is refused
	if err := dec.Decode(&d); err != nil && err != io.EOF {
		return Definition{}, fmt.Errorf("sandbox definition: %w", err)
	}
	if _, err := scratchBytes(d.Scratch); err != nil {
		return Definition{}, err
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
			if l.name != "permissions.readable" && matchesEverything(p) {
				return Definition{}, fmt.Errorf("sandbox definition: %s: pattern %q opens every path; name the paths instead", l.name, p)
			}
		}
	}
	return d, nil
}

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
// repository root, with no "..", no empty segment, no ":" and no ",".
func checkPattern(p string) error {
	if strings.ContainsAny(p, ":,") {
		return fmt.Errorf("holds %q or %q", ":", ",")
	}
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
func (d Definition) Readable(file string) bool { return opens(d.Permissions.Readable, file) }

// Writable reports whether the definition's writable patterns match a file at a repository path.
func (d Definition) Writable(file string) bool { return opens(d.Permissions.Writable, file) }

// Allowed reports whether the policy's allow patterns match a changed path; a protected name
// only through a pattern naming its exact path.
func (d Definition) Allowed(file string) bool { return opens(d.Policy.Allow, file) }

// Named reports whether the policy names a path exactly: a pattern that is its whole path, with
// no wildcard.
func (d Definition) Named(file string) bool {
	for _, p := range d.Policy.Allow {
		if p == "/"+file {
			return true
		}
	}
	return false
}

// opens reports whether patterns open a file: as .gitignore would match it, except that a
// protected name opens only through patterns naming its exact path.
func opens(patterns []string, file string) bool {
	if !protected(file) {
		return matches(patterns, file)
	}
	var exact []string
	for _, p := range patterns {
		path := strings.TrimPrefix(p, "!")
		if strings.HasPrefix(path, "/") && !strings.HasSuffix(path, "/") && !strings.ContainsAny(path, "*?[") {
			exact = append(exact, p)
		}
	}
	return matches(exact, file)
}

// Protected names (docs/sandbox.md, "Protected names"), lower case: file and folder names
// matched at any depth, and paths matched as a path's ending.
var (
	protectedNames = map[string]bool{
		// Instructions for agents.
		"claude.md": true, "claude.local.md": true, "agents.md": true,
		// Build, test and tool configuration.
		"makefile": true, "package.json": true, "go.mod": true, "go.work": true,
		"pyproject.toml": true, "conftest.py": true, "pytest.ini": true, "tox.ini": true,
		"sitecustomize.py": true, "codeowners": true, "renovate.json": true,
		"catalog-info.yaml": true, "site": true,
	}
	protectedPaths = []string{"docs/conventions.md", "openspec/config.yaml"}
)

// Protected reports whether a repository path is .git, as isGit reads it, or a protected name,
// or lies under one.
func Protected(file string) bool {
	for _, seg := range strings.Split(file, "/") {
		if isGit(seg) {
			return true
		}
	}
	return protected(file)
}

// protected reports whether a file is or lies under a protected name: any name starting with a
// dot, or one of the names above, in any case.
func protected(file string) bool {
	lower := strings.ToLower(file)
	for _, seg := range strings.Split(lower, "/") {
		if strings.HasPrefix(seg, ".") || protectedNames[seg] {
			return true
		}
	}
	for _, p := range protectedPaths {
		if lower == p || strings.HasSuffix(lower, "/"+p) {
			return true
		}
	}
	return false
}

// matches reports whether patterns match a file as .gitignore would: the last pattern that
// matches a name decides, and a file under a matched folder is matched whatever follows, since
// an exception can't re-include a file under a folder already matched. "/" matches every file.
func matches(patterns []string, file string) bool {
	segs := strings.Split(file, "/")
	for i := 1; i < len(segs); i++ {
		if lastMatch(patterns, segs[:i], true) {
			return true
		}
	}
	return lastMatch(patterns, segs, false)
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
			return fmt.Errorf("sandbox definition: proxy %q can't be judged for a repository of unknown visibility %q", name, target)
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
