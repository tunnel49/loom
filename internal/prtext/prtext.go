// Package prtext is what the agents of the steps propose and record hand back for their pull request, beside the
// report: its title, its What and its Why (spec step-result). It checks them and makes them harmless, since they end up
// in a description that GitHub reads as Markdown and in a commit message that it reads as it is written.
package prtext

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TitleLimit is the most characters of the title that the agent hands back. The check pr-title allows 60 with the type.
const TitleLimit = 54

// Prefix is what a pull request's title starts with, before the agent's.
const Prefix = "docs: "

// Schema is the JSON Schema of what the agent hands back. It holds what Claude Code can check while the agent still
// runs; Prepare checks the rest.
const Schema = `{"type":"object","additionalProperties":false,"required":["report"],"properties":{` +
	`"report":{"type":"string","description":"What you changed and why, and what you chose where the task left something open."},` +
	`"pull_request":{"type":"object","additionalProperties":false,"required":["title","what","why"],"description":"Leave it out if you changed no file.","properties":{` +
	`"title":{"type":"string","minLength":1,"maxLength":54,"pattern":"^[^#@]*$","description":"At most 54 characters, without # and @, in plain text."},` +
	`"what":{"type":"string","minLength":1,"description":"Two or three sentences in plain text."},` +
	`"why":{"type":"string","minLength":1,"description":"Two or three sentences in plain text."}}}}}`

// Texts are the three texts of the pull request, as the agent wrote them.
type Texts struct {
	Title string `json:"title"`
	What  string `json:"what"`
	Why   string `json:"why"`
}

// Form is what the agent hands back.
type Form struct {
	Report string
	// Texts is nil when the agent handed back none.
	Texts *Texts
}

