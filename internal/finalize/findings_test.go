package finalize_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/finalize"
)

// runFindings runs the finalize job for a step that reviews, with handed from the act job. It gives the job and
// the review.json it left to upload, empty when there is none.
func runFindings(t *testing.T, handed string) (j job, review string) {
	t.Helper()
	return runFindingsAs(t, "review", handed, t.TempDir())
}

// runFindingsAs is runFindings for step, with runnerTemp as the job's RUNNER_TEMP.
func runFindingsAs(t *testing.T, step, handed, runnerTemp string) (j job, review string) {
	t.Helper()
	return runFindingsIn(t, step, "", handed, runnerTemp)
}

// runFindingsIn is runFindingsAs for a step started in sandbox, none when empty.
func runFindingsIn(t *testing.T, step, sandbox, handed, runnerTemp string) (j job, review string) {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 0)
	sealed, err := envelope.Seal(context.Background(), kms, []byte(handed))
	if err != nil {
		t.Fatal(err)
	}
	loom, artifact, upload := t.TempDir(), t.TempDir(), t.TempDir()
	def := "instructions: Review it.\nresult: findings\n"
	if step == "review-with-history" {
		def += "discussion: true\n"
	}
	file, err := definition.File(step, sandbox)
	if err != nil {
		t.Fatal(err)
	}
	write(t, loom, map[string]string{"config/sandbox/" + file: def})
	write(t, artifact, map[string]string{"findings.sealed": string(sealed)})
	env := map[string]string{
		"STEP": step, "SANDBOX": sandbox, "REPOSITORY": "tunnel49/loom-e2e", "COMMIT": "c0ff33", "ARTIFACT_DIR": artifact, "UPLOAD_DIR": upload,
		"GITHUB_OUTPUT": filepath.Join(t.TempDir(), "outputs"), "RUNNER_TEMP": runnerTemp,
		"ARTIFACT_KEY": kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	var log bytes.Buffer
	code := finalize.Main(loom, func(name string) string { return env[name] }, &log)
	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return string(data)
	}
	return job{code, log.String(), read(env["GITHUB_OUTPUT"])}, read(filepath.Join(upload, "review.json"))
}

// Scenarios: Findings on the run page, A review that is done (spec step-result).
func TestFindingsOnTheRunPage(t *testing.T) {
	j, review := runFindings(t, `{"findings":[
		{"weight":"block","place":"a.go:1","problem":"It never starts."},
		{"weight":"soon","place":"b.go:2","problem":"It is slow."},
		{"weight":"note","place":"c.go:3","problem":"It is odd."}]}`)
	want := "The review found 1 block, 1 soon and 1 note. The reviewer had not been given the Task's discussion.\n\nblock: a.go:1\nIt never starts.\n\nsoon: b.go:2\nIt is slow."
	if got := j.onRunPage(t, "notice"); j.code != 0 || got != want {
		t.Errorf("exit code %d, run page %q; want %q", j.code, got, want)
	}
	// By which the workflow opens no pull request.
	if j.outputs != "result=findings\n" {
		t.Errorf("job outputs = %q", j.outputs)
	}
	if want := `{"repository":"tunnel49/loom-e2e","step":"review","commit":"c0ff33","discussion":false,"block":1,"soon":1,"note":1}` + "\n"; review != want {
		t.Errorf("review.json = %s, want %s", review, want)
	}
}

// Scenario: Nothing found (spec step-result).
func TestNothingFound(t *testing.T) {
	j, review := runFindings(t, `{"findings":[]}`)
	if got := j.onRunPage(t, "notice"); j.code != 0 || got != "The review found nothing. The reviewer had not been given the Task's discussion." || !strings.Contains(review, `"block":0`) {
		t.Errorf("exit code %d, run page %q, review.json %s", j.code, got, review)
	}
}

// Scenario: Findings in the wrong form (spec step-result).
func TestFindingsInTheWrongForm(t *testing.T) {
	for handed, want := range map[string]string{
		`All is well.`:      "aren't in the right form",
		`{}`:                "there is no list",
		`{"findings":null}`: "there is no list",
		`{"findings":[{"weight":"grave","place":"a.go:1","problem":"It fails."}]}`:                `finding 1 has the weight "grave"`,
		`{"findings":[{"weight":"soon","problem":"It fails."}]}`:                                  "finding 1 has no place",
		`{"findings":[{"weight":"soon","place":"a.go:1","problem":" "}]}`:                         "finding 1 doesn't say",
		`{"findings":[],"verdict":"merge"}`:                                                       `unknown field "verdict"`,
		`{"findings":[]}{"findings":[{"weight":"block","place":"a.go:1","problem":"It fails."}]}`: "something follows",
	} {
		j, review := runFindings(t, handed)
		if got := j.onRunPage(t, "error"); j.code == 0 || !strings.Contains(got, want) || j.outputs != "" || review != "" {
			t.Errorf("%s: exit code %d, run page %q, outputs %q, review.json %q; want a failure with %q", handed, j.code, got, j.outputs, review, want)
		}
	}
}

// Scenario: A finding that holds a workflow command (spec step-result): onRunPage checks that the log is one annotation.
func TestFindingThatHoldsAWorkflowCommand(t *testing.T) {
	j, _ := runFindings(t, `{"findings":[{"weight":"block","place":"a.go:1","problem":"See:\n::error::hi"}]}`)
	if got := j.onRunPage(t, "notice"); !strings.HasSuffix(got, "\nSee:\n::error::hi") {
		t.Errorf("run page = %q", got)
	}
}

// Scenarios: What the reviewer was given, A review that is done (spec step-result).
func TestWhatTheReviewerWasGiven(t *testing.T) {
	const one = `{"findings":[{"weight":"block","place":"a.go:1","problem":"It never starts."}]}`
	for _, handed := range []string{one, `{"findings":[]}`} {
		with, review := runFindingsAs(t, "review-with-history", handed, t.TempDir())
		if got := with.onRunPage(t, "notice"); with.code != 0 || !strings.Contains(got, "The reviewer had the Task's discussion.") {
			t.Errorf("%s: exit code %d, run page %q", handed, with.code, got)
		}
		if !strings.Contains(review, `"step":"review-with-history","commit":"c0ff33","discussion":true,`) || strings.Contains(review, "never starts") {
			t.Errorf("review.json = %s", review)
		}
		without, review := runFindingsAs(t, "review", handed, t.TempDir())
		if got := without.onRunPage(t, "notice"); without.code != 0 || !strings.Contains(got, "not been given the Task's discussion") || !strings.Contains(review, `"discussion":false`) {
			t.Errorf("%s: exit code %d, run page %q, review.json %s", handed, without.code, got, review)
		}
	}
}
