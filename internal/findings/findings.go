// Package findings is the result of a step that reviews: what its agent hands back, how finalize checks it, and
// what a later workflow is told of it.
package findings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Schema is the JSON Schema of what the agent hands back.
const Schema = `{"type":"object","additionalProperties":false,"required":["findings"],"properties":{"findings":{"type":"array",` +
	`"items":{"type":"object","additionalProperties":false,"required":["weight","place","problem"],"properties":{` +
	`"weight":{"enum":["block","soon","note"]},"place":{"type":"string","minLength":1},"problem":{"type":"string","minLength":1}}}}}}`

// Finding is one problem that a review found.
type Finding struct {
	Weight  string `json:"weight"`  // block, soon or note
	Place   string `json:"place"`   // the file and line
	Problem string `json:"problem"` // what goes wrong, and when
}

// Count is how many findings there are of each weight.
type Count struct {
	Block int `json:"block"`
	Soon  int `json:"soon"`
	Note  int `json:"note"`
}

// Parse reads what an agent handed back, and refuses what isn't in Schema's form.
func Parse(data []byte) ([]Finding, error) {
	var handed struct {
		Findings *[]Finding `json:"findings"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&handed); err != nil {
		return nil, fmt.Errorf("the findings aren't in the right form: %w", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("the findings aren't in the right form: something follows them")
	}
	if handed.Findings == nil {
		return nil, errors.New("the findings aren't in the right form: there is no list of them")
	}
	for i, f := range *handed.Findings {
		switch {
		case f.Weight != "block" && f.Weight != "soon" && f.Weight != "note":
			return nil, fmt.Errorf("finding %d has the weight %q, which is none of block, soon and note", i+1, f.Weight)
		case strings.TrimSpace(f.Place) == "":
			return nil, fmt.Errorf("finding %d has no place", i+1)
		case strings.TrimSpace(f.Problem) == "":
			return nil, fmt.Errorf("finding %d doesn't say what goes wrong", i+1)
		}
	}
	return *handed.Findings, nil
}

// CountOf counts found by weight.
func CountOf(found []Finding) Count {
	var c Count
	for _, f := range found {
		switch f.Weight {
		case "block":
			c.Block++
		case "soon":
			c.Soon++
		case "note":
			c.Note++
		}
	}
	return c
}
