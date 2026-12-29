// Package designpage turns a change's design.md into one web page that plays its summary.
package designpage

import (
	"errors"
	"regexp"
	"strings"
	"unicode"
)

// Paragraph is one paragraph of the summary that is heard, split in sentences.
type Paragraph struct {
	Sentences []string
}

type item struct {
	level int // 0 for a paragraph
	text  string
}

var (
	headingRe = regexp.MustCompile(`^(#{1,6})[ \t]+(.*?)[ \t]*$`)
	fenceRe   = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})")
	codeRe    = regexp.MustCompile("`[^`]*`")
	imageRe   = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
	linkRe    = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	boldRe    = regexp.MustCompile(`\*\*(.+?)\*\*`)
	italicRe  = regexp.MustCompile(`\*([^*\s]|[^*\s][^*]*[^*\s])\*`)
	underRe   = regexp.MustCompile(`(^|[^\pL\pN_])_([^_\s]|[^_\s][^_]*[^_\s])_($|[^\pL\pN_])`)
)

// sections reads the level one and two sections of a design, by title, as headings and paragraphs.
// Fenced blocks are dropped, and a heading inside one is no heading.
func sections(md string) map[string]*[]item {
	out := map[string]*[]item{}
	var cur *[]item
	var para []string
	var fence string
	flush := func() {
		if len(para) > 0 && cur != nil {
			*cur = append(*cur, item{text: strings.Join(para, " ")})
		}
		para = nil
	}
	for _, line := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		if fence != "" {
			t := strings.TrimSpace(line)
			if strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if m := fenceRe.FindStringSubmatch(line); m != nil {
			flush()
			fence = m[1]
			continue
		}
		if m := headingRe.FindStringSubmatch(line); m != nil {
			flush()
			if len(m[1]) <= 2 {
				cur = nil
				if _, seen := out[m[2]]; !seen {
					cur = new([]item)
					out[m[2]] = cur
				}
				continue
			}
			if cur != nil {
				*cur = append(*cur, item{level: len(m[1]), text: m[2]})
			}
			continue
		}
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		para = append(para, strings.TrimSpace(line))
	}
	flush()
	return out
}

// clean removes what isn't heard from a text: code, images, the markup of links, bold and italics.
func clean(s string) string {
	// Code goes last: italics that start or end with it are found by what stands next to their markers.
	const code = "\x00"
	s = codeRe.ReplaceAllString(strings.ReplaceAll(s, code, " "), code)
	s = imageRe.ReplaceAllString(s, " ")
	s = linkRe.ReplaceAllString(s, "$1")
	s = boldRe.ReplaceAllString(s, "$1")
	s = italicRe.ReplaceAllString(s, " ")
	for {
		n := underRe.ReplaceAllString(s, "$1 $3")
		if n == s {
			break
		}
		s = n
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(s, code, " ")), " ")
}

func hasWord(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

// Split cuts a text into sentences. A sentence ends at . ! ? or …, with closing quotes or brackets after
// it, when a space follows and the next letter isn't a small one.
func Split(s string) []string {
	rs := []rune(s)
	var out []string
	start := 0
	add := func(end int) {
		// A sentence that starts with hyphens would be taken for an option by the speech program. In a list there can
		// be more after a space.
		t := strings.TrimLeftFunc(strings.TrimSpace(string(rs[start:end])), func(r rune) bool { return r == '-' || unicode.IsSpace(r) })
		if hasWord(t) {
			out = append(out, t)
		}
		start = end
	}
	for i := 0; i < len(rs); i++ {
		if !strings.ContainsRune(".!?…", rs[i]) {
			continue
		}
		j := i + 1
		for j < len(rs) && strings.ContainsRune("\"'”’»)]", rs[j]) {
			j++
		}
		if j >= len(rs) || !unicode.IsSpace(rs[j]) {
			continue
		}
		k := j
		for k < len(rs) && unicode.IsSpace(rs[k]) {
			k++
		}
		if k < len(rs) && unicode.IsLower(rs[k]) {
			continue
		}
		add(j)
		i = j - 1
	}
	add(len(rs))
	return out
}

// Parse reads the paragraphs under "## Summary" in the order they are heard, and nothing else of the design.
// It fails, saying what is missing, when there is nothing to record.
func Parse(md string) ([]Paragraph, error) {
	sum, ok := sections(md)["Summary"]
	if !ok {
		return nil, errors.New("the design has no \"## Summary\"")
	}
	var out []Paragraph
	for _, it := range *sum {
		if it.level == 0 {
			if ss := Split(clean(it.text)); len(ss) > 0 {
				out = append(out, Paragraph{Sentences: ss})
			}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("the summary has nothing to be heard")
	}
	return out, nil
}
