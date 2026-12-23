package prepare_test

import (
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

// countWords is a commit that holds an OpenSpec change, with another one and an archived one beside it.
var countWords = map[string]string{
	"openspec/changes/count-words/.openspec.yaml":             "schema: spec-driven\n",
	"openspec/changes/count-words/proposal.md":                "## Why\nTo count words.\n",
	"openspec/changes/count-words/design.md":                  "A design.\n",
	"openspec/changes/count-words/specs/words/spec.md":        "#### Scenario: Two words\n",
	"openspec/changes/count-words/specs/lines/spec.md":        "#### Scenario: Two lines\n",
	"openspec/changes/count-words/tasks.md":                   "- [ ] Count words\n",
	"openspec/changes/other/proposal.md":                      "Another change.\n",
	"openspec/changes/archive/2026-12-01-old-one/proposal.md": "An old change.\n",
}

// naming gives an issue that names change.
func naming(change string) githubtest.Issue {
	return githubtest.Issue{Title: "Count words", Author: "ada",
		Body: "Seen in #3.\n\n## Change\n\n" + change + "\n\nRefs #3\n\n## Notes\nNone."}
}

// Scenario: An issue that names a change (spec agent-sandbox): what the job hands on.
func TestIssueThatNamesAChange(t *testing.T) {
	const want = "The OpenSpec change to build, count-words, for tunnel49/loom-e2e#7:\n\n" +
		"openspec/changes/count-words/proposal.md\n\n## Why\nTo count words.\n\n" +
		"openspec/changes/count-words/specs/lines/spec.md\n\n#### Scenario: Two lines\n\n" +
		"openspec/changes/count-words/specs/words/spec.md\n\n#### Scenario: Two words\n\n" +
		"openspec/changes/count-words/tasks.md\n\n- [ ] Count words\n"
	for name, change := range map[string]string{"plain": "count-words", "as code": "`count-words`", "with a carriage return": "count-words\r"} {
		t.Run(name, func(t *testing.T) {
			j, kms := onIssueIn(t, countWords, "7", naming(change))
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			if got := string(open(t, kms, j, "issue.md.sealed")); got != want {
				t.Errorf("handed on %q, want %q", got, want)
			}
			// For the pull request's title (spec step-result, "An issue becomes a pull request").
			if !strings.Contains(j.outputs, "issue-title=Count words\n") {
				t.Errorf("job outputs = %q, want the issue's title", j.outputs)
			}
		})
	}
}

// Scenario: A change that isn't in the commit (spec agent-sandbox).
func TestChangeThatIsntInTheCommit(t *testing.T) {
	without := func(file string) map[string]string {
		files := maps.Clone(countWords)
		delete(files, "openspec/changes/count-words/"+file)
		return files
	}
	for name, c := range map[string]struct {
		commit       map[string]string
		change, want string
	}{
		"no such change":  {countWords, "count-letters", "tunnel49/loom-e2e#7 names the change count-letters, which the commit lacks: openat openspec/changes/count-letters/proposal.md"},
		"no OpenSpec":     {map[string]string{"go.mod": "module m\n"}, "count-words", "which the commit lacks"},
		"no proposal":     {without("proposal.md"), "count-words", "openspec/changes/count-words/proposal.md"},
		"no task list":    {without("tasks.md"), "count-words", "openspec/changes/count-words/tasks.md"},
		"an archived one": {countWords, "archive/2026-12-01-old-one", `"archive/2026-12-01-old-one" under ## Change, which is no change's name`},
		"another folder":  {countWords, "../specs", `"../specs" under ## Change, which is no change's name`},
		"nothing":         {countWords, "", `"Refs #3" under ## Change, which is no change's name`},
	} {
		t.Run(name, func(t *testing.T) {
			j, _ := onIssueIn(t, c.commit, "7", naming(c.change))
			wantRefused(t, j, c.want)
		})
	}
	t.Run("the heading alone", func(t *testing.T) {
		j, _ := onIssueIn(t, countWords, "7", githubtest.Issue{Title: "Count words", Author: "ada", Body: "## Change\n\n## Notes\nNone."})
		wantRefused(t, j, `"" under ## Change, which is no change's name`)
	})
}

// Case (spec agent-sandbox, "An issue can name the change to build"): a link in the commit doesn't lead
// the job to a file of its machine.
func TestChangeThatLinksOutOfTheCommit(t *testing.T) {
	outside := tree(t, map[string]string{"secret": "a secret of the machine"})
	commit := tree(t, countWords)
	proposal := commit + "/openspec/changes/count-words/proposal.md"
	if err := os.Remove(proposal); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside+"/secret", proposal); err != nil {
		t.Fatal(err)
	}
	j := run(t, envelopetest.CloudKMS(t, "", 0), stepsFile, map[string]string{"COMMIT_DIR": commit,
		"REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, naming("count-words"), map[string]string{"ada": "admin"}),
	})
	wantRefused(t, j, "proposal.md")
}
