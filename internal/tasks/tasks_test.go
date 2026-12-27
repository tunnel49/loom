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
		"right":                    {`{"cases":["C"],"turned_down":"","tasks":[` + one + `],"unclear":[{"question":"Q?","suggestion":"S."}]}`, ""},
		"empty":                    {`{"cases":["C"],"turned_down":"","tasks":[],"unclear":[]}`, ""},
		"no tasks":                 {`{"cases":["C"],"turned_down":"","unclear":[]}`, "no list tasks"},
		"a trailing value":         {`{"cases":["C"],"turned_down":"","tasks":[],"unclear":[]} {}`, "something follows"},
		"a Task without gives":     {`{"cases":["C"],"turned_down":"","tasks":[{"title":"T","assumes":[],"must_hold":[],"done_when":[],"change":"a","after":[]}],"unclear":[]}`, "lacks gives"},
		"a Task without assumes":   {`{"cases":["C"],"turned_down":"","tasks":[{"title":"T","gives":"G","must_hold":[],"done_when":[],"change":"a","after":[]}],"unclear":[]}`, "lacks assumes"},
		"an empty assumes":         {strings.Replace(`{"cases":["C"],"turned_down":"","tasks":[`+one+`],"unclear":[]}`, `"assumes":["A"]`, `"assumes":[]`, 1), ""},
		"an empty text in assumes": {strings.Replace(`{"cases":["C"],"turned_down":"","tasks":[`+one+`],"unclear":[]}`, `"assumes":["A"]`, `"assumes":[" "]`, 1), "empty line"},
		"blank title":              {strings.Replace(`{"cases":["C"],"turned_down":"","tasks":[`+one+`],"unclear":[]}`, "Words are counted", " ", 1), "lacks its title"},
		"upper case change":        {strings.Replace(`{"cases":["C"],"turned_down":"","tasks":[`+one+`],"unclear":[]}`, "count-words", "Count", 1), "OpenSpec wouldn't take"},
		"archive":                  {strings.Replace(`{"cases":["C"],"turned_down":"","tasks":[`+one+`],"unclear":[]}`, "count-words", "archive", 1), "OpenSpec wouldn't take"},
		"after is no name":         {strings.Replace(`{"cases":["C"],"turned_down":"","tasks":[`+one+`],"unclear":[]}`, `"after":[]`, `"after":["X y"]`, 1), "no change's name"},
		"after a later one":        {`{"cases":["C"],"turned_down":"","tasks":[` + strings.Replace(one, `"after":[]`, `"after":["b"]`, 1) + `,` + strings.Replace(one, "count-words", "b", 1) + `],"unclear":[]}`, "isn't before it"},
		"after an unknown":         {strings.Replace(`{"cases":["C"],"turned_down":"","tasks":[`+one+`],"unclear":[]}`, `"after":[]`, `"after":["from-a-sub-issue"]`, 1), ""},
		"same change twice":        {`{"cases":["C"],"turned_down":"","tasks":[` + one + `,` + one + `],"unclear":[]}`, "earlier Task has"},
		"turned down, no case":     {`{"cases":[],"turned_down":"No case.","tasks":[],"unclear":[]}`, ""},
		"neither":                  {`{"cases":[],"turned_down":" ","tasks":[],"unclear":[]}`, "neither a case nor a reason"},
		"turned down with a Task":  {`{"cases":[],"turned_down":"No.","tasks":[` + one + `],"unclear":[]}`, "turned down"},
		"an empty case":            {`{"cases":[""],"turned_down":"","tasks":[],"unclear":[]}`, "case 1 is empty"},
		"no suggestion":            {`{"cases":["C"],"turned_down":"","tasks":[],"unclear":[{"question":"Q?","suggestion":""}]}`, "no suggestion"},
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
	r, err := tasks.Parse([]byte(`{"cases":["C"],"turned_down":"","tasks":[` + one + `],"unclear":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	data, err := tasks.HandOn(r)
	if err != nil || !json.Valid(data) || strings.Contains(string(data), "null") {
		t.Errorf("HandOn = %q, %v", data, err)
	}
	empty, _ := tasks.HandOn(tasks.Result{})
	if string(empty) != `{"cases":[],"turned_down":"","tasks":[],"unclear":[]}`+"\n" {
		t.Errorf("empty = %q", empty)
	}
}
