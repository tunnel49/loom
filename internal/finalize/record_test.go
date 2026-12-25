package finalize_test

import (
	"strings"
	"testing"
	"unicode/utf8"
)

// Scenario: An issue gets a record (spec step-result).
func TestIssueGetsRecord(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	j := g.open(t, c, map[string]string{"STEP": "record", "ISSUE": "9", "ISSUE_TITLE": "Where counts are kept"})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	const branch = "record/9-where-counts-are-kept"
	if len(g.opened) != 1 || g.opened[0].Head != branch || g.opened[0].Base != "main" ||
		g.opened[0].Title != "docs: record where counts are kept" || !strings.HasSuffix(g.opened[0].Body, "\n\nCloses tunnel49/loom-e2e#9\n") {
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
	c := checkout(t)
	g := newGitHub(t, c)
	if j := g.open(t, c, map[string]string{"STEP": "record", "ISSUE_TITLE": issue}); j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	p := g.opened[0]
	if !strings.HasPrefix(p.Title, "docs: record ") || !strings.HasSuffix(p.Title, "…") || utf8.RuneCountInString(p.Title) > 60 {
		t.Errorf("title = %q, want one that starts docs: record, ends in … and has at most 60 characters", p.Title)
	}
	checkConventions(t, p)
}

// The pull requests of the steps implement and propose keep their titles and descriptions (task 2.3).
func TestOtherStepsKeepTheirPullRequests(t *testing.T) {
	for step, want := range map[string]struct{ title, last string }{
		"implement": {"feat: count words", "\n\nCloses tunnel49/loom-e2e#7\n"},
		"propose":   {"docs: propose count words", "\n\nRefs tunnel49/loom-e2e#7\n"},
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
