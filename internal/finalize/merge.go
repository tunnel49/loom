package finalize

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// block is a part of a spec or of a change's part for a spec: the lines of a requirement (name is its name), or
// those of a heading of level one or two with what stands under it (name is empty), or the lines before any heading.
type block struct {
	name  string
	head  string // the heading line of a block that isn't a requirement
	lines []string
}

const requirementHead = "### Requirement:"

var (
	scenarioHead = regexp.MustCompile(`^#### Scenario:\s*(.*?)\s*$`)
	fenceStart   = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	listedHead   = regexp.MustCompile("^\\s*[-*]\\s*`?### Requirement:")
	renameLine   = regexp.MustCompile("^\\s*[-*]\\s*(FROM|TO):\\s*`?### Requirement:\\s*(.*?)`?\\s*$")
)

// inFence tells for each line whether it is a line of a fenced code block, its fences included.
func inFence(lines []string) []bool {
	in := make([]bool, len(lines))
	var open string
	for i, line := range lines {
		m := fenceStart.FindStringSubmatch(line)
		switch {
		case open == "" && m != nil:
			open, in[i] = m[1], true
		case open != "":
			in[i] = true
			if m != nil && m[1][0] == open[0] && len(m[1]) >= len(open) && strings.TrimSpace(line[strings.Index(line, m[1])+len(m[1]):]) == "" {
				open = ""
			}
		}
	}
	return in
}

// blocks splits text at its requirements and its headings of level one and two. A heading in a code block is text.
func blocks(text string) []block {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	fenced := inFence(lines)
	bs := []block{{}}
	for i, line := range lines {
		if !fenced[i] {
			if name, ok := strings.CutPrefix(line, requirementHead); ok {
				bs = append(bs, block{name: strings.TrimSpace(name), lines: []string{line}})
				continue
			}
			if strings.HasPrefix(line, "# ") || strings.HasPrefix(line, "## ") {
				bs = append(bs, block{head: strings.TrimSpace(line), lines: []string{line}})
				continue
			}
		}
		last := &bs[len(bs)-1]
		last.lines = append(last.lines, line)
	}
	return bs
}

// scenarios gives the names of the scenarios of a requirement's block.
func (b block) scenarios() map[string]bool {
	found := map[string]bool{}
	fenced := inFence(b.lines)
	for i, line := range b.lines {
		if m := scenarioHead.FindStringSubmatch(line); m != nil && !fenced[i] {
			found[m[1]] = true
		}
	}
	return found
}

// render writes blocks as a spec: one empty line between them, one line break at the end.
func render(bs []block) string {
	var parts []string
	for _, b := range bs {
		lines := b.lines
		for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
			lines = lines[:len(lines)-1]
		}
		if len(lines) > 0 {
			parts = append(parts, strings.Join(lines, "\n"))
		}
	}
	return strings.Join(parts, "\n\n") + "\n"
}

// delta is what a change's part for a spec holds.
type delta struct {
	purpose              string
	renamed              [][2]string
	removed              []string
	modified, added      []block
	sawPurpose, anything bool
}

// readPart reads a change's part for a spec, or says why it isn't one.
func readPart(part string) (delta, error) { //nolint:gocognit // older than the limit
	var d delta
	var section string
	var from string
	var purpose []string
	for _, b := range blocks(part) {
		if b.name == "" && b.head != "" {
			section = strings.TrimSpace(strings.TrimLeft(b.head, "#"))
			if strings.HasPrefix(b.head, "# ") {
				section = ""
				continue
			}
			switch section {
			case "ADDED Requirements", "MODIFIED Requirements", "REMOVED Requirements", "RENAMED Requirements", "Purpose":
			default:
				return d, fmt.Errorf("it has the section %q, which isn't ADDED, MODIFIED, REMOVED or RENAMED Requirements, or Purpose", b.head)
			}
			if section == "Purpose" {
				d.sawPurpose = true
				purpose = append(purpose, b.lines[1:]...)
			}
			if section != "Purpose" && section != "RENAMED Requirements" {
				for _, line := range b.lines[1:] {
					if strings.TrimSpace(line) != "" {
						return d, fmt.Errorf("the line %q under %q belongs to no requirement", line, b.head)
					}
				}
			}
			if section == "RENAMED Requirements" {
				for _, line := range b.lines[1:] {
					if strings.TrimSpace(line) == "" {
						continue
					}
					m := renameLine.FindStringSubmatch(line)
					if m == nil {
						return d, fmt.Errorf("the line %q under %q isn't a FROM or TO with a requirement", line, b.head)
					}
					switch {
					case m[1] == "FROM" && from != "":
						return d, fmt.Errorf("the rename of %q has no TO", from)
					case m[1] == "FROM":
						from = m[2]
					case from == "":
						return d, fmt.Errorf("the rename to %q has no FROM", m[2])
					default:
						d.renamed = append(d.renamed, [2]string{from, m[2]})
						from, d.anything = "", true
					}
				}
				if from != "" {
					return d, fmt.Errorf("the rename of %q has no TO", from)
				}
			}
			continue
		}
		if b.name == "" {
			continue
		}
		fenced := inFence(b.lines)
		for i, line := range b.lines[1:] {
			if strings.HasPrefix(line, "### ") && !fenced[i+1] {
				return d, fmt.Errorf("the heading %q isn't one of a requirement", line)
			}
			if section == "REMOVED Requirements" && !fenced[i+1] && listedHead.MatchString(line) {
				return d, fmt.Errorf("the line %q names a requirement to remove that has no heading of its own", line)
			}
		}
		switch section {
		case "ADDED Requirements":
			d.added = append(d.added, b)
		case "MODIFIED Requirements":
			d.modified = append(d.modified, b)
		case "REMOVED Requirements":
			d.removed = append(d.removed, b.name)
		default:
			return d, fmt.Errorf("the requirement %q isn't under ADDED, MODIFIED, REMOVED or RENAMED Requirements", b.name)
		}
		d.anything = true
	}
	d.purpose = strings.TrimSpace(strings.Join(purpose, "\n"))
	if !d.anything {
		return d, fmt.Errorf("it has no requirement to add, modify, remove or rename")
	}
	return d, nil
}

