package prepare_test

import (
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

// Scenario: An issue that names a change too (spec record-step).
func TestRecordForAnIssueThatNamesAChange(t *testing.T) {
	for name, files := range map[string]map[string]string{"in the commit": countWords, "not there": {"internal/run.go": "package run\n"}} {
		t.Run(name, func(t *testing.T) {
			kms := envelopetest.CloudKMS(t, "", 0)
			j := runOn(t, kms, stepsFile, files, map[string]string{
				"STEP": "record", "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
				"GITHUB_API_URL": githubtest.GitHub(t, naming("count-words"), map[string]string{"ada": "admin"}),
			})
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			want := "The issue to work on, tunnel49/loom-e2e#7:\n\n# Count words\n\n" + naming("count-words").Body + "\n"
			if got := string(open(t, kms, j, "issue.md.sealed")); got != want {
				t.Errorf("handed on %q, want %q", got, want)
			}
			if _, ok := j.upload["change.md.sealed"]; ok {
				t.Error("prepare handed on a change")
			}
		})
	}
}
