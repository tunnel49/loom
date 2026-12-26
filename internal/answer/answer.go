// Package answer is the result of a step that answers a discussion: what its agent hands back, how finalize checks it,
// and what a later workflow is told of it.
package answer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Schema is the JSON Schema of what the agent hands back.
const Schema = `{"type":"object","additionalProperties":false,"required":["replies","understood","questions","open"],"properties":{` +
	`"replies":{"type":"array","items":{"type":"object","additionalProperties":false,"required":["asked","reply"],"properties":{` +
	`"asked":{"type":"string","minLength":1},"reply":{"type":"string","minLength":1}}}},` +
	`"understood":{"type":"array","items":{"type":"string","minLength":1}},` +
	`"questions":{"type":"array","items":{"type":"object","additionalProperties":false,"required":["question","suggestion"],"properties":{` +
	`"question":{"type":"string","minLength":1},"suggestion":{"type":"string","minLength":1}}}},` +
	`"open":{"type":"array","items":{"type":"string","minLength":1}}}}`

// Reply is the reply to one thing that somebody asked.
type Reply struct {
	Asked string `json:"asked"` // what was asked, in a few words
	Reply string `json:"reply"`
}

// Question is something that a person has to tell or decide, with the option the agent suggests.
type Question struct {
	Question   string `json:"question"`
	Suggestion string `json:"suggestion"`
}

// Answer is what the agent hands back. Each list may be empty.
type Answer struct {
	Replies    []Reply    `json:"replies"`
	Understood []string   `json:"understood"`
	Questions  []Question `json:"questions"`
	Open       []string   `json:"open"`
}

// Needed says whether anything needs an answer: whether one of the four lists holds something.
func (a Answer) Needed() bool {
	return len(a.Replies)+len(a.Understood)+len(a.Questions)+len(a.Open) > 0
}

// Parse reads what an agent handed back, and refuses what isn't in Schema's form.
func Parse(data []byte) (Answer, error) {
	var handed struct {
		Replies    *[]Reply    `json:"replies"`
		Understood *[]string   `json:"understood"`
		Questions  *[]Question `json:"questions"`
		Open       *[]string   `json:"open"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&handed); err != nil {
		return Answer{}, fmt.Errorf("the answer isn't in the right form: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Answer{}, errors.New("the answer isn't in the right form: something follows it")
	}
	for name, missing := range map[string]bool{"replies": handed.Replies == nil, "understood": handed.Understood == nil,
		"questions": handed.Questions == nil, "open": handed.Open == nil} {
		if missing {
			return Answer{}, fmt.Errorf("the answer isn't in the right form: there is no list %s", name)
		}
	}
	blank := func(s string) bool { return strings.TrimSpace(s) == "" }
	for i, r := range *handed.Replies {
		if blank(r.Asked) || blank(r.Reply) {
			return Answer{}, fmt.Errorf("reply %d lacks what was asked or the reply", i+1)
		}
	}
	for i, u := range *handed.Understood {
		if blank(u) {
			return Answer{}, fmt.Errorf("understood %d is empty", i+1)
		}
	}
	for i, q := range *handed.Questions {
		switch {
		case blank(q.Question):
			return Answer{}, fmt.Errorf("question %d is empty", i+1)
		case blank(q.Suggestion):
			return Answer{}, fmt.Errorf("question %d has no suggestion", i+1)
		}
	}
	for i, o := range *handed.Open {
		if blank(o) {
			return Answer{}, fmt.Errorf("open %d is empty", i+1)
		}
	}
	return Answer{*handed.Replies, *handed.Understood, *handed.Questions, *handed.Open}, nil
}

// Handed is what finalize leaves for a later workflow, as answer.json: the answer, whether anything needed one, and
// the address of the newest comment that the agent was given, empty when it was given none.
type Handed struct {
	Answer
	Needed bool   `json:"needed"`
	ReadTo string `json:"read_to"`
}

// HandOn gives answer.json's content for a, read up to the comment at readTo.
func HandOn(a Answer, readTo string) ([]byte, error) {
	// Lists that are empty stay lists: a later workflow reads [], not null.
	if a.Replies == nil {
		a.Replies = []Reply{}
	}
	if a.Understood == nil {
		a.Understood = []string{}
	}
	if a.Questions == nil {
		a.Questions = []Question{}
	}
	if a.Open == nil {
		a.Open = []string{}
	}
	data, err := json.Marshal(Handed{a, a.Needed(), readTo})
	return append(data, '\n'), err
}

// Text gives the answer in words, as the run page shows it.
func Text(a Answer) string {
	if !a.Needed() {
		return "Nothing needs an answer."
	}
	var parts []string
	if len(a.Replies) > 0 {
		s := "Replies:"
		for _, r := range a.Replies {
			s += fmt.Sprintf("\n- %s: %s", r.Asked, r.Reply)
		}
		parts = append(parts, s)
	}
	if len(a.Understood) > 0 {
		s := "Understood:"
		for _, u := range a.Understood {
			s += "\n- " + u
		}
		parts = append(parts, s)
	}
	if len(a.Questions) > 0 {
		s := "Questions:"
		for _, q := range a.Questions {
			s += fmt.Sprintf("\n- %s (suggested: %s)", q.Question, q.Suggestion)
		}
		parts = append(parts, s)
	}
	if len(a.Open) > 0 {
		s := "Open:"
		for _, o := range a.Open {
			s += "\n- " + o
		}
		parts = append(parts, s)
	}
	return "The answer to the discussion.\n\n" + strings.Join(parts, "\n\n")
}