// mergePart merges a change's part into the spec called name, whose text is spec if it is there. It gives the new text,
// or why the change doesn't fit.
func mergePart(name, spec string, exists bool, part string) (string, error) { //nolint:gocognit // older than the limit
	fail := func(format string, args ...any) (string, error) {
		return "", fmt.Errorf("the spec %s: %s", name, fmt.Sprintf(format, args...))
	}
	d, err := readPart(part)
	if err != nil {
		return fail("the change's part isn't one that can be merged: %v", err)
	}
	var bs []block
	if exists {
		bs = blocks(spec)
	} else {
		if d.purpose == "" {
			return fail("the spec isn't there yet, and the change has no Purpose for it: its Purpose is missing")
		}
		bs = []block{{}, {head: "# " + name + " Specification", lines: []string{"# " + name + " Specification"}},
			{head: "## Purpose", lines: []string{"## Purpose", "", d.purpose}},
			{head: "## Requirements", lines: []string{"## Requirements"}}}
	}
	find := func(req string) int {
		for i, b := range bs {
			if b.name != "" && b.name == req {
				return i
			}
		}
		return -1
	}
	had := map[string]bool{} // the names that the spec has before the change
	for _, b := range bs {
		had[b.name] = b.name != ""
	}
	for _, r := range d.renamed {
		at := find(r[0])
		if at < 0 {
			return fail("the requirement %q to rename isn't in the spec", r[0])
		}
		if had[r[1]] || find(r[1]) >= 0 {
			return fail("the requirement %q can't be renamed to %q: the spec has that name already", r[0], r[1])
		}
		bs[at].name = r[1]
		bs[at].lines = append([]string{requirementHead + " " + r[1]}, bs[at].lines[1:]...)
	}
	for _, r := range d.removed {
		at := find(r)
		if at < 0 {
			return fail("the requirement %q to remove isn't in the spec", r)
		}
		bs = append(bs[:at:at], bs[at+1:]...)
	}
	seen := map[string]bool{}
	for _, m := range d.modified {
		if seen[m.name] {
			return fail("the requirement %q is modified twice", m.name)
		}
		seen[m.name] = true
		at := find(m.name)
		if at < 0 {
			return fail("the requirement %q to modify isn't in the spec", m.name)
		}
		have := m.scenarios()
		for sc := range bs[at].scenarios() {
			if !have[sc] {
				return fail("the requirement %q is modified without its scenario %q", m.name, sc)
			}
		}
		bs[at] = m
	}
	for _, a := range d.added {
		if had[a.name] || find(a.name) >= 0 {
			return fail("the requirement %q can't be added: the spec has that name already", a.name)
		}
		at := -1
		for i, b := range bs {
			if b.head == "## Requirements" {
				at = i + 1
				for at < len(bs) && bs[at].name != "" {
					at++
				}
				break
			}
		}
		if at < 0 {
			return fail("the requirement %q can't be added: the spec has no section ## Requirements", a.name)
		}
		bs = append(bs[:at:at], append([]block{a}, bs[at:]...)...)
	}
	if !slices.ContainsFunc(bs, func(b block) bool { return b.name != "" }) {
		return fail("its last requirement %q can't be removed: a spec without requirements isn't valid", d.removed[len(d.removed)-1])
	}
	return render(bs), nil
}
