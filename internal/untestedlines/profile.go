package untestedlines

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// block is the span of a block of code in a profile: it begins at (StartLine, StartCol) and ends before (EndLine, EndCol).
type block struct{ StartLine, StartCol, EndLine, EndCol int }

// profiles holds what the profiles say, by the file's name as the profile writes it: whether each block was run by a test.
type profiles map[string]map[block]bool

var blockLine = regexp.MustCompile(`^(.+):(\d+)\.(\d+),(\d+)\.(\d+) (\d+) (\d+)$`)

// readProfile adds the profile in the file to p.
func (p profiles) readProfile(file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return errors.New("it is empty")
	}
	lines := strings.Split(string(data), "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if !strings.HasPrefix(lines[0], "mode:") {
		return errors.New(`it does not begin with "mode:"`)
	}
	for i, l := range lines[1:] {
		m := blockLine.FindStringSubmatch(l)
		if m == nil {
			return fmt.Errorf("line %d is not a block", i+2)
		}
		n := func(s string) int { v, _ := strconv.Atoi(s); return v }
		b := block{n(m[2]), n(m[3]), n(m[4]), n(m[5])}
		if p[m[1]] == nil {
			p[m[1]] = map[block]bool{}
		}
		p[m[1]][b] = p[m[1]][b] || n(m[7]) > 0
	}
	return nil
}

// at says whether some block holds the position, and whether one that was run does.
func at(blocks map[block]bool, line, col int) (measured, ran bool) {
	for b, r := range blocks {
		if (line > b.StartLine || line == b.StartLine && col >= b.StartCol) &&
			(line < b.EndLine || line == b.EndLine && col < b.EndCol) {
			measured = true
			ran = ran || r
		}
	}
	return
}
