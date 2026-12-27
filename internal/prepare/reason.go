package prepare

import (
	"io/fs"
	"os"
	"regexp"
	"strings"
)

// readReason gives the reason that the proposal of the OpenSpec change name gives, in commit, the checkout of
// a commit (reasonOf). It is empty when the proposal gives none.
func readReason(commit, step, name string) (string, error) {
	// A link in the commit can't lead out of a Root.
	root, err := os.OpenRoot(commit)
	if err != nil {
		return "", err
	}
	defer root.Close()
	data, err := fs.ReadFile(root.FS(), changeDir(root, step, name)+"/proposal.md")
	if err != nil {
		return "", err
	}
	return reasonOf(string(data)), nil
}

var listItem = regexp.MustCompile(`^([-*+]|\d+[.)])\s`)

// reasonOf gives what stands under ## Why in a proposal, up to the next heading, without the paragraph that
// starts with Task: or Tasks:, which links the issue and what it is part of. GitHub shows each line break of a
// description, so the lines of a paragraph, or of an item of a list, are joined: what comes out has one paragraph
// or item on a line. Paragraphs are one blank line apart, the items of a list none.
func reasonOf(proposal string) string {
	var blocks [][]string // each block is a paragraph or a list: its lines
	var current []string
	var last string // the line being built; "" when none
	flush := func() {
		if last != "" {
			current = append(current, last)
			last = ""
		}
		if len(current) > 0 {
			blocks = append(blocks, current)
			current = nil
		}
	}
	under := false
	for line := range strings.Lines(proposal) {
		line = strings.TrimRight(line, " \t\r\n")
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			if under {
				break
			}
			under = trimmed == "## Why"
			continue
		}
		switch {
		case !under:
		case trimmed == "":
			flush()
		case listItem.MatchString(trimmed):
			if last != "" {
				current = append(current, last)
			}
			last = line
		case last == "":
			last = trimmed
		default:
			last += " " + trimmed
		}
	}
	flush()
	var paragraphs []string
	for _, b := range blocks {
		if first := strings.TrimSpace(b[0]); strings.HasPrefix(first, "Task:") || strings.HasPrefix(first, "Tasks:") {
			continue
		}
		paragraphs = append(paragraphs, strings.Join(b, "\n"))
	}
	return strings.Join(paragraphs, "\n\n")
}
