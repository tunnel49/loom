package prepare_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

// archivedIn is a commit that holds the change count-words only in the archive, as 2026-12-23-count-words,
// with another change beside it.
func archivedIn(date string) map[string]string {
	p := "openspec/changes/archive/" + date + "-count-words/"
	return map[string]string{
		p + "proposal.md":                    "## Why\nArchived " + date + ".\n",
		p + "design.md":                      "A design.\n",
		p + "specs/words/spec.md":            "#### Scenario: Words " + date + "\n",
		p + "tasks.md":                       "- [x] Count words " + date + "\n",
		"openspec/changes/other/proposal.md": "Another change.\n",
	}
}

// stepOn runs the prepare job for step on commit and an issue naming change.
func stepOn(t *testing.T, step string, commit map[string]string, change string) (job, string) {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 0)
	j := runOn(t, kms, stepsFile, commit, map[string]string{
		"STEP": step, "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, naming(change), map[string]string{"ada": "admin"}),
	})
	if j.code != 0 {
		return j, ""
	}
	return j, string(open(t, kms, j, "issue.md.sealed"))
}

func merge(maps ...map[string]string) map[string]string {
	all := map[string]string{}
	for _, m := range maps {
		for k, v := range m {
			all[k] = v
		}
	}
	return all
}

// Scenario: A review of a commit that archives its change (spec agent-sandbox).
func TestReviewOfArchivedChange(t *testing.T) {
	const want = "The OpenSpec change to build, count-words, for tunnel49/loom-e2e#7:\n\n" +
		"openspec/changes/archive/2026-12-23-count-words/proposal.md\n\n## Why\nArchived 2026-12-23.\n\n" +
		"openspec/changes/archive/2026-12-23-count-words/specs/words/spec.md\n\n#### Scenario: Words 2026-12-23\n\n" +
		"openspec/changes/archive/2026-12-23-count-words/tasks.md\n\n- [x] Count words 2026-12-23\n"
	j, got := stepOn(t, "review", archivedIn("2026-12-23"), "count-words")
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got != want {
		t.Errorf("handed on %q, want %q", got, want)
	}
}

// Scenario: A review of a commit that archives its change (spec agent-sandbox): the workspace holds the archived
// specs too, at their paths in the archive.
func TestReviewOpensArchivedSpecs(t *testing.T) {
	kms := envelopetest.CloudKMS(t, "", 0)
	j := runOn(t, kms, stepsFile, archivedIn("2026-12-23"), map[string]string{
		"STEP": "review", "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, naming("count-words"), map[string]string{"ada": "admin"}),
	})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	d, err := definition.Parse(open(t, kms, j, "definition.yaml.sealed"))
	if err != nil {
		t.Fatal(err)
	}
	if spec := "openspec/changes/archive/2026-12-23-count-words/specs/words/spec.md"; !d.Readable(spec) {
		t.Errorf("%s is not readable", spec)
	}
}

// Scenario: Archived twice (spec agent-sandbox).
func TestArchivedTwice(t *testing.T) {
	j, got := stepOn(t, "review", merge(archivedIn("2026-12-20"), archivedIn("2026-12-23")), "count-words")
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if !strings.Contains(got, "2026-12-23-count-words/proposal.md") || strings.Contains(got, "2026-12-20") {
		t.Errorf("handed on %q, want the change from 2026-12-23 only", got)
	}
}

// Scenario: Another change with a longer name (spec agent-sandbox).
func TestArchivedChangeWithLongerName(t *testing.T) {
	commit := map[string]string{"openspec/changes/archive/2026-12-23-merge-pull-requests/proposal.md": "Merge.\n"}
	j, _ := stepOn(t, "review", commit, "pull-requests")
	wantRefused(t, j, "tunnel49/loom-e2e#7 names the change pull-requests, which the commit lacks")
}

// Scenario: A change that isn't in the commit (spec agent-sandbox), for the step implement and an archived change.
func TestImplementStopsAtArchivedChange(t *testing.T) {
	j, _ := stepOn(t, "implement", archivedIn("2026-12-23"), "count-words")
	wantRefused(t, j, "tunnel49/loom-e2e#7 names the change count-words, which the commit lacks")
}

// Case (spec agent-sandbox, "A step after the build finds an archived change"): a change both beside the
// archive and in it gives the one beside it.
func TestChangeBesideAndInArchive(t *testing.T) {
	j, got := stepOn(t, "review", merge(countWords, archivedIn("2026-12-23")), "count-words")
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if !strings.Contains(got, "openspec/changes/count-words/proposal.md\n\n## Why\nTo count words.") || strings.Contains(got, "archive") {
		t.Errorf("handed on %q, want the change beside the archive", got)
	}
}

// Case (spec agent-sandbox, "A step after the build finds an archived change"): a step whose policy allows task lists.
// An archived one stays closed to it, and the reason comes from the archived proposal.
func TestArchivedTaskListStaysClosed(t *testing.T) {
	kms := envelopetest.CloudKMS(t, "", 0)
	j := runOn(t, kms, stepsFile+"policy:\n  allow: [\"/openspec/changes/*/tasks.md\"]\n", archivedIn("2026-12-23"), map[string]string{
		"STEP": "fix-something", "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, naming("count-words"), map[string]string{"ada": "admin"}),
	})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := string(open(t, kms, j, "definition.yaml.sealed")); strings.Contains(got, "2026-12-23-count-words/tasks.md") {
		t.Errorf("the definition opens the archived task list:\n%s", got)
	}
	if got := string(open(t, kms, j, "reason.md.sealed")); !strings.Contains(got, "Archived 2026-12-23.") {
		t.Errorf("the reason is %q, want the archived proposal's", got)
	}
}
