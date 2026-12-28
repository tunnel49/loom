package finalize_test

import (
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"

	"github.com/tunnel49/loom/internal/finalize"
	"github.com/tunnel49/loom/internal/prtext"
)

// defaultTexts are what the agent of a propose or a record hands back, where a test says nothing else.
var defaultTexts = prtext.Texts{
	Title: "words in a file are counted",
	What:  "A new command says how many words a file has. An empty file has none.",
	Why:   "Writers have to open an editor to see how long a text is.",
}

// keepTexts leaves the texts of a propose or a record, as the first run does, in the RUNNER_TEMP of env, which it makes
// if there is none, unless the first run's file is there already.
func (g *gitHub) keepTexts(t *testing.T, env map[string]string) {
	t.Helper()
	if env["STEP"] != "propose" && env["STEP"] != "record" {
		return
	}
	if env["RUNNER_TEMP"] == "" {
		env["RUNNER_TEMP"] = t.TempDir()
	}
	path := filepath.Join(env["RUNNER_TEMP"], finalize.TextsFile)
	if _, err := os.Stat(path); err == nil {
		return
	}
	texts := defaultTexts
	if g.texts != nil {
		texts = *g.texts
	}
	data, err := json.Marshal(texts)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// after is the part of a description from its heading on.
func after(body, heading string) string {
	_, rest, _ := strings.Cut(body, heading)
	return rest
}

// Scenario: A design's What and Why (spec step-result).
func TestDesignsWhatAndWhy(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	write(t, c, map[string]string{"openspec/changes/count-words/proposal.md": "## Why\n", "openspec/changes/count-words/design.md": "A design.\n"})
	if j := g.open(t, c, map[string]string{"STEP": "propose"}); j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	want := "Listen to the design: " + designPage + " (the page comes a few minutes after this pull request).\n\n## What\n" + defaultTexts.What + "\n\n" +
		"## Why\n" + defaultTexts.Why + "\n\n[tunnel49/loom-e2e#7](" + g.url + "/tunnel49/loom-e2e/issues/7) is the Task. " +
		"Merging this pull request approves the change to be built. The Task stays open until the pull request that builds the change is merged.\n\n## How\n"
	if body := g.opened[0].Body; !strings.HasPrefix(body, want) || !strings.HasSuffix(body, "\n\nRefs tunnel49/loom-e2e#7\n") {
		t.Errorf("the description is\n%s\nwant it to begin\n%s", body, want)
	}
	checkConventions(t, g.opened[0])
}

// Scenario: A record's What and Why (spec step-result).
func TestRecordsWhatAndWhy(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	if j := g.open(t, c, map[string]string{"STEP": "record", "ISSUE": "9"}); j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	want := "## What\n" + defaultTexts.What + "\n\n## Why\n" + defaultTexts.Why + "\n\n[tunnel49/loom-e2e#9](" + g.url +
		"/tunnel49/loom-e2e/issues/9) is the issue that settles this. Merging this pull request makes the decision.\n\n## How\n"
	if body := g.opened[0].Body; !strings.HasPrefix(body, want) || !strings.HasSuffix(body, "\n\nCloses tunnel49/loom-e2e#9\n") {
		t.Errorf("the description is\n%s\nwant it to begin\n%s", body, want)
	}
	checkConventions(t, g.opened[0])
}

// Scenario: A title written as a sentence (spec step-result), and titles whose first word keeps its capitals.
func TestTitleWrittenAsSentence(t *testing.T) {
	for given, want := range map[string]string{
		"Words in a file are counted.":      "docs: words in a file are counted",
		"GitHub reads the counts":           "docs: GitHub reads the counts",
		"E2E tests count the words":         "docs: E2E tests count the words",
		"HTTP requests are counted":         "docs: HTTP requests are counted",
		"  Words in\n a file are counted. ": "docs: words in a file are counted",
	} {
		for _, step := range []string{"propose", "record"} {
			c := checkout(t)
			g := newGitHub(t, c)
			g.texts = &prtext.Texts{Title: given, What: defaultTexts.What, Why: defaultTexts.Why}
			if j := g.open(t, c, map[string]string{"STEP": step}); j.code != 0 {
				t.Fatalf("%s: exit code %d:\n%s", step, j.code, j.log)
			}
			if got := g.opened[0].Title; got != want {
				t.Errorf("%s: the title %q became %q, want %q", step, given, got, want)
			}
			checkConventions(t, g.opened[0])
		}
	}
}

// Scenario: A text of several lines (spec step-result).
func TestTextOfSeveralLines(t *testing.T) {
	what := "A command counts words.\n\nIt reads a file.\n## Why\n---\nBREAKING CHANGE: all of it"
	for _, step := range []string{"propose", "record"} {
		c := checkout(t)
		g := newGitHub(t, c)
		g.texts = &prtext.Texts{Title: defaultTexts.Title, What: what, Why: "Because.\n\n- one\n---\nCloses it"}
		if j := g.open(t, c, map[string]string{"STEP": step}); j.code != 0 {
			t.Fatalf("%s: exit code %d:\n%s", step, j.code, j.log)
		}
		body := g.opened[0].Body
		section, _, _ := strings.Cut(strings.TrimPrefix(body, "## What\n"), "\n\n")
		if want := "A command counts words. It reads a file. ## Why --- BREAKING CHANGE : all of it"; section != want {
			t.Errorf("%s: the What is %q, want one paragraph %q", step, section, want)
		}
		for line := range strings.Lines(body) {
			if strings.TrimRight(line, "\n") == "---" {
				t.Errorf("%s: a line of the description is ---:\n%s", step, body)
			}
		}
		paragraphs := strings.Split(strings.TrimSpace(body), "\n\n")
		last := paragraphs[len(paragraphs)-1]
		if strings.Count(last, "\n") != 0 || !strings.Contains(last, " tunnel49/loom-e2e#") || strings.Count(body, "\n## ")+1 != 4 {
			t.Errorf("%s: the last paragraph is %q, want the footer alone, under four headings:\n%s", step, last, body)
		}
		checkConventions(t, g.opened[0])
	}
}

// Scenario: A title that is too long (spec step-result).
func TestTitleTooLong(t *testing.T) {
	title := strings.Repeat("a", 55)
	j := proposedWith(t, map[string]string{"openspec/changes/count-words/proposal.md": "x\n"}, texts(t, title, "What.", "Why."))
	got := j.onRunPage(t, "error")
	if j.code == 0 || j.outputs != "" || !strings.Contains(got, "55 characters long") || !strings.Contains(got, "54 characters are the most") {
		t.Errorf("exit code %d, run page %q, outputs %q; want a failure that says how long the title is and the limit", j.code, got, j.outputs)
	}
	// The second run says no too, and pushes nothing.
	c := checkout(t)
	g := newGitHub(t, c)
	g.texts = &prtext.Texts{Title: title, What: "What.", Why: "Why."}
	if second := g.open(t, c, map[string]string{"STEP": "record"}); second.code == 0 || len(g.opened) != 0 ||
		strings.TrimSpace(string(git(t, g.repo, "branch", "--list", "record/*"))) != "" {
		t.Errorf("second run: exit code %d, opened %v, log:\n%s", second.code, g.opened, second.log)
	}
	// 54 characters are right.
	if j := proposedWith(t, map[string]string{"openspec/changes/count-words/proposal.md": "x\n"}, texts(t, title[1:], "What.", "Why.")); j.code != 0 {
		t.Errorf("exit code %d for a title of 54 characters:\n%s", j.code, j.log)
	}
}

// texts gives the three texts as the act job hands them on.
func texts(t *testing.T, title, what, why string) []byte {
	t.Helper()
	data, err := json.Marshal(prtext.Texts{Title: title, What: what, Why: why})
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// Scenario: A title that names an issue or a person (spec step-result), also with a character that nobody sees between the
// sign and the number.
func TestTitleNamesAnIssueOrAPerson(t *testing.T) {
	for _, title := range []string{
		"counting fixes #1", "counting closes gh-1", "counting is what @octocat wants", "counting closes GH-1", "counting fixes tunnel49/loom#1",
		"counting is in https://github.com/o/r/issues/1", "counting is in www.example.com", "counting is in tunnel49/loom/issues/1",
		"counting fixes #\u200b1", "counting closes gh\u200b-1", "counting is what @\u2060octocat wants", "counting fixes \u00ad#\u200d1",
	} {
		j := proposedWith(t, map[string]string{"openspec/changes/count-words/proposal.md": "x\n"}, texts(t, title, "What.", "Why."))
		got := j.onRunPage(t, "error")
		if j.code == 0 || j.outputs != "" || !strings.Contains(got, "names an issue, a pull request, a person or an address") {
			t.Errorf("%q: exit code %d, run page %q, outputs %q; want a failure that says what the title names", title, j.code, got, j.outputs)
		}
		c := checkout(t)
		g := newGitHub(t, c)
		g.texts = &prtext.Texts{Title: title, What: "What.", Why: "Why."}
		if second := g.open(t, c, map[string]string{"STEP": "propose"}); second.code == 0 || len(g.opened) != 0 {
			t.Errorf("%q: the second run: exit code %d, opened %v", title, second.code, g.opened)
		}
	}
}

// Scenario: A title that keeps ci from starting (spec step-result).
func TestTitleKeepsCIFromStarting(t *testing.T) {
	for _, title := range []string{"counting takes [skip ci]", "counting takes [No CI]", "counting takes [ci\u200b skip]"} {
		j := proposedWith(t, map[string]string{"openspec/changes/count-words/proposal.md": "x\n"}, texts(t, title, "What.", "Why."))
		if got := j.onRunPage(t, "error"); j.code == 0 || j.outputs != "" || !strings.Contains(got, "keep ci from starting") {
			t.Errorf("%q: exit code %d, run page %q, outputs %q; want a failure that says what the title does", title, j.code, got, j.outputs)
		}
	}
}

// Scenario: No text for the pull request (spec step-result).
func TestNoTextForThePullRequest(t *testing.T) {
	change := map[string]string{"openspec/changes/count-words/proposal.md": "x\n"}
	for name, c := range map[string]struct {
		given   []byte
		missing string
	}{
		"no title":      {texts(t, "", "What.", "Why."), "no title for the pull request"},
		"no What":       {texts(t, "a title", "", "Why."), "no What for the pull request"},
		"no Why":        {texts(t, "a title", "What.", ""), "no Why for the pull request"},
		"a blank What":  {texts(t, "a title", " \n\t ", "Why."), "no What for"},
		"a title of .":  {texts(t, " . ", "What.", "Why."), "no title for"},
		"all of them":   {texts(t, "", "", ""), "no title, no What, no Why for the pull request"},
		"no texts":      {nil, "no title, What and Why for the pull request"},
		"absent fields": {[]byte(`{"title":"a title"}`), "no What, no Why for the pull request"},
	} {
		t.Run(name, func(t *testing.T) {
			j := proposedWith(t, change, c.given)
			got := j.onRunPage(t, "error")
			if j.code == 0 || j.outputs != "" || !strings.Contains(got, c.missing) {
				t.Errorf("exit code %d, run page %q, outputs %q; want a failure that says %q", j.code, got, j.outputs, c.missing)
			}
		})
	}
	// With nothing handed on to the second run, it opens nothing.
	c := checkout(t)
	g := newGitHub(t, c)
	temp := t.TempDir()
	write(t, c, map[string]string{"internal/run/a_test.go": "a2\n"})
	git(t, c, "add", ".")
	if j := g.openAsIs(t, c, map[string]string{"STEP": "propose", "RUNNER_TEMP": temp, "UPLOAD_DIR": t.TempDir()}); j.code == 0 || len(g.opened) != 0 {
		t.Errorf("the second run without texts: exit code %d, opened %v", j.code, g.opened)
	}
}

// Scenario: Nothing was changed (spec step-result).
func TestNothingWasChanged(t *testing.T) {
	j := proposedWith(t, map[string]string{}, nil)
	got := j.onRunPage(t, "error")
	if j.code == 0 || !strings.Contains(got, "the patch changes nothing") || strings.Contains(got, "handed back no") {
		t.Errorf("exit code %d, run page %q; want a failure that says the patch changes nothing, and no text is missing", j.code, got)
	}
}

// actsOn lists what a text must not hold, in the form that GitHub reads it: Markdown, or as it is written.
var actsOn = regexp.MustCompile(`(?i)#\d|gh-\d|@\w|://\S|www\.|/(issues|pulls?|discussions)/\d|\]\(|<[a-z/!?]|&#?\w+;|\[(skip ci|ci skip|no ci|skip actions|actions skip)\]`)

// blockStart is how a paragraph begins that Markdown would read as something else than text.
var blockStart = regexp.MustCompile(`^([#>*+_=~|-]|` + "```" + `|\d+[.)])`)

// asMarkdown is a text as it looks once Markdown has resolved the entities and the backslashes.
func asMarkdown(s string) string {
	return regexp.MustCompile(`\\([[:punct:]])`).ReplaceAllString(html.UnescapeString(s), "$1")
}

// Scenario: A What and a Why that try to act (spec step-result), also with a character that nobody sees inside a reference.
func TestWhatAndWhyTryToAct(t *testing.T) {
	for _, given := range []string{
		"Closes #1", "Fixes tunnel49/loom#1", "resolves GH-1", "tunnel49/loom/issues/1", "see https://github.com/tunnel49/loom/issues/1",
		"see www.github.com/tunnel49/loom/issues/1", "@octocat", "&#35;1", `\#1`, "&#64;octocat", "&#x23;1", "&num;1", "&commat;octocat",
		"![image](https://example.com/a.png)", "[a link](https://example.com)", "[a]: https://example.com", "<!-- hidden", "<img src=x>",
		"# Heading", "---", "> quote", "- item", "1. item", "```", "BREAKING CHANGE: nothing",
		`Closes GH\-1`, `Closes tunnel49/loom/issues\/1`, `see https:\//example.com`, `see www\.example.com`, "&\\#35;1", `Closes GH\` + "\u200b-1",
		"www.www.example.com", "www. example.com", "://://example.com", "@@octocat", "##1", "``` go",
		"[skip ci]", "[CI skip]", "[no ci]", "[skip actions]", "[actions skip]", "[skip\u200b ci]",
		"Closes #\u200b1", "Closes GH\u200b-1", "@\u200boctocat", "tunnel49/loom/iss\u200bues/1", "&#\u200b35;1", "Closes #\u2060\u200d1", "#\ufe0f1",
	} {
		for _, step := range []string{"propose", "record"} {
			c := checkout(t)
			g := newGitHub(t, c)
			g.texts = &prtext.Texts{Title: defaultTexts.Title, What: "Does it. " + given + " Done.", Why: given}
			if j := g.open(t, c, map[string]string{"STEP": step, "ISSUE": "7"}); j.code != 0 {
				t.Fatalf("%s, %q: exit code %d:\n%s", step, given, j.code, j.log)
			}
			body := g.opened[0].Body
			what := strings.TrimPrefix(strings.SplitN(body, "\n\n", 2)[0], "## What\n")
			why := strings.SplitN(strings.SplitN(after(body, "\n## Why\n"), "\n\n", 2)[0], "\n", 2)[0]
			spoken := strings.Map(func(r rune) rune {
				if unicode.IsSpace(r) || r == '\\' || unicode.Is(unicode.Cf, r) || r >= 0xfe00 && r <= 0xfe0f {
					return -1
				}
				return r
			}, given)
			for name, text := range map[string]string{"What": what, "Why": why} {
				want := spoken
				if name == "What" {
					want = "Doesit." + spoken + "Done."
				}
				plain := strings.Map(func(r rune) rune {
					if unicode.IsSpace(r) || r == '\\' {
						return -1
					}
					return r
				}, text)
				if plain != want {
					t.Errorf("%s, %q: the %s is %q, which loses words of %q", step, given, name, text, want)
				}
				if blockStart.MatchString(text) {
					t.Errorf("%s, %q: the %s %q begins as more than text", step, given, name, text)
				}
				for _, seen := range []string{text, asMarkdown(text)} {
					if actsOn.MatchString(seen) {
						t.Errorf("%s, %q: the %s %q still acts, as %q", step, given, name, text, seen)
					}
				}
			}
			for line := range strings.Lines(body) {
				if strings.TrimRight(line, "\n") == "---" {
					t.Errorf("%s, %q: a line of the description is ---", step, given)
				}
			}
			checkConventions(t, g.opened[0])
		}
	}
}
