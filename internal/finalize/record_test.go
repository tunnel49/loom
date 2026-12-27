package finalize_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tunnel49/loom/internal/prtext"
)

// Scenario: An issue gets a record (spec step-result).
func TestIssueGetsRecord(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	g.texts = &prtext.Texts{Title: "counts are kept in one table", What: "Counts live in the table counts.", Why: "Two places kept counts, and they disagreed."}
	j := g.open(t, c, map[string]string{"STEP": "record", "ISSUE": "9", "ISSUE_TITLE": "Where counts are kept"})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	const branch = "record/9-where-counts-are-kept"
	if len(g.opened) != 1 || g.opened[0].Head != branch || g.opened[0].Base != "main" ||
		g.opened[0].Title != "docs: counts are kept in one table" || !strings.HasSuffix(g.opened[0].Body, "\n\nCloses tunnel49/loom-e2e#9\n") {
		t.Fatalf("opened %+v, want one from %s to main that closes issue 9", g.opened, branch)
	}
	if !strings.Contains(g.opened[0].Body, "Merging this pull request makes the decision") {
		t.Errorf("the description doesn't say that merging makes the decision:\n%s", g.opened[0].Body)
	}
	checkConventions(t, g.opened[0])
}

// Scenario: The repo's check of a record (spec step-result).
func TestCheckOfRecordWithLongTitle(t *testing.T) {
	const issue = "Count every word of a very long input without any readings at once now"
	if n := utf8.RuneCountInString(issue); n != 70 {
		t.Fatalf("the title is %d characters", n)
	}
	title := string([]rune("counts of every word of an input are kept in one single table")[:54])
	c := checkout(t)
	g := newGitHub(t, c)
	g.texts = &prtext.Texts{Title: title, What: defaultTexts.What, Why: defaultTexts.Why}
	if j := g.open(t, c, map[string]string{"STEP": "record", "ISSUE_TITLE": issue}); j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	p := g.opened[0]
	if p.Title != "docs: "+title || utf8.RuneCountInString(p.Title) != 60 {
		t.Errorf("title = %q, want docs: and the agent's 54 characters", p.Title)
	}
	checkConventions(t, p)
}

// The pull requests of the step implement keep their titles and descriptions (task 2.3).
func TestOtherStepsKeepTheirPullRequests(t *testing.T) {
	for step, want := range map[string]struct{ title, last string }{
		"implement": {"feat: count words", "\n\nCloses tunnel49/loom-e2e#7\n"},
	} {
		c := checkout(t)
		g := newGitHub(t, c)
		if j := g.open(t, c, map[string]string{"STEP": step}); j.code != 0 {
			t.Fatalf("%s: exit code %d:\n%s", step, j.code, j.log)
		}
		p := g.opened[0]
		if p.Title != want.title || !strings.HasSuffix(p.Body, want.last) || strings.Contains(p.Body, "makes the decision") {
			t.Errorf("%s: opened %+v, want the title %q and the last line of %q", step, p, want.title, want.last)
		}
	}
}
