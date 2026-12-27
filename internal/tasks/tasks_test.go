package tasks_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/tasks"
)

const one = `{"title":"Words are counted","gives":"G","assumes":["A"],"must_hold":["M"],"done_when":["D"],"change":"count-words","after":[]}`

// Scenario: Tasks in the wrong form (spec step-result), for the form itself.
func TestParse(t *testing.T) {
	for name, c := range map[string]struct{ in, err string }{
		"right":                    {`{"tasks":[` + one + `],"unclear":[{"question":"Q?","suggestion":"S."}]}`, ""},
		"empty":                    {`{"tasks":[],"unclear":[]}`, ""},
		"no tasks":                 {`{"unclear":[]}`, "no list tasks"},
		"a trailing value":         {`{"tasks":[],"unclear":[]} {}`, "something follows"},
		"a Task without gives":     {`{"tasks":[{"title":"T","assumes":[],"must_hold":[],"done_when":[],"change":"a","after":[]}],"unclear":[]}`, "lacks gives"},
		"a Task without assumes":   {`{"tasks":[{"title":"T","gives":"G","must_hold":[],"done_when":[],"change":"a","after":[]}],"unclear":[]}`, "lacks assumes"},
		"an empty assumes":         {strings.Replace(`{"tasks":[`+one+`],"unclear":[]}`, `"assumes":["A"]`, `"assumes":[]`, 1), ""},
		"an empty text in assumes": {strings.Replace(`{"tasks":[`+one+`],"unclear":[]}`, `"assumes":["A"]`, `"assumes":[" "]`, 1), "empty line"},
		"blank title":              {strings.Replace(`{"tasks":[`+one+`],"unclear":[]}`, "Words are counted", " ", 1), "lacks its title"},
		"upper case change":        {strings.Replace(`{"tasks":[`+one+`],"unclear":[]}`, "count-words", "Count", 1), "OpenSpec wouldn't take"},
		"archive":                  {strings.Replace(`{"tasks":[`+one+`],"unclear":[]}`, "count-words", "archive", 1), "OpenSpec wouldn't take"},
		"after is no name":         {strings.Replace(`{"tasks":[`+one+`],"unclear":[]}`, `"after":[]`, `"after":["X y"]`, 1), "no change's name"},
		"after a later one":        {`{"tasks":[` + strings.Replace(one, `"after":[]`, `"after":["b"]`, 1) + `,` + strings.Replace(one, "count-words", "b", 1) + `],"unclear":[]}`, "isn't before it"},
		"after an unknown":         {strings.Replace(`{"tasks":[`+one+`],"unclear":[]}`, `"after":[]`, `"after":["from-a-sub-issue"]`, 1), ""},
		"same change twice":        {`{"tasks":[` + one + `,` + one + `],"unclear":[]}`, "earlier Task has"},
		"no suggestion":            {`{"tasks":[],"unclear":[{"question":"Q?","suggestion":""}]}`, "no suggestion"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := tasks.Parse([]byte(c.in))
			if c.err == "" && err != nil || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
				t.Errorf("error = %v, want %q", err, c.err)
			}
		})
	}
}

func TestHandOnKeepsListsAsLists(t *testing.T) {
	r, err := tasks.Parse([]byte(`{"tasks":[` + one + `],"unclear":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	data, err := tasks.HandOn(r)
	if err != nil || !json.Valid(data) || strings.Contains(string(data), "null") {
		t.Errorf("HandOn = %q, %v", data, err)
	}
	empty, _ := tasks.HandOn(tasks.Result{})
	if string(empty) != `{"tasks":[],"unclear":[]}`+"\n" {
		t.Errorf("empty = %q", empty)
	}
}
