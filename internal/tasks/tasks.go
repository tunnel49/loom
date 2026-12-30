// Package tasks is the result of a step that splits a Story into Tasks: what its agent hands back, how finalize checks it,
// and what the flow that files the Tasks reads of it.
package tasks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
)

// Schema is the JSON Schema of what the agent hands back.
const Schema = `{"type":"object","additionalProperties":false,"required":["cases","turned_down","tasks","unclear"],"properties":{` +
	`"cases":{"type":"array","items":{"type":"string","minLength":1}},"turned_down":{"type":"string"},` +
	`"tasks":{"type":"array","items":{"type":"object","additionalProperties":false,` +
	`"required":["title","gives","assumes","must_hold","done_when","change","after"],"properties":{` +
	`"title":{"type":"string","minLength":1},"gives":{"type":"string","minLength":1},` +
	`"assumes":{"type":"array","items":{"type":"string","minLength":1}},` +
	`"must_hold":{"type":"array","items":{"type":"string","minLength":1}},` +
	`"done_when":{"type":"array","items":{"type":"string","minLength":1}},` +
	`"change":{"type":"string","minLength":1},"after":{"type":"array","items":{"type":"string","minLength":1}}}}},` +
	`"unclear":{"type":"array","items":{"type":"object","additionalProperties":false,"required":["question","suggestion"],"properties":{` +
	`"question":{"type":"string","minLength":1},"suggestion":{"type":"string","minLength":1}}}}}}`

// Task is one change that the Story needs.
type Task struct {
	Title    string   `json:"title"`     // what is true once it is done
	Gives    string   `json:"gives"`     // what people get from it of what the Story is for
	Assumes  []string `json:"assumes"`   // what it takes as settled that the Story leaves open, and why
	MustHold []string `json:"must_hold"` // what has to be true of the result
	DoneWhen []string `json:"done_when"` // what someone can look at to see that it is done
	Change   string   `json:"change"`    // the name of its OpenSpec change
	After    []string `json:"after"`     // the changes that have to be done before it
}

// Unclear is something that the Story leaves open, with the option that the agent suggests.
type Unclear struct {
	Question   string `json:"question"`
	Suggestion string `json:"suggestion"`
}

// Result is what the agent hands back. Each list may be empty. TurnedDown is empty unless the Story is turned down, and then it
// is why, and Tasks and Unclear are empty. Cases may be empty only when the Story is turned down.
type Result struct {
	Cases      []string  `json:"cases"`
	TurnedDown string    `json:"turned_down"`
	Tasks      []Task    `json:"tasks"`
	Unclear    []Unclear `json:"unclear"`
}

// handedTask is a Task as the agent hands it back, where a part that is missing is nil.
type handedTask struct {
	Title    *string   `json:"title"`
	Gives    *string   `json:"gives"`
	Assumes  *[]string `json:"assumes"`
	MustHold *[]string `json:"must_hold"`
	DoneWhen *[]string `json:"done_when"`
	Change   *string   `json:"change"`
	After    *[]string `json:"after"`
}

