package prepare_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
	"github.com/tunnel49/loom/internal/prepare/gittest"
)

const (
	editedCommit = "1111111111111111111111111111111111111111"

	specThen = "# Words\n\n## Requirements\n\n### Requirement: Counting\nThe tool SHALL count words.\n\n#### Scenario: Two\n- **WHEN** a b\n- **THEN** 2\n\n" +
		"### Requirement: Printing\nThe tool SHALL print.\n\n### Requirement: Old name\nIt SHALL stay.\n"
	// Counting has words added after the change was written.
	specNow = "# Words\n\n## Requirements\n\n### Requirement: Counting\nThe tool SHALL count words and lines.\n\n#### Scenario: Two\n- **WHEN** a b\n- **THEN** 2\n\n" +
		"### Requirement: Printing\nThe tool SHALL print.\n\n### Requirement: Old name\nIt SHALL stay.\n"
)

// delta gives a delta spec with the heading and the requirements in it, each as "### Requirement: name\ntext".
func delta(section string, requirements ...string) string {
	return "## " + section + " Requirements\n\n" + strings.Join(requirements, "\n\n") + "\n"
}

// outdatedFiles is a commit with the change count-words, whose delta spec for words is delta, and the spec words as main has it.
func outdatedFiles(delta, specOnMain string) map[string]string {
	return map[string]string{
		"openspec/changes/count-words/proposal.md":         "## Why\nTo count words.\n",
		"openspec/changes/count-words/specs/words/spec.md": delta,
		"openspec/changes/count-words/tasks.md":            "- [ ] Count words\n",
		"openspec/specs/words/spec.md":                     specOnMain,
	}
}

// outdatedRun runs the prepare job for step on a git commit with files, an issue that names count-words and history.
func outdatedRun(t *testing.T, step string, files map[string]string, history *githubtest.History) job {
	t.Helper()
	def, err := os.ReadFile("../../config/sandbox/implement.yaml")
	if err != nil {
		t.Fatal(err)
	}
	kms := envelopetest.CloudKMS(t, "", 0)
	loom := tree(t, map[string]string{"config/sandbox/" + step + ".yaml": string(def)})
	commit := t.TempDir()
	gittest.Commit(t, commit, files)
	upload, outputs := t.TempDir(), filepath.Join(t.TempDir(), "outputs")
	t.Setenv("TMPDIR", t.TempDir())
	issue := naming("count-words")
	env := map[string]string{
		"STEP": step, "COMMIT_DIR": commit, "UPLOAD_DIR": upload, "GOOGLE_TOKEN": kms.Token, "ARTIFACT_KEY": kms.Key,
		"CLOUDKMS_API_URL": kms.URL, "GITHUB_OUTPUT": outputs, "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "SIGNATURE_NEEDED": "false",
		"GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHubWithHistory(t, issue, map[string]string{"ada": "admin"}, nil, history),
	}
	var log bytes.Buffer
	j := job{upload: map[string][]byte{}}
	j.code = prepare.Main(loom, func(name string) string { return env[name] }, &log)
	j.log = log.String()
	if set, err := os.ReadFile(outputs); err == nil {
		j.outputs = string(set)
	}
	files2, err := os.ReadDir(upload)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files2 {
		j.upload[f.Name()] = nil
	}
	return j
}

func wantBuilt(t *testing.T, j job) {
	t.Helper()
	if j.code != 0 || len(j.upload) == 0 {
		t.Errorf("exit code %d, %d files to upload; want the change built:\n%s", j.code, len(j.upload), j.log)
	}
}

// Scenario: The requirement was edited afterwards (spec implement-step): for a requirement that is modified, one
// that is removed and one that is renamed.
func TestRequirementEditedAfterwards(t *testing.T) {
	history := &githubtest.History{Edited: editedCommit, Specs: map[string]string{"words": specThen}}
	for name, c := range map[string]struct{ delta, requirement string }{
		"modified": {delta("MODIFIED", "### Requirement: Counting\nThe tool SHALL count words.\n\n#### Scenario: Two\n- **WHEN** a b\n- **THEN** 2"), "Counting"},
		"removed":  {delta("REMOVED", "### Requirement: Counting\n**Reason**: gone"), "Counting"},
		"renamed":  {"## RENAMED Requirements\n\n- FROM: `### Requirement: Counting`\n- TO: `### Requirement: Counting words`\n", "Counting"},
	} {
		t.Run(name, func(t *testing.T) {
			j := outdatedRun(t, "implement", outdatedFiles(c.delta, specNow), history)
			wantRefused(t, j, "outdated")
			for _, want := range []string{`"` + c.requirement + `" in spec words`, "https://github.com/tunnel49/loom-e2e/commit/" + editedCommit, "bring the change up to date first"} {
				if !strings.Contains(j.log, want) {
					t.Errorf("the log lacks %q:\n%s", want, j.log)
				}
			}
		})
	}
}

