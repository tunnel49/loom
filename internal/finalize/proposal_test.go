package finalize_test

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/finalize"
	"github.com/tunnel49/loom/internal/prtext"
)

// proposed runs the finalize job for the step propose, as loom's main defines it, with a patch that adds the files
// in changes to the step's commit.
func proposed(t *testing.T, changes map[string]string) job {
	t.Helper()
	text, err := json.Marshal(defaultTexts)
	if err != nil {
		t.Fatal(err)
	}
	return proposedWith(t, changes, text)
}

// proposedWith is proposed for an agent that handed back texts, as JSON, for the pull request; none if texts is nil.
func proposedWith(t *testing.T, changes map[string]string, texts []byte) job {
	t.Helper()
	agent := checkout(t)
	write(t, agent, changes)
	git(t, agent, "add", "--all")
	patch := git(t, agent, "diff", "--cached", "--binary", "--no-renames", "--full-index")
	definition, err := os.ReadFile("../../config/sandbox/propose.yaml")
	if err != nil {
		t.Fatal(err)
	}
	kms := envelopetest.CloudKMS(t, "", 1)
	sealed, err := envelope.Seal(context.Background(), kms, patch)
	if err != nil {
		t.Fatal(err)
	}
	loom, artifact := t.TempDir(), t.TempDir()
	write(t, loom, map[string]string{"config/sandbox/propose.yaml": string(definition)})
	write(t, artifact, map[string]string{"patch.sealed": string(sealed)})
	if texts != nil {
		sealedTexts, err := envelope.Seal(context.Background(), kms, texts)
		if err != nil {
			t.Fatal(err)
		}
		write(t, artifact, map[string]string{"texts.sealed": string(sealedTexts)})
	}
	env := map[string]string{
		"STEP": "propose", "COMMIT_DIR": checkout(t), "ARTIFACT_DIR": artifact, "RUNNER_TEMP": t.TempDir(), "GITHUB_OUTPUT": filepath.Join(t.TempDir(), "outputs"),
		"ARTIFACT_KEY": kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	var log bytes.Buffer
	code := finalize.Main(loom, func(name string) string { return env[name] }, &log)
	outputs, err := os.ReadFile(env["GITHUB_OUTPUT"])
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return job{code, log.String(), string(outputs)}
}

// Scenario: A Task gets its change (spec propose-step): the patch of one new change passes.
func TestProposalOfOneChangePasses(t *testing.T) {
	j := proposed(t, map[string]string{
		"openspec/changes/count-words/proposal.md": "## Why\n", "openspec/changes/count-words/specs/words/spec.md": "x\n",
	})
	want := "The patch is within the policy of step propose. It changes:\n" +
		`"openspec/changes/count-words/proposal.md"` + "\n" + `"openspec/changes/count-words/specs/words/spec.md"`
	if got := j.onRunPage(t, "notice"); j.code != 0 || got != want || j.outputs != "result=patch\n" {
		t.Errorf("exit code %d, run page %q, outputs %q; want a pass that says %q", j.code, got, j.outputs, want)
	}
}

// Scenario: Two changes at once (spec step-result).
func TestProposalOfTwoChanges(t *testing.T) {
	j := proposed(t, map[string]string{
		"openspec/changes/count-words/proposal.md": "a\n", "openspec/changes/count-lines/proposal.md": "b\n",
	})
	got := j.onRunPage(t, "error")
	if j.code == 0 || !strings.Contains(got, "count-words") || !strings.Contains(got, "count-lines") || j.outputs != "" {
		t.Errorf("exit code %d, run page %q, outputs %q; want a failure that names both changes", j.code, got, j.outputs)
	}
}

// Scenario: A change in the archive (spec step-result), and the other places in openspec/changes/ that no change is in.
func TestProposalOutsideOneChange(t *testing.T) {
	for name, file := range map[string]string{
		"the archive":                "openspec/changes/archive/2026-12-01-old/tasks.md",
		"a file of the archive":      "openspec/changes/archive/proposal.md",
		"beside the changes":         "openspec/changes/notes.md",
		"a folder that is no change": "openspec/changes/Count_Words/proposal.md",
	} {
		t.Run(name, func(t *testing.T) {
			j := proposed(t, map[string]string{file: "x\n"})
			got := j.onRunPage(t, "error")
			if j.code == 0 || !strings.Contains(got, `"`+file+`"`) || j.outputs != "" {
				t.Errorf("exit code %d, run page %q, outputs %q; want a failure that names %s", j.code, got, j.outputs, file)
			}
		})
	}
	// With a change of the code too, it is the policy that refuses it.
	j := proposed(t, map[string]string{"openspec/changes/count-words/proposal.md": "a\n", "internal/run/run.go": "x\n", "openspec/specs/a/spec.md": "x\n"})
	got := j.onRunPage(t, "error")
	if j.code == 0 || !strings.Contains(got, `"internal/run/run.go"`) || !strings.Contains(got, `"openspec/specs/a/spec.md"`) {
		t.Errorf("exit code %d, run page %q; want a failure that names the files outside the policy", j.code, got)
	}
}

// closing is how GitHub reads a word that closes an issue.
var closing = regexp.MustCompile(`(?i)\b(close[sd]?|fix(e[sd])?|resolve[sd]?)\b[: ]+\S*#7`)

// Scenario: A Task gets a proposal (spec step-result).
func TestTaskGetsProposal(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	j := g.open(t, c, map[string]string{"STEP": "propose"})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	const branch = "propose/7-count-words"
	if len(g.opened) != 1 || g.opened[0].Head != branch || g.opened[0].Base != "main" || g.opened[0].Title != "docs: words in a file are counted" ||
		!strings.HasSuffix(g.opened[0].Body, "\n\nRefs tunnel49/loom-e2e#7\n") {
		t.Fatalf("opened %+v, want one from %s to main whose last line refers to issue 7", g.opened, branch)
	}
	p := g.opened[0]
	if !strings.Contains(p.Body, "Merging this pull request approves the change to be built") {
		t.Errorf("the description doesn't say that merging approves the change:\n%s", p.Body)
	}
	message := string(git(t, g.repo, "log", "--format=%B", "main.."+branch))
	for name, text := range map[string]string{"title": p.Title, "description": p.Body, "commit message": message} {
		if closing.MatchString(text) {
			t.Errorf("the %s closes issue 7:\n%s", name, text)
		}
	}
	checkConventions(t, p)
}

// Scenario: The repo's check of a proposal (spec step-result).
func TestCheckOfProposalWithLongTitle(t *testing.T) {
	const issue = "Count every word of a very long input without any readings at once now"
	if n := utf8.RuneCountInString(issue); n != 70 {
		t.Fatalf("the title is %d characters", n)
	}
	for _, title := range []string{
		"every word of an input is counted, however long that input is",
		"ord som är långa räknas också när raden är över hundra tecken",
	} {
		title = string([]rune(title)[:54])
		c := checkout(t)
		g := newGitHub(t, c)
		g.texts = &prtext.Texts{Title: title, What: defaultTexts.What, Why: defaultTexts.Why}
		if j := g.open(t, c, map[string]string{"STEP": "propose", "ISSUE_TITLE": issue}); j.code != 0 {
			t.Fatalf("exit code %d:\n%s", j.code, j.log)
		}
		p := g.opened[0]
		if p.Title != "docs: "+title || utf8.RuneCountInString(p.Title) != 60 {
			t.Errorf("title = %q, want docs: and the agent's 54 characters", p.Title)
		}
		checkConventions(t, p)
	}
}