// Parse reads what an agent handed back, and refuses what isn't in Schema's form but for what only Prepare can check:
// a text of the pull request may be empty or missing here.
func Parse(data []byte) (Form, error) {
	var f struct {
		Report      *string `json:"report"`
		PullRequest *Texts  `json:"pull_request"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return Form{}, fmt.Errorf("what the agent handed back isn't in the right form: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Form{}, errors.New("what the agent handed back isn't in the right form: something follows it")
	}
	if f.Report == nil {
		return Form{}, errors.New("what the agent handed back isn't in the right form: the report is missing")
	}
	return Form{*f.Report, f.PullRequest}, nil
}

// ParseTexts reads the texts alone, as the act job hands them on.
func ParseTexts(data []byte) (Texts, error) {
	var t Texts
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&t); err != nil {
		return Texts{}, fmt.Errorf("the texts for the pull request aren't in the right form: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Texts{}, errors.New("the texts for the pull request aren't in the right form: something follows them")
	}
	return t, nil
}

// Ready are the texts of a pull request that it can be opened with.
type Ready struct {
	Title string // with its type, as the pull request and its commit have it
	What  string // one paragraph that acts on nothing
	Why   string // the same
}

// Missing checks the texts of an agent that changed files but handed back none.
func Missing() error {
	return errors.New("the agent changed files but handed back no title, What and Why for the pull request")
}

// Prepare checks the texts and makes the pull request's from them. The error says what is wrong, for the run page, and
// holds none of the agent's words.
func Prepare(t Texts) (Ready, error) {
	title := Title(t.Title)
	what, why := Plain(t.What), Plain(t.Why)
	var missing []string
	for _, m := range []struct {
		name, text string
	}{{"title", title}, {"What", what}, {"Why", why}} {
		if m.text == "" {
			missing = append(missing, m.name)
		}
	}
	if len(missing) > 0 {
		return Ready{}, fmt.Errorf("the agent handed back no %s for the pull request, or an empty one", strings.Join(missing, ", no "))
	}
	if n := utf8.RuneCountInString(title); n > TitleLimit {
		return Ready{}, fmt.Errorf("the pull request's title is %d characters long, and %d characters are the most", n, TitleLimit)
	}
	if names(title) {
		return Ready{}, errors.New("the pull request's title names an issue, a pull request, a person or an address")
	}
	if skipCI.MatchString(title) {
		return Ready{}, errors.New("the pull request's title holds words that keep ci from starting")
	}
	return Ready{Prefix + title, what, why}, nil
}

// Title makes the title that the agent handed back one line, begins it in lower case, but for a first word that has a
// capital further on, such as HTTP or GitHub, and ends it without a full stop.
func Title(s string) string {
	s = strings.TrimRight(oneLine(s), ". ")
	first, size := utf8.DecodeRuneInString(s)
	word, _, _ := strings.Cut(s[size:], " ")
	if size > 0 && !strings.ContainsFunc(word, unicode.IsUpper) {
		s = string(unicode.ToLower(first)) + s[size:]
	}
	return s
}

var (
	escaped   = regexp.MustCompile(`\\([[:punct:]])`)
	skipCI    = regexp.MustCompile(`(?i)\[(skip ci|ci skip|no ci|skip actions|actions skip)\]`)
	reference = regexp.MustCompile(`(?i)gh-\d|://|www\.|/(issues|pulls?|discussions)/\d`)
	issueSign = regexp.MustCompile(`#(\d)`)
	ghSign    = regexp.MustCompile(`(?i)(gh-)(\d)`)
	person    = regexp.MustCompile(`@([A-Za-z0-9_])`)
	scheme    = regexp.MustCompile(`://(\S)`)
	www       = regexp.MustCompile(`(?i)(www)\.`)
	path      = regexp.MustCompile(`(?i)(/(?:issues|pulls?|discussions)/)(\d)`)
	entity    = regexp.MustCompile(`&(#[0-9]+|#[xX][0-9a-fA-F]+|[A-Za-z][A-Za-z0-9]*);`)
	link      = regexp.MustCompile(`\](\(|:|\[)`)
	markup    = regexp.MustCompile(`<([A-Za-z/!?])`)
	breaking  = regexp.MustCompile(`(?i)(BREAKING[ -]CHANGE):`)
	numbered  = regexp.MustCompile(`^(\d{1,9})([.)])`)
)

// names reports whether a title, already in one line, closes or mentions an issue, a pull request or a person, or holds
// an address.
func names(title string) bool {
	return strings.ContainsAny(title, "#@") || reference.MatchString(title)
}

// invisible reports whether nobody sees a character, so that it could hide a reference from a check or get lost on its
// way into GitHub's text.
func invisible(r rune) bool {
	switch {
	case unicode.IsSpace(r):
		return false
	case unicode.Is(unicode.Cf, r), unicode.Is(unicode.Cc, r):
		return true
	case r >= 0xFE00 && r <= 0xFE0F, r >= 0xE0100 && r <= 0xE01EF, r >= 0x180B && r <= 0x180F: // variation selectors
		return true
	}
	return r == 0x034F || r == 0x115F || r == 0x1160 || r == 0x3164 || r == 0xFFA0 // fillers that show nothing
}

// oneLine leaves out the characters that nobody sees, and makes every run of white space a space.
func oneLine(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case invisible(r):
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// Plain makes text that an agent wrote one paragraph that closes and mentions no issue, pull request or person, holds no
// address, image, link, heading, HTML or footer, whether GitHub reads it as Markdown or as it is written, and in which
// every word can still be read. A space breaks what GitHub would link, since a zero-width space can get lost, and
// a backslash only counts as Markdown; the latter stands only where a paragraph would begin as something else.
func Plain(s string) string {
	s = oneLine(s)
	// More than once, since breaking one reference can take the beginning of the next with it: www.www.example.com.
	for before := ""; before != s; {
		before = s
		s = broken(s)
	}
	// A single backtick begins code within the text, and only three of them a block of it.
	if s != "" && (strings.ContainsRune("#>-+*_=~|", rune(s[0])) || strings.HasPrefix(s, "```")) {
		s = `\` + s
	}
	return numbered.ReplaceAllString(s, `$1\$2`)
}

// broken puts a space into each reference, address, link and the like that it finds in s.
func broken(s string) string {
	// Markdown drops a backslash before punctuation, and GitHub links what is left: GH\-1 would become a reference.
	s = escaped.ReplaceAllString(s, `\ $1`)
	// GitHub starts no ci for a commit whose message holds one of these.
	s = skipCI.ReplaceAllString(s, "[ $1]")
	s = entity.ReplaceAllString(s, "& $1;")
	s = issueSign.ReplaceAllString(s, "# $1")
	s = ghSign.ReplaceAllString(s, "$1 $2")
	s = person.ReplaceAllString(s, "@ $1")
	s = scheme.ReplaceAllString(s, ":// $1")
	// Before the dot: GitHub links "www." alone too.
	s = www.ReplaceAllString(s, "$1 .")
	s = path.ReplaceAllString(s, "$1 $2")
	s = link.ReplaceAllString(s, "] $1")
	s = markup.ReplaceAllString(s, "< $1")
	return breaking.ReplaceAllString(s, "$1 :")
}
