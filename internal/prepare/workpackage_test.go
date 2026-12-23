package prepare_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

// wordCount is a work package.
const wordCount = "# Work package\n\n## Goal\nCount words, as wc does.\n\n## Scenarios\n\n#### Scenario: Two words\n- **WHEN** it runs with `-w`\n- **THEN** it prints `2`\n\n## Tasks\n- [ ] `-w` counts words\n\n## Limits\nStandard library only."

// issueWith gives an issue with these artifacts, and text that no agent is to get.
func issueWith(artifacts ...githubtest.Artifact) githubtest.Issue {
	return githubtest.Issue{Title: "Count the words", Body: "Seen in #3.", Artifacts: artifacts}
}

// by gives an issue whose work package these users wrote, one version each.
func by(users ...string) githubtest.Issue {
	var versions []githubtest.Version
	for _, user := range users {
		versions = append(versions, githubtest.Version{Body: wordCount, By: user})
	}
	return issueWith(githubtest.WorkPackage(versions...))
}

// Scenarios: A step on an issue in another repo, The version a run worked from (spec agent-sandbox): what
// the job hands on, and its log.
func TestWorkPackageAlone(t *testing.T) {
	j, kms := onIssue(t, "7", issueWith(
		githubtest.Artifact{Name: "Research", Versions: []githubtest.Version{{Body: "Others do it too.", By: "ada"}}},
		githubtest.Artifact{Name: "Work package", Type: "plan", Versions: []githubtest.Version{{Body: "A plan.", By: "ada"}}},
		githubtest.WorkPackage(githubtest.Version{Body: "Old.", By: "eve"}, githubtest.Version{Body: wordCount, By: "wren"}),
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got, want := string(open(t, kms, j, "issue.md.sealed")), wordCount+"\n"; got != want {
		t.Errorf("handed on %q, want %q", got, want)
	}
	if bytes.Contains(j.upload["issue.md.sealed"], []byte("wc does")) {
		t.Error("the uploaded work package is plaintext")
	}
	// For the pull request's title (spec step-result, "An issue becomes a pull request").
	if want := "issue-title=Count the words\n"; !strings.Contains(j.outputs, want) {
		t.Errorf("job outputs = %q, want one that is %q", j.outputs, want)
	}
	if want := "Work package of tunnel49/loom-e2e#7: artifact 3, version 2, by wren.\n"; j.log != want {
		t.Errorf("log = %q, want %q", j.log, want)
	}
}

// Scenarios: A package with outcomes instead of scenarios, A package without limits (spec agent-sandbox), as
// GitHub keeps a text written in its web form.
func TestWorkPackageWithOutcomes(t *testing.T) {
	const outcomes = "# Work package\r\n\r\n## Goal\r\nCount words.\r\n\r\n## Done when\r\n- `-w` counts words.\r\n\r\n## Tasks\r\n- [ ] Count words\r\n\r\n## Limits"
	j, kms := onIssue(t, "7", issueWith(githubtest.WorkPackage(githubtest.Version{Body: outcomes, By: "ada"})))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got, want := string(open(t, kms, j, "issue.md.sealed")), outcomes+"\n"; got != want {
		t.Errorf("handed on %q, want %q", got, want)
	}
}

// Scenario: An issue without one work package (spec agent-sandbox).
func TestIssueWithoutOneWorkPackage(t *testing.T) {
	one := githubtest.WorkPackage(githubtest.Version{Body: wordCount, By: "ada"})
	for name, c := range map[string]struct {
		artifacts []githubtest.Artifact
		want      string
	}{
		"none":            {nil, "0 artifacts"},
		"only other ones": {[]githubtest.Artifact{{Name: "Research", Versions: one.Versions}}, "0 artifacts"},
		"two":             {[]githubtest.Artifact{one, one}, "2 artifacts"},
	} {
		t.Run(name, func(t *testing.T) {
			j, _ := onIssue(t, "7", issueWith(c.artifacts...))
			wantRefused(t, j, `the work package of tunnel49/loom-e2e#7: the issue has `+c.want+` named "Work package", not one`)
		})
	}
}

// Scenario: A package with other headings (spec agent-sandbox).
func TestWorkPackageWithOtherHeadings(t *testing.T) {
	const goal, scenarios, limits = "## Goal\nCount words.\n", "## Scenarios\nIt counts.\n", "## Tasks\n- [ ] Count\n## Limits\nNone.\n"
	for name, c := range map[string]struct{ text, has string }{
		"no title":                 {goal + scenarios + limits, "## Goal, ## Scenarios, ## Tasks, ## Limits"},
		"no goal":                  {"# Work package\n" + scenarios + limits, "# Work package, ## Scenarios, ## Tasks, ## Limits"},
		"nothing that must hold":   {"# Work package\n" + goal + limits, "# Work package, ## Goal, ## Tasks, ## Limits"},
		"no limits":                {"# Work package\n" + goal + scenarios + "## Tasks\n- [ ] Count", "# Work package, ## Goal, ## Scenarios, ## Tasks"},
		"no tasks":                 {"# Work package\n" + goal + scenarios + "## Limits\n", "# Work package, ## Goal, ## Scenarios, ## Limits"},
		"an unknown one":           {"# Work package\n" + goal + scenarios + limits + "## Links\n#3", "# Work package, ## Goal, ## Scenarios, ## Tasks, ## Limits, ## Links"},
		"scenarios and outcomes":   {"# Work package\n" + goal + scenarios + "## Done when\nIt counts.\n" + limits, "# Work package, ## Goal, ## Scenarios, ## Done when, ## Tasks, ## Limits"},
		"another order":            {"# Work package\n" + scenarios + goal + limits, "# Work package, ## Scenarios, ## Goal, ## Tasks, ## Limits"},
		"the goal in a code block": {"# Work package\n```\n" + goal + "```\n" + scenarios + limits, "# Work package, ## Scenarios, ## Tasks, ## Limits"},
		"none":                     {"Count words.", "none"},
	} {
		t.Run(name, func(t *testing.T) {
			j, _ := onIssue(t, "7", issueWith(githubtest.WorkPackage(githubtest.Version{Body: c.text, By: "ada"})))
			wantRefused(t, j, "the work package of tunnel49/loom-e2e#7 must have the headings # Work package, ## Goal, ## Scenarios or ## Done when, "+
				"## Tasks and ## Limits, in that order and no other; it has: "+c.has+"\n")
		})
	}
}

// Scenario: A section with nothing in it (spec agent-sandbox).
func TestWorkPackageWithAnEmptySection(t *testing.T) {
	for want, text := range map[string]string{
		"## Goal":      "# Work package\n## Goal\n\n## Scenarios\nIt counts.\n## Tasks\n- [ ] Count\n## Limits\n",
		"## Scenarios": "# Work package\n## Goal\nCount words.\n## Scenarios\n\n## Tasks\n- [ ] Count\n## Limits\nNone.",
		"## Done when": "# Work package\n## Goal\nCount words.\n## Done when\n## Tasks\n- [ ] Count\n## Limits\nNone.",
	} {
		t.Run(want, func(t *testing.T) {
			j, _ := onIssue(t, "7", issueWith(githubtest.WorkPackage(githubtest.Version{Body: text, By: "ada"})))
			wantRefused(t, j, "the work package of tunnel49/loom-e2e#7 has nothing under "+want)
		})
	}
}

// Scenario: A task list that can't be worked on (spec agent-sandbox).
func TestWorkPackageWithoutOpenTasks(t *testing.T) {
	for name, c := range map[string]struct{ tasks, want string }{
		"nothing":           {"", "has no open item, - [ ], under ## Tasks"},
		"no items":          {"Count words.", "has no open item, - [ ], under ## Tasks"},
		"an item ticked":    {"- [ ] 1.1 Count words\n- [x] 1.2 Count lines", "has an item under ## Tasks that is done already: - [x] 1.2 Count lines"},
		"an item within it": {"- [ ] 1.1 Count\n  - [X] words", "has an item under ## Tasks that is done already: - [X] words"},
	} {
		t.Run(name, func(t *testing.T) {
			text := "# Work package\n## Goal\nCount words.\n## Scenarios\nIt counts.\n## Tasks\n" + c.tasks + "\n## Limits\nNone."
			j, _ := onIssue(t, "7", issueWith(githubtest.WorkPackage(githubtest.Version{Body: text, By: "ada"})))
			wantRefused(t, j, "the work package of tunnel49/loom-e2e#7 "+c.want)
		})
	}
}

// Scenario: A code block with headings (spec agent-sandbox).
func TestWorkPackageWithACodeBlock(t *testing.T) {
	for name, block := range map[string]string{
		"indented": "  ```sh\n  # count\n  wc -w\n  ```",
		"tildes":   "~~~\n## Words\n```\n~~~",
		"nested":   "````markdown\n```\n## Words\n```\n## More\n````",
	} {
		t.Run(name, func(t *testing.T) {
			text := "# Work package\n## Goal\nCount words.\n## Scenarios\n" + block + "\n## Tasks\n- [ ] Count\n## Limits\nNone."
			j, kms := onIssue(t, "7", issueWith(githubtest.WorkPackage(githubtest.Version{Body: text, By: "ada"})))
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			if got := string(open(t, kms, j, "issue.md.sealed")); got != text+"\n" {
				t.Errorf("handed on %q, want %q", got, text+"\n")
			}
		})
	}
}

// Scenario: An issue that can't be read (spec agent-sandbox).
func TestIssueThatCantBeRead(t *testing.T) {
	t.Run("GitHub has none", func(t *testing.T) {
		j, _ := onIssue(t, "8", by("ada"))
		wantRefused(t, j, githubtest.NotFound)
	})
	t.Run("GitHub refuses", func(t *testing.T) {
		j := run(t, envelopetest.CloudKMS(t, "", 0), stepsFile, map[string]string{
			"REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": "an-old-token",
			"GITHUB_API_URL": githubtest.GitHub(t, by("ada"), map[string]string{"ada": "admin"}),
		})
		wantRefused(t, j, githubtest.BadToken)
	})
	t.Run("not a number", func(t *testing.T) {
		j, _ := onIssue(t, "seven", by("ada"))
		wantRefused(t, j, `"seven"`)
	})
}

// Scenarios: A package from someone with Write, A package someone else wrote, Someone with Write revises
// someone else's package, Someone else revises the package (spec agent-sandbox).
func TestWhoWroteTheWorkPackage(t *testing.T) {
	for name, c := range map[string]struct {
		issue   githubtest.Issue
		refused string // empty: the step works on it
	}{
		"Write":                             {by("wren"), ""},
		"Maintain":                          {by("mai"), ""},
		"Admin":                             {by("ada"), ""},
		"Triage":                            {by("tim"), "version 1 of the work package of tunnel49/loom-e2e#7 was written by tim, who lacks Write in tunnel49/loom (role: triage)"},
		"Read":                              {by("eve"), "written by eve, who lacks Write in tunnel49/loom (role: read)"},
		"someone with Write after another":  {by("eve", "wren"), ""},
		"someone else after one with Write": {by("wren", "eve"), "version 2 of the work package of tunnel49/loom-e2e#7 was written by eve, who lacks Write"},
		"someone GitHub no longer knows":    {by("wren", ""), "written by a user GitHub no longer knows"},
		"someone whose role can't be read":  {by("nobody"), "nobody is not a user"},
	} {
		t.Run(name, func(t *testing.T) {
			j, _ := onIssue(t, "7", c.issue)
			if c.refused != "" {
				wantRefused(t, j, c.refused)
			} else if j.code != 0 || len(j.upload) != 3 {
				t.Errorf("exit code %d, %d files to upload; want the package handed on:\n%s", j.code, len(j.upload), j.log)
			}
		})
	}
}