// Scenario: The requirement was edited afterwards (spec implement-step): behind an example that holds headings of its own.
func TestRequirementEditedAfterItsExample(t *testing.T) {
	then := "## Requirements\n\n### Requirement: Counting\nIt SHALL count.\n\n#### Scenario: One\n- **GIVEN** the spec:\n  ````markdown\n" +
		"  ## Requirements\n  ### Requirement: Printing\n  ```\n  ### Requirement: Counting\n  ```\n  ````\n- **THEN** 1\n"
	j := outdatedRun(t, "implement", outdatedFiles(delta("MODIFIED", "### Requirement: Counting\nx"), strings.Replace(then, "**THEN** 1", "**THEN** 2", 1)),
		&githubtest.History{Edited: editedCommit, Specs: map[string]string{"words": then}})
	wantRefused(t, j, `"Counting" in spec words`)

	// The change holds such an example too, before the requirement that was edited.
	d := delta("MODIFIED", "### Requirement: Printing\n````markdown\n## ADDED Requirements\n### Requirement: Old name\n````", "### Requirement: Counting\nx")
	j = outdatedRun(t, "implement", outdatedFiles(d, strings.Replace(specNow, "SHALL stay", "SHALL go", 1)),
		&githubtest.History{Edited: editedCommit, Specs: map[string]string{"words": specThen}})
	wantRefused(t, j, `its requirement "Counting" in spec words has`)
}

// Scenario: The change was brought up to date (spec implement-step): its folder was edited after the requirement was,
// so the commit that last edited it holds the spec as it is.
func TestChangeBroughtUpToDate(t *testing.T) {
	j := outdatedRun(t, "implement", outdatedFiles(delta("MODIFIED", "### Requirement: Counting\nThe tool SHALL count words and lines."), specNow),
		&githubtest.History{Edited: editedCommit, Specs: map[string]string{"words": specNow}})
	wantBuilt(t, j)
}

// Scenario: Something else in the spec was edited (spec implement-step): both cases.
func TestSomethingElseInTheSpecWasEdited(t *testing.T) {
	d := delta("MODIFIED", "### Requirement: Printing\nThe tool SHALL print.")
	t.Run("another requirement", func(t *testing.T) {
		j := outdatedRun(t, "implement", outdatedFiles(d, specNow), &githubtest.History{Edited: editedCommit, Specs: map[string]string{"words": specThen}})
		wantBuilt(t, j)
	})
	t.Run("other lines", func(t *testing.T) {
		rewrapped := strings.Replace(specThen, "The tool SHALL count words.", "The tool\n  SHALL   count\nwords.", 1)
		j := outdatedRun(t, "implement", outdatedFiles(delta("MODIFIED", "### Requirement: Counting\nx"), rewrapped), &githubtest.History{Edited: editedCommit, Specs: map[string]string{"words": specThen}})
		wantBuilt(t, j)
	})
}

// Scenario: The history can't be read (spec implement-step): GitHub's message is in the log.
func TestHistoryCantBeRead(t *testing.T) {
	files := outdatedFiles(delta("MODIFIED", "### Requirement: Counting\nx"), specNow)
	for name, h := range map[string]*githubtest.History{
		"the commit": {Edited: editedCommit, Specs: map[string]string{"words": specThen}, CommitsRefusal: "Resource not accessible by integration"},
		"the spec":   {Edited: editedCommit, Specs: map[string]string{"words": specThen}, SpecRefusal: "API rate limit exceeded"},
	} {
		t.Run(name, func(t *testing.T) {
			j := outdatedRun(t, "implement", files, h)
			wantRefused(t, j, "GitHub answered 403 Forbidden: "+map[string]string{"the commit": h.CommitsRefusal, "the spec": h.SpecRefusal}[name])
		})
	}
}

// Case (spec implement-step, "An outdated change isn't built"): a change that only adds requirements, or whose
// requirement or spec wasn't there when it was last edited, isn't stopped.
func TestChangeWithNothingToDifferFrom(t *testing.T) {
	for name, c := range map[string]struct {
		files   map[string]string
		history *githubtest.History
	}{
		"only adds":                {outdatedFiles(delta("ADDED", "### Requirement: Counting\nNew."), specNow), &githubtest.History{Edited: editedCommit, Specs: map[string]string{"words": specThen}}},
		"requirement wasn't there": {outdatedFiles(delta("MODIFIED", "### Requirement: Later\nx"), specNow), &githubtest.History{Edited: editedCommit, Specs: map[string]string{"words": specThen}}},
		"spec wasn't there":        {outdatedFiles(delta("MODIFIED", "### Requirement: Counting\nx"), specNow), &githubtest.History{Edited: editedCommit}},
	} {
		t.Run(name, func(t *testing.T) { wantBuilt(t, outdatedRun(t, "implement", c.files, c.history)) })
	}
}

// Case (spec implement-step, "An outdated change isn't built"): another step than implement isn't stopped.
func TestOtherStepIsntStopped(t *testing.T) {
	history := &githubtest.History{Edited: editedCommit, Specs: map[string]string{"words": specThen}}
	wantBuilt(t, outdatedRun(t, "review", outdatedFiles(delta("MODIFIED", "### Requirement: Counting\nx"), specNow), history))
}
