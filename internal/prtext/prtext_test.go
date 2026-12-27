package prtext_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/prtext"
)

func TestParse(t *testing.T) {
	f, err := prtext.Parse([]byte(`{"report":"r","pull_request":{"title":"t","what":"w","why":"y"}}`))
	if err != nil || f.Report != "r" || f.Texts == nil || *f.Texts != (prtext.Texts{Title: "t", What: "w", Why: "y"}) {
		t.Errorf("Parse = %+v, %v", f, err)
	}
	if f, err := prtext.Parse([]byte(`{"report":"r"}`)); err != nil || f.Texts != nil {
		t.Errorf("Parse of a report alone = %+v, %v", f, err)
	}
	for _, bad := range []string{`{}`, `{"report":"r","x":1}`, `{"report":"r"} {}`, `[]`, `{"report":"r","pull_request":{"how":"x"}}`} {
		if _, err := prtext.Parse([]byte(bad)); err == nil {
			t.Errorf("Parse(%s) was accepted", bad)
		}
	}
}

func TestPrepare(t *testing.T) {
	r, err := prtext.Prepare(prtext.Texts{Title: "Words in a file\nare counted.", What: "W\n\nx", Why: "y"})
	if err != nil || r.Title != "docs: words in a file are counted" || r.What != "W x" || r.Why != "y" {
		t.Errorf("Prepare = %+v, %v", r, err)
	}
	long := strings.Repeat("é", 55)
	if _, err := prtext.Prepare(prtext.Texts{Title: long, What: "w", Why: "y"}); err == nil || !strings.Contains(err.Error(), "55 characters") {
		t.Errorf("a title of 55 characters: %v", err)
	}
}

// A text that begins with code keeps it as code: a backslash there would pair the other backticks one off.
func TestPlainKeepsCodeAtTheBeginning(t *testing.T) {
	const text = "`propose` and `record` say what changes."
	if got := prtext.Plain(text); got != text {
		t.Errorf("Plain(%q) = %q, want it unchanged", text, got)
	}
}
