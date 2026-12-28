package untestedlines

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// addedLine is a line that the diff adds, with its number in the new file and its text.
type addedLine struct {
	Number int
	Text   string
}

var hunkHeader = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

// parseDiff reads a git diff and returns the lines it adds, by the path of the file in the new version.
func parseDiff(text string) (map[string][]addedLine, error) {
	added := map[string][]addedLine{}
	if strings.TrimSpace(text) == "" {
		return added, nil
	}
	lines := strings.Split(text, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	inFile, inHeader := false, false
	path := ""
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		switch {
		case strings.HasPrefix(l, "diff --cc ") || strings.HasPrefix(l, "diff --combined ") || strings.HasPrefix(l, "@@@"):
			return nil, fmt.Errorf("line %d is part of a combined diff of a merge", i+1)
		case strings.HasPrefix(l, "diff --git "):
			inFile, inHeader, path = true, true, ""
		case !inFile:
			return nil, fmt.Errorf("line %d is not part of a git diff", i+1)
		case inHeader && strings.HasPrefix(l, "+++ "):
			p, err := newPath(strings.TrimPrefix(l, "+++ "))
			if err != nil {
				return nil, fmt.Errorf("line %d: %v", i+1, err)
			}
			path = p
		case !inHeader && !strings.HasPrefix(l, "@@ ") && !strings.HasPrefix(l, `\`):
			return nil, fmt.Errorf("line %d does not belong in a change", i+1)
		case strings.HasPrefix(l, "@@ "):
			inHeader = false
			m := hunkHeader.FindStringSubmatch(l)
			if m == nil {
				return nil, fmt.Errorf("line %d is not a hunk header", i+1)
			}
			oldN, newN := count(m[2]), count(m[4])
			next, _ := strconv.Atoi(m[3])
			for oldN > 0 || newN > 0 {
				i++
				if i >= len(lines) {
					return nil, errors.New("it ends in the middle of a change")
				}
				h := lines[i]
				switch {
				case strings.HasPrefix(h, "+"):
					if newN == 0 {
						return nil, fmt.Errorf("line %d adds more lines than its hunk header says", i+1)
					}
					if path != "" {
						added[path] = append(added[path], addedLine{next, h[1:]})
					}
					next++
					newN--
				case strings.HasPrefix(h, "-"):
					if oldN == 0 {
						return nil, fmt.Errorf("line %d removes more lines than its hunk header says", i+1)
					}
					oldN--
				case strings.HasPrefix(h, " ") || h == "":
					if oldN == 0 || newN == 0 {
						return nil, fmt.Errorf("line %d has more lines than its hunk header says", i+1)
					}
					oldN--
					newN--
					next++
				case strings.HasPrefix(h, `\`):
				default:
					return nil, fmt.Errorf("line %d does not belong in a change", i+1)
				}
			}
		}
	}
	return added, nil
}

func count(s string) int {
	if s == "" {
		return 1
	}
	n, _ := strconv.Atoi(s)
	return n
}

// newPath reads the path after "+++ ": "b/x", "/dev/null" (gives ""), or either in quotes.
func newPath(s string) (string, error) {
	if strings.HasPrefix(s, `"`) {
		u, err := strconv.Unquote(s)
		if err != nil {
			return "", fmt.Errorf("cannot read the quoted path %s", s)
		}
		s = u
	} else if i := strings.Index(s, "\t"); i >= 0 {
		s = s[:i]
	}
	if s == "/dev/null" {
		return "", nil
	}
	if !strings.HasPrefix(s, "b/") {
		return "", fmt.Errorf("the path %q does not begin with b/", s)
	}
	return s[2:], nil
}
