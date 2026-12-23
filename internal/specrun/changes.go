package specrun

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// chunk is a part of a spec.md: the text up to the first heading, a heading of level one or two with
// its text, or a requirement with its text.
type chunk struct {
	name string // the requirement's name; empty for the others
	head string // the heading line of a level one or two heading, such as "## ADDED Requirements"
	text string
}

const requirementHead = "### Requirement: "

// chunks splits a spec.md at its requirements and its headings of level one and two. Lines inside a
// fenced block never start a chunk.
func chunks(text string) []chunk {
	cs := []chunk{{}}
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		cur := &cs[len(cs)-1]
		if indent, fence, ok := fenceOpen(line); ok {
			_, next, _ := fenceBody(lines, i+1, indent, fence)
			end := min(next, len(lines)-1)
			cur.text += strings.Join(lines[i:end+1], "\n") + "\n"
			i = end
			continue
		}
		switch name, ok := strings.CutPrefix(line, requirementHead); {
		case ok:
			cs = append(cs, chunk{name: strings.TrimSpace(name), text: line + "\n"})
		case strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## "):
			cs = append(cs, chunk{head: strings.TrimSpace(line), text: line + "\n"})
		default:
			cur.text += line + "\n"
		}
	}
	return cs
}

// merge applies the part of a change to spec: what it adds comes last, what it modifies takes the place
// of the requirement of that name, and what it removes is gone.
func merge(spec, part string) (string, error) {
	cs := chunks(spec)
	section := ""
	for _, d := range chunks(part) {
		if d.head != "" {
			section = d.head
			continue
		}
		if d.name == "" {
			continue
		}
		at := -1
		for i, c := range cs {
			if c.name == d.name {
				at = i
			}
		}
		switch section {
		case "## ADDED Requirements":
			cs = append(cs, d)
		case "## MODIFIED Requirements", "## REMOVED Requirements":
			if at < 0 {
				return "", fmt.Errorf("the requirement %q isn't in the spec", d.name)
			}
			if section == "## REMOVED Requirements" {
				cs = append(cs[:at:at], cs[at+1:]...)
			} else {
				cs[at] = d
			}
		default:
			return "", fmt.Errorf("the requirement %q isn't under ADDED, MODIFIED or REMOVED Requirements", d.name)
		}
	}
	var b strings.Builder
	for _, c := range cs {
		b.WriteString(c.text)
	}
	return b.String(), nil
}

// archived reports whether the change is a folder of dir, named by a date, a hyphen and its name.
func archived(dir, change string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() || len(e.Name()) < 11 {
			continue
		}
		if _, err := time.Parse("2006-01-02", e.Name()[:10]); err == nil && e.Name()[10] == '-' && e.Name()[11:] == change {
			return true
		}
	}
	return false
}

// Load reads the spec at path, which is openspec/specs/<name>/spec.md, with the scenarios of the named
// changes: the part of a change for the spec is openspec/changes/<change>/specs/<name>/spec.md. The spec
// needn't exist if a change has a part for it. A change that is archived adds nothing. Load fails naming
// the change when it is neither open nor archived, is open with no part for the spec, or has a part that
// doesn't fit the spec. Where openspec/changes/archive doesn't exist, the change is left out and notes
// say so.
func Load(path string, changes ...string) (spec string, notes []string, err error) {
	name := filepath.Base(filepath.Dir(path))
	openspec := filepath.Dir(filepath.Dir(filepath.Dir(path)))
	base, readErr := os.ReadFile(path)
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		return "", nil, fmt.Errorf("reading the spec: %w", readErr)
	}
	spec = string(base)
	for _, c := range changes {
		if c == "" || c == "." || c == ".." || c == "archive" || strings.ContainsAny(c, `/\`) {
			return "", nil, fmt.Errorf("the change %q isn't the name of a change", c)
		}
		dir := filepath.Join(openspec, "changes", c)
		if info, statErr := os.Stat(dir); statErr != nil || !info.IsDir() {
			archive := filepath.Join(openspec, "changes", "archive")
			if info, statErr := os.Stat(archive); statErr != nil || !info.IsDir() {
				notes = append(notes, fmt.Sprintf("the change %q isn't there, and there is no archive to look in; it is left out", c))
			} else if !archived(archive, c) {
				return "", nil, fmt.Errorf("the change %q is neither open nor archived", c)
			}
			continue
		}
		part, partErr := os.ReadFile(filepath.Join(dir, "specs", name, "spec.md"))
		if partErr != nil {
			return "", nil, fmt.Errorf("the change %q has nothing for the spec %s: %w", c, name, partErr)
		}
		if readErr != nil {
			// The spec is new: the change's part is all of it.
			readErr = nil
			spec = ""
		}
		if spec, err = merge(spec, string(part)); err != nil {
			return "", nil, fmt.Errorf("the change %q doesn't fit the spec %s: %w", c, name, err)
		}
	}
	if readErr != nil {
		return "", nil, fmt.Errorf("reading the spec: %w", readErr)
	}
	return spec, notes, nil
}

// Old reads the list of old scenarios, old-scenarios.md beside the spec at path: the name on each line that
// starts with "- ". Without the file there are none. Old fails, saying which, when the list names a scenario
// that spec, the spec as Load gives it with its changes, doesn't have.
func Old(path, spec string) ([]string, error) {
	text, err := os.ReadFile(filepath.Join(filepath.Dir(path), "old-scenarios.md"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading the old scenarios: %w", err)
	}
	have := map[string]bool{}
	for _, sc := range parse(spec) {
		have[sc.name] = true
	}
	var old, missing []string
	for _, line := range strings.Split(string(text), "\n") {
		if name, ok := strings.CutPrefix(line, "- "); ok {
			if name = strings.TrimSpace(name); name == "" {
				continue
			}
			old = append(old, name)
			if !have[name] {
				missing = append(missing, fmt.Sprintf("%q", name))
			}
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("old-scenarios.md names scenarios that the spec doesn't have: %s", strings.Join(missing, ", "))
	}
	return old, nil
}
