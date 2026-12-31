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
func parseDiff(text string) (map[string][]addedLine, error) { //nolint:gocognit // older than the limit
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
	// needPlus: a "---" line was read and "+++" is to come. needHunk: a "+++" line was read and a change is to come.
	needPlus, needHunk := false, false
	endOfFile := func(i int) error {
		if needPlus || needHunk {
			return fmt.Errorf("line %d: the diff of %s is cut off after its header", i, path)
		}
		return nil
	}
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		switch {
		case strings.HasPrefix(l, "diff --cc ") || strings.HasPrefix(l, "diff --combined ") || strings.HasPrefix(l, "@@@"):
			return nil, fmt.Errorf("line %d is part of a combined diff of a merge", i+1)
		case strings.HasPrefix(l, "diff --git "):
			if err := endOfFile(i); err != nil {
				return nil, err
			}
			inFile, inHeader, path = true, true, ""
		case !inFile:
			return nil, fmt.Errorf("line %d is not part of a git diff", i+1)
		case inHeader && strings.HasPrefix(l, "--- "):
			needPlus = true
		case inHeader && strings.HasPrefix(l, "+++ "):
			p, err := newPath(strings.TrimPrefix(l, "+++ "))
			if err != nil {
				return nil, fmt.Errorf("line %d: %v", i+1, err)
			}
			path = p
			needPlus, needHunk = false, true
		case inHeader && strings.HasPrefix(l, "Binary files "):
			if err := binaryFile(l); err != nil {
				return nil, fmt.Errorf("line %d: %v", i+1, err)
			}
		case inHeader && !strings.HasPrefix(l, "@@ ") && !isHeaderLine(l):
			return nil, fmt.Errorf("line %d is not a line that git writes in the header of a file", i+1)
		case inHeader && !strings.HasPrefix(l, "@@ "):
		case !inHeader && !strings.HasPrefix(l, "@@ ") && !strings.HasPrefix(l, `\`):
			return nil, fmt.Errorf("line %d does not belong in a change", i+1)
		case strings.HasPrefix(l, "@@ "):
			inHeader, needHunk = false, false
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
	if err := endOfFile(len(lines)); err != nil {
		return nil, err
	}
	return added, nil
}

var headerPrefixes = []string{"index ", "old mode ", "new mode ", "new file mode ", "deleted file mode ",
	"similarity index ", "dissimilarity index ", "rename from ", "rename to ", "copy from ", "copy to "}

// isHeaderLine says whether git writes the line in the header of a file's diff, besides ---, +++ and Binary files.
func isHeaderLine(l string) bool {
	for _, p := range headerPrefixes {
		if strings.HasPrefix(l, p) {
			return true
		}
	}
	return false
}

// binaryFile reads "Binary files A and B differ". It fails for a Go file that counts, as the lines it changes
// are not in the diff, and passes over any other file.
func binaryFile(l string) error {
	rest := strings.TrimPrefix(l, "Binary files ")
	i := strings.LastIndex(rest, " and ")
	if i < 0 || !strings.HasSuffix(rest, " differ") {
		return fmt.Errorf("%q is not a line that git writes in the header of a file", l)
	}
	p, err := newPath(strings.TrimSuffix(rest[i+len(" and "):], " differ"))
	if err != nil {
		return err
	}
	if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
		return fmt.Errorf("git wrote only %q for %s, so its changed lines are not known; make the diff with git diff --text", l, p)
	}
	return nil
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
	// Git ends the path with a tab when it holds a space, after a quoted path too. A tab inside the quotes
	// is written as \t, so the first tab is always the one that git added.
	if i := strings.Index(s, "\t"); i >= 0 {
		s = s[:i]
	}
	if strings.HasPrefix(s, `"`) {
		u, err := strconv.Unquote(s)
		if err != nil {
			return "", fmt.Errorf("cannot read the quoted path %s", s)
		}
		s = u
	}
	if s == "/dev/null" {
		return "", nil
	}
	if !strings.HasPrefix(s, "b/") {
		return "", fmt.Errorf("the path %q does not begin with b/", s)
	}
	return s[2:], nil
}
