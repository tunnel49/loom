// Package answers is what the agent of the step fix hands back: its report, and an answer for each open thread of the
// reviewers on the pull request it works on (spec fix-step). How finalize checks it and writes it in the threads is in
// internal/finalize.
package answers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// The two states of an answer.
const (
	Fixed  = "fixed"  // the fault is put right
	Person = "person" // a person has to decide: the finding is wrong, or asks for more than the approved change
)

// Schema is the JSON Schema of what the agent hands back.
const Schema = `{"type":"object","additionalProperties":false,"required":["report","answers"],"properties":{` +
	`"report":{"type":"string","description":"What you changed and why, and what you tested."},` +
	`"answers":{"type":"array","description":"One answer for each open thread of the reviewers you were told, by its ID.","items":{` +
	`"type":"object","additionalProperties":false,"required":["thread","state","words"],"properties":{` +
	`"thread":{"type":"integer","description":"The thread's ID, as you were told it."},` +
	`"state":{"enum":["fixed","person"],"description":"fixed: your change puts right what the thread says. person: a person has to decide, since you think the finding is wrong or it asks for something other than the approved change."},` +
	`"words":{"type":"string","minLength":1,"description":"What you did about it, or why a person has to decide."}}}}}}`

// Answer is the agent's answer to one thread.
type Answer struct {
	Thread int64  `json:"thread"` // the ID of the thread's first comment
	State  string `json:"state"`  // Fixed or Person
	Words  string `json:"words"`
}

// Form is what the agent hands back.
type Form struct {
	Report  string   `json:"report"`
	Answers []Answer `json:"answers"`
}

// Parse reads what an agent handed back, and refuses what isn't in Schema's form.
func Parse(data []byte) (Form, error) {
	var f struct {
		Report  *string   `json:"report"`
		Answers *[]Answer `json:"answers"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return Form{}, fmt.Errorf("the agent's answers aren't in the right form: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Form{}, errors.New("the agent's answers aren't in the right form: something follows them")
	}
	if f.Report == nil || f.Answers == nil {
		return Form{}, errors.New("the agent's answers aren't in the right form: the report or the list of answers is missing")
	}
	for i, a := range *f.Answers {
		switch {
		case a.State != Fixed && a.State != Person:
			return Form{}, fmt.Errorf("answer %d has the state %q, which is neither %s nor %s", i+1, a.State, Fixed, Person)
		case strings.TrimSpace(a.Words) == "":
			return Form{}, fmt.Errorf("answer %d says nothing", i+1)
		}
	}
	return Form{*f.Report, *f.Answers}, nil
}

// ParseAnswers reads a list of answers alone, as the act job hands it on.
func ParseAnswers(data []byte) ([]Answer, error) {
	var list []Answer
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("the agent's answers aren't in the right form: %w", err)
	}
	form, err := json.Marshal(struct {
		Report  string   `json:"report"`
		Answers []Answer `json:"answers"`
	}{"", append([]Answer{}, list...)})
	if err != nil {
		return nil, err
	}
	if _, err := Parse(form); err != nil {
		return nil, err
	}
	return list, nil
}
