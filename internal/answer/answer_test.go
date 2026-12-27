package answer_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/answer"
)

// Scenario: A question without a suggestion (spec discuss-step): the form refuses it, and Claude Code, given Schema, tells the
// agent so; the schema holds what Parse holds.
func TestSchemaHoldsTheForm(t *testing.T) {
	var schema struct {
		Required   []string
		Properties map[string]struct {
			Items struct {
				Required   []string
				Properties map[string]struct{ MinLength int }
			}
		}
	}
	if err := json.Unmarshal([]byte(answer.Schema), &schema); err != nil {
		t.Fatal(err)
	}
	if len(schema.Required) != 4 || len(schema.Properties) != 4 {
		t.Errorf("schema requires %v of %d lists", schema.Required, len(schema.Properties))
	}
	if got := schema.Properties["questions"].Items.Required; strings.Join(got, ",") != "question,suggestion" {
		t.Errorf("a question requires %v", got)
	}
}

func TestParse(t *testing.T) {
	a, err := answer.Parse([]byte(`{"replies":[],"understood":[],"questions":[],"open":[]}`))
	if err != nil || a.Needed() {
		t.Errorf("%+v, %v; want an answer that nothing needs", a, err)
	}
	for name, bad := range map[string]string{
		"trailing":   `{"replies":[],"understood":[],"questions":[],"open":[]} {}`,
		"null list":  `{"replies":null,"understood":[],"questions":[],"open":[]}`,
		"blank open": `{"replies":[],"understood":[],"questions":[],"open":["\n"]}`,
		"no reply":   `{"replies":[{"asked":"A?"}],"understood":[],"questions":[],"open":[]}`,
	} {
		if _, err := answer.Parse([]byte(bad)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
