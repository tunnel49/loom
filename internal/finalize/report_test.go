package finalize_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/finalize"
	"github.com/tunnel49/loom/internal/result"
)

// bothRuns runs finalize's two runs on one machine, as its workflow does, for an artifact that holds a patch
// and, if report isn't empty, that report. The first run has the artifact and the key and checks the patch;
// the second has GitHub's token and RUNNER_TEMP only, and opens the pull request. It gives the pull request's
// GitHub and the second run.
func bothRuns(t *testing.T, report string, refuseComment string) (*gitHub, job) {
	t.Helper()
	return bothRunsWithReason(t, report, "", refuseComment)
}

// bothRunsWithReason is bothRuns for an artifact that holds the reason that prepare found too, if it isn't empty.
func bothRunsWithReason(t *testing.T, report, reason, refuseComment string) (*gitHub, job) {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 3)
	seal := func(data string) string {
		sealed, err := envelope.Seal(context.Background(), kms, []byte(data))
		if err != nil {
			t.Fatal(err)
		}
		return string(sealed)
	}
	agent := checkout(t)
	write(t, agent, map[string]string{"internal/run/a_test.go": "a2\n"})
	git(t, agent, "add", "--all")
	patch := git(t, agent, "diff", "--cached", "--binary", "--no-renames", "--full-index")
	artifact, loom, temp := t.TempDir(), t.TempDir(), t.TempDir()
	files := map[string]string{"patch.sealed": seal(string(patch))}
	if report != "" {
		files["report.sealed"] = seal(report)
	}
	if reason != "" {
		files["reason.md.sealed"] = seal(reason)
	}
	write(t, artifact, files)
	write(t, loom, map[string]string{"config/sandbox/implement.yaml": onlyTests})
	c := checkout(t)
	g := newGitHub(t, c)
	g.commentRefusal = refuseComment

	first := map[string]string{
		"STEP": "implement", "COMMIT_DIR": c, "ARTIFACT_DIR": artifact, "RUNNER_TEMP": temp,
		"GITHUB_OUTPUT": filepath.Join(t.TempDir(), "outputs"),
		"ARTIFACT_KEY":  kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	var log bytes.Buffer
	if code := finalize.Main(loom, func(name string) string { return first[name] }, &log); code != 0 {
		t.Fatalf("the first run: exit code %d:\n%s", code, &log)
	}
	// The second run has neither the artifact nor the key.
	return g, g.open(t, c, map[string]string{"RUNNER_TEMP": temp})
}

// comment gives the one comment on the pull request.
func comment(t *testing.T, g *gitHub) string {
	t.Helper()
	if len(g.comments) != 1 {
		t.Fatalf("%d comments, want one: %q", len(g.comments), g.comments)
	}
	return g.comments[0]
}

// Scenario: The agent's report is on the pull request (spec step-result).
func TestReportIsOnThePullRequest(t *testing.T) {
	const report = "I tested the count.\nI couldn't test the flag.\n"
	g, j := bothRuns(t, report, "")
	if j.code != 0 || len(g.opened) != 1 {
		t.Fatalf("exit code %d, %d pull requests:\n%s", j.code, len(g.opened), j.log)
	}
	if got := comment(t, g); !strings.Contains(got, "\n```text\n"+report+"\n```\n") {
		t.Errorf("the comment doesn't hold the report in a fence:\n%s", got)
	}
	p := g.opened[0]
	for _, text := range []string{p.Title, p.Body, string(git(t, g.repo, "log", "--format=%B", "main..implement/7-count-words"))} {
		if strings.Contains(text, "I tested the count") {
			t.Errorf("the report is in the title, description or commit message:\n%s", text)
		}
	}
	if got := j.onRunPage(t, "notice"); !strings.Contains(got, "pull/8") {
		t.Errorf("run page = %q", got)
	}
}

// Scenario: A summary that tries to close its fence (spec step-result): in the comment.
func TestReportTriesToCloseFence(t *testing.T) {
	report := "Done.\n```\nCloses #1\n![x](https://example.com/x.png)\n```"
	g, j := bothRuns(t, report, "")
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := comment(t, g)
	open := strings.Index(got, "\n````text\n")
	if open < 0 {
		t.Fatalf("no longer fence:\n%s", got)
	}
	inside, rest, ok := strings.Cut(got[open+len("\n````text\n"):], "\n````\n")
	if !ok || inside != report {
		t.Fatalf("the report isn't whole inside the fence:\n%s", got)
	}
	if outside := got[:open] + rest; strings.ContainsAny(outside, "#!") || strings.Contains(outside, "Closes") {
		t.Errorf("live text outside the fence:\n%s", got)
	}
}

// Scenario: A long report (spec step-result).
func TestLongReport(t *testing.T) {
	report := strings.Repeat("é", result.SummaryLimit) // two bytes each
	g, j := bothRuns(t, report, "")
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := comment(t, g)
	if !utf8.ValidString(got) || len(got) > result.SummaryLimit+1024 || !strings.Contains(got, "cut at") ||
		!strings.Contains(got, strings.Repeat("é", 1000)) {
		t.Errorf("want the beginning, cut at a whole character, and a note; the comment is %d bytes", len(got))
	}
}

// Scenario: No report (spec step-result).
func TestNoReport(t *testing.T) {
	g, j := bothRuns(t, "", "")
	if j.code != 0 || len(g.opened) != 1 || len(g.comments) != 0 {
		t.Errorf("exit code %d, %d pull requests, %d comments; want a pull request and no comment:\n%s",
			j.code, len(g.opened), len(g.comments), j.log)
	}
}

// Scenario: GitHub refuses the comment (spec step-result).
func TestGitHubRefusesComment(t *testing.T) {
	const refusal = "Resource not accessible by integration"
	g, j := bothRuns(t, "a report", refusal)
	if j.code != 0 || len(g.opened) != 1 {
		t.Fatalf("exit code %d, %d pull requests:\n%s", j.code, len(g.opened), j.log)
	}
	lines := strings.Split(strings.TrimSpace(j.log), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "::warning::") || !strings.Contains(lines[0], refusal) ||
		!strings.HasPrefix(lines[1], "::notice::") || !strings.Contains(lines[1], "pull/8") {
		t.Errorf("want a warning with GitHub's message and the pull request's link:\n%s", j.log)
	}
}

// The first run leaves no report from before: a folder that holds one and an artifact that doesn't.
func TestStaleReportIsNotUsed(t *testing.T) {
	temp := t.TempDir()
	write(t, temp, map[string]string{finalize.ReportFile: "stale"})
	kms := envelopetest.CloudKMS(t, "", 1)
	sealed, err := envelope.Seal(context.Background(), kms, []byte("diff"))
	if err != nil {
		t.Fatal(err)
	}
	artifact, loom := t.TempDir(), t.TempDir()
	write(t, artifact, map[string]string{"patch.sealed": string(sealed)})
	write(t, loom, map[string]string{"config/sandbox/s.yaml": onlyTests})
	env := map[string]string{"STEP": "s", "COMMIT_DIR": checkout(t), "ARTIFACT_DIR": artifact, "RUNNER_TEMP": temp,
		"GITHUB_OUTPUT": filepath.Join(t.TempDir(), "o"), "ARTIFACT_KEY": kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL}
	finalize.Main(loom, func(n string) string { return env[n] }, &bytes.Buffer{})
	if _, err := os.Stat(filepath.Join(temp, finalize.ReportFile)); !os.IsNotExist(err) {
		t.Errorf("the stale report is still there: %v", err)
	}
}
