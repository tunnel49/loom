package finalize_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/finalize"
)

// handedBack runs the finalize job for step, as loom's main defines it, with the agent's patch for changes and its
// report, none if report is nil, and gives the job and what it left in the upload folder.
func handedBack(t *testing.T, step string, changes map[string]string, report *string) (job, string) {
	t.Helper()
	agent := checkout(t)
	write(t, agent, changes)
	git(t, agent, "add", "--all")
	patch := git(t, agent, "diff", "--cached", "--binary", "--no-renames", "--full-index")
	definition, err := os.ReadFile("../../config/sandbox/" + step + ".yaml")
	if err != nil {
		t.Fatal(err)
	}
	kms := envelopetest.CloudKMS(t, "", 2)
	seal := func(b []byte) string {
		sealed, err := envelope.Seal(context.Background(), kms, b)
		if err != nil {
			t.Fatal(err)
		}
		return string(sealed)
	}
	loom, artifact, upload := t.TempDir(), t.TempDir(), t.TempDir()
	write(t, loom, map[string]string{"config/sandbox/" + step + ".yaml": string(definition)})
	write(t, artifact, map[string]string{"patch.sealed": seal(patch)})
	if report != nil {
		write(t, artifact, map[string]string{"report.sealed": seal([]byte(*report))})
	}
	env := map[string]string{
		"STEP": step, "COMMIT_DIR": checkout(t), "ARTIFACT_DIR": artifact, "RUNNER_TEMP": t.TempDir(), "UPLOAD_DIR": upload,
		"GITHUB_OUTPUT": filepath.Join(t.TempDir(), "outputs"),
		"ARTIFACT_KEY":  kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	var log bytes.Buffer
	code := finalize.Main(loom, func(name string) string { return env[name] }, &log)
	got := "(none)"
	if data, err := os.ReadFile(filepath.Join(upload, "no-change.json")); err == nil {
		got = string(data)
	} else if !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return job{code: code, log: log.String()}, got
}

// Scenario: The agent's reason is handed on (spec step-result).
func TestTheAgentsReasonIsHandedOn(t *testing.T) {
	report := "The Task takes two changes."
	j, got := handedBack(t, "propose", nil, &report)
	if m := j.onRunPage(t, "error"); j.code == 0 || !strings.Contains(m, "the patch changes nothing") {
		t.Errorf("exit code %d, run page %q; want a failure that says the patch changes nothing", j.code, m)
	}
	if want := `{"reason":"The Task takes two changes."}` + "\n"; got != want {
		t.Errorf("no-change.json is %q, want %q", got, want)
	}
}

// Scenario: No reason to hand on (spec step-result): no report, or a patch that is rejected.
func TestNoReasonToHandOn(t *testing.T) {
	report := "The Task takes two changes."
	rejected := map[string]string{
		"openspec/changes/count-words/proposal.md": "a\n", "openspec/changes/count-lines/proposal.md": "b\n",
	}
	for name, c := range map[string]struct {
		changes map[string]string
		report  *string
		failure string
	}{
		"no report":       {nil, nil, "the patch changes nothing"},
		"an empty report": {nil, new(string), "the patch changes nothing"},
		"rejected":        {rejected, &report, "count-lines"},
	} {
		t.Run(name, func(t *testing.T) {
			j, got := handedBack(t, "propose", c.changes, c.report)
			if m := j.onRunPage(t, "error"); j.code == 0 || !strings.Contains(m, c.failure) || got != "(none)" {
				t.Errorf("exit code %d, run page %q, no-change.json %q; want a failure that says %q and no file", j.code, m, got, c.failure)
			}
		})
	}
}

// Scenario: Another step changes nothing (spec step-result).
func TestAnotherStepChangesNothing(t *testing.T) {
	report := "The Task takes two changes."
	j, got := handedBack(t, "implement", nil, &report)
	if m := j.onRunPage(t, "error"); j.code == 0 || !strings.Contains(m, "the patch changes nothing") || got != "(none)" {
		t.Errorf("exit code %d, run page %q, no-change.json %q; want a failure that says the patch changes nothing, and no file", j.code, m, got)
	}
}