// Parse reads what an agent handed back, and refuses what isn't in Schema's form or is wrong in what it says: a change
// that OpenSpec wouldn't take, two Tasks for one change, or a Task after itself or after one that comes later.
func Parse(data []byte) (Result, error) { //nolint:gocognit // older than the limit
	var handed struct {
		Cases      *[]string     `json:"cases"`
		TurnedDown *string       `json:"turned_down"`
		Tasks      *[]handedTask `json:"tasks"`
		Unclear    *[]Unclear    `json:"unclear"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&handed); err != nil {
		return Result{}, fmt.Errorf("the Tasks aren't in the right form: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Result{}, errors.New("the Tasks aren't in the right form: something follows them")
	}
	if handed.Cases == nil {
		return Result{}, errors.New("the Tasks aren't in the right form: there is no list cases")
	}
	if handed.TurnedDown == nil {
		return Result{}, errors.New("the Tasks aren't in the right form: there is no text turned_down")
	}
	if handed.Tasks == nil {
		return Result{}, errors.New("the Tasks aren't in the right form: there is no list tasks")
	}
	if handed.Unclear == nil {
		return Result{}, errors.New("the Tasks aren't in the right form: there is no list unclear")
	}
	blank := func(s string) bool { return strings.TrimSpace(s) == "" }
	r := Result{Cases: *handed.Cases, TurnedDown: *handed.TurnedDown, Tasks: []Task{}, Unclear: *handed.Unclear}
	if blank(r.TurnedDown) {
		r.TurnedDown = ""
	}
	for i, c := range r.Cases {
		if blank(c) {
			return Result{}, fmt.Errorf("case %d is empty", i+1)
		}
	}
	switch {
	case r.TurnedDown == "" && len(r.Cases) == 0:
		return Result{}, errors.New("the Story has neither a case nor a reason for turning it down")
	case r.TurnedDown != "" && (len(*handed.Tasks) > 0 || len(r.Unclear) > 0):
		return Result{}, errors.New("the Story is turned down, and yet there is a Task or something unclear")
	}
	for i, h := range *handed.Tasks {
		n := i + 1
		for name, missing := range map[string]bool{"title": h.Title == nil, "gives": h.Gives == nil, "assumes": h.Assumes == nil, "must_hold": h.MustHold == nil,
			"done_when": h.DoneWhen == nil, "change": h.Change == nil, "after": h.After == nil} {
			if missing {
				return Result{}, fmt.Errorf("Task %d lacks %s", n, name)
			}
		}
		t := Task{*h.Title, *h.Gives, *h.Assumes, *h.MustHold, *h.DoneWhen, *h.Change, *h.After}
		if blank(t.Title) || blank(t.Gives) {
			return Result{}, fmt.Errorf("Task %d lacks its title or what it gives", n)
		}
		for _, list := range [][]string{t.Assumes, t.MustHold, t.DoneWhen} {
			if slices.ContainsFunc(list, blank) {
				return Result{}, fmt.Errorf("Task %d has an empty line in a list", n)
			}
		}
		if !definition.ChangeName.MatchString(t.Change) || t.Change == "archive" {
			return Result{}, fmt.Errorf("Task %d names the change %q, which OpenSpec wouldn't take as a name", n, t.Change)
		}
		for _, earlier := range r.Tasks {
			if earlier.Change == t.Change {
				return Result{}, fmt.Errorf("Task %d names the change %s, which an earlier Task has", n, t.Change)
			}
		}
		for _, a := range t.After {
			if !definition.ChangeName.MatchString(a) || a == "archive" {
				return Result{}, fmt.Errorf("Task %d comes after %q, which is no change's name", n, a)
			}
			if a == t.Change || slices.ContainsFunc((*handed.Tasks)[i:], func(later handedTask) bool {
				return later.Change != nil && *later.Change == a
			}) {
				return Result{}, fmt.Errorf("Task %d (%s) comes after %s, which isn't before it in the list", n, t.Change, a)
			}
		}
		r.Tasks = append(r.Tasks, t)
	}
	for i, q := range r.Unclear {
		switch {
		case blank(q.Question):
			return Result{}, fmt.Errorf("unclear %d is an empty question", i+1)
		case blank(q.Suggestion):
			return Result{}, fmt.Errorf("unclear %d has no suggestion", i+1)
		}
	}
	return r, nil
}

// Empty says whether there is nothing in either list.
func (r Result) Empty() bool { return len(r.Tasks)+len(r.Unclear) == 0 }

// IsTurnedDown says whether the Story is turned down.
func (r Result) IsTurnedDown() bool { return r.TurnedDown != "" }

// HandOn gives tasks.json's content for r: the same object, with lists that are empty left as lists.
func HandOn(r Result) ([]byte, error) {
	if r.Cases == nil {
		r.Cases = []string{}
	}
	if r.Tasks == nil {
		r.Tasks = []Task{}
	}
	if r.Unclear == nil {
		r.Unclear = []Unclear{}
	}
	tasks := make([]Task, len(r.Tasks))
	for i, t := range r.Tasks {
		tasks[i] = t
		if t.Assumes == nil {
			tasks[i].Assumes = []string{}
		}
		if t.MustHold == nil {
			tasks[i].MustHold = []string{}
		}
		if t.DoneWhen == nil {
			tasks[i].DoneWhen = []string{}
		}
		if t.After == nil {
			tasks[i].After = []string{}
		}
	}
	r.Tasks = tasks
	data, err := json.Marshal(r)
	return append(data, '\n'), err
}

// Text gives the result in words, as the run page shows it.
func Text(r Result) string {
	var parts []string
	if len(r.Cases) > 0 {
		s := "Cases:"
		for _, c := range r.Cases {
			s += "\n- " + c
		}
		parts = append(parts, s)
	}
	if r.IsTurnedDown() {
		parts = append(parts, "The Story is turned down: "+r.TurnedDown)
		return "The Story is turned down, and no Task is filed.\n\n" + strings.Join(parts, "\n\n")
	}
	if r.Empty() {
		parts = append(parts, "There is nothing to file: no Task, and nothing unclear.")
		return strings.Join(parts, "\n\n")
	}
	if len(r.Tasks) > 0 {
		s := "Tasks:"
		for _, t := range r.Tasks {
			s += fmt.Sprintf("\n- %s (change %s)", t.Title, t.Change)
			if len(t.After) > 0 {
				s += ", after " + strings.Join(t.After, ", ")
			}
		}
		parts = append(parts, s)
	}
	if len(r.Unclear) > 0 {
		s := "Unclear:"
		for _, q := range r.Unclear {
			s += fmt.Sprintf("\n- %s (suggested: %s)", q.Question, q.Suggestion)
		}
		parts = append(parts, s)
	}
	return "The Tasks of the Story.\n\n" + strings.Join(parts, "\n\n")
}
