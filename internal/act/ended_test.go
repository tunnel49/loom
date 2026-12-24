package act_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
)

const (
	finished = `{"type":"result","subtype":"success","is_error":false,"num_turns":15,"duration_ms":245288,"total_cost_usd":0.2376139,` +
		`"usage":{"input_tokens":26,"cache_creation_input_tokens":21787,"cache_read_input_tokens":206039,"output_tokens":12981},` +
		`"result":"the agent's report"}`
	figures = `"num_turns":61,"duration_ms":245288,"total_cost_usd":0.2376139,` +
		`"usage":{"input_tokens":26,"cache_creation_input_tokens":21787,"cache_read_input_tokens":206039,"output_tokens":12981}`
	maxTurns = `{"type":"result","subtype":"error_max_turns","is_error":true,` + figures + `,"errors":["Reached maximum number of turns (60)"]}`
	refused  = `{"type":"result","subtype":"success","is_error":true,` + figures + `,"result":"Failed to authenticate. API Error: 401 Invalid bearer token"}`
	wantFigs = "15 turns, 245 seconds, 21,813 input tokens and 206,039 read from the cache, 12,981 output tokens, $0.24"
)

// notices gives the lines of the log that are notices.
func notices(log string) []string {
	var got []string
	for line := range strings.Lines(log) {
		if strings.HasPrefix(line, "::notice") {
			got = append(got, strings.TrimSuffix(line, "\n"))
		}
	}
	return got
}

// Scenario: An agent that finished (spec agent-sandbox).
func TestAgentThatFinished(t *testing.T) {
	t.Setenv("LAST_LINE", finished)
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := notices(j.log)
	if len(got) != 1 || !strings.Contains(got[0], wantFigs) || strings.Contains(got[0], "report") {
		t.Errorf("notices = %q, want one with %q and nothing of the report", got, wantFigs)
	}
	if !slices.Contains(acted(j.log), got[0]) {
		t.Errorf("the runner doesn't act on the notice:\n%s", j.log)
	}
}

// Scenario: An agent that failed (spec agent-sandbox).
func TestAgentThatFailed(t *testing.T) {
	for name, c := range map[string]struct{ line, reason string }{
		"limit of turns": {maxTurns, "Reached maximum number of turns (60)"},
		"refusal":        {refused, "Failed to authenticate. API Error: 401 Invalid bearer token"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("LAST_LINE", c.line)
			t.Setenv("EXIT", "1")
			j := run(t, nil)
			if j.code == 0 {
				t.Error("the job succeeded")
			}
			want := "::error::act: the step's command: exit status 1: Claude Code says: " + c.reason
			if !slices.Contains(acted(j.log), want) {
				t.Errorf("the runner doesn't act on %q:\n%s", want, j.log)
			}
			if got := notices(j.log); len(got) != 1 || !strings.Contains(got[0], "21,813 input tokens") {
				t.Errorf("notices = %q, want one with the figures", got)
			}
		})
	}
}

// Scenario: A reason of several lines (spec agent-sandbox).
func TestReasonOfSeveralLines(t *testing.T) {
	t.Setenv("LAST_LINE", `{"type":"result","is_error":true,"errors":["first 100%","::add-mask::secret","last"]}`)
	t.Setenv("EXIT", "1")
	j := run(t, nil)
	want := "::error::act: the step's command: exit status 1: Claude Code says: first 100%25%0A::add-mask::secret%0Alast"
	var errors []string
	for _, line := range acted(j.log) {
		if strings.HasPrefix(line, "::error::") {
			errors = append(errors, line)
		}
		if strings.HasPrefix(line, "::add-mask") {
			t.Errorf("the runner acts on %q", line)
		}
	}
	if !slices.Equal(errors, []string{want}) {
		t.Errorf("errors the runner acts on = %q, want %q", errors, want)
	}
}

// Scenario: No figures (spec agent-sandbox).
func TestNoFigures(t *testing.T) {
	for name, c := range map[string]struct {
		exit string
		code int
	}{"a command that succeeds": {"0", 0}, "one that fails": {"1", 1}} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("LAST_LINE", `{"type":"result","subtype":"success","is_error":false}`)
			t.Setenv("EXIT", c.exit)
			j := run(t, nil)
			if (j.code != 0) != (c.code != 0) {
				t.Errorf("exit code %d, want %d:\n%s", j.code, c.code, j.log)
			}
			if got := notices(j.log); len(got) != 0 {
				t.Errorf("notices = %q, want none", got)
			}
			if !strings.Contains(j.log, "gave no figures") {
				t.Errorf("the log doesn't say there are none:\n%s", j.log)
			}
		})
	}
}

// Case: everything that Claude Code prints is still in the job's log, unchanged (spec agent-sandbox).
func TestClaudesOutputStaysInTheLog(t *testing.T) {
	t.Setenv("LAST_LINE", maxTurns)
	t.Setenv("EXIT", "1")
	j := run(t, nil)
	for _, want := range []string{"told: " + instructions, "./README.md\n", maxTurns + "\n"} {
		if !strings.Contains(j.log, want) {
			t.Errorf("the log lacks %q:\n%s", want, j.log)
		}
	}
}

// Scenario: The agent's report is handed on (spec step-artifacts).
func TestReportIsHandedOn(t *testing.T) {
	t.Setenv("LAST_LINE", finished)
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	files, err := os.ReadDir(j.upload)
	if err != nil || len(files) != 2 {
		t.Fatalf("the job uploads %v, %v; want the patch and the report", files, err)
	}
	if got := handedBackFile(t, j, "report.sealed"); got != "the agent's report" {
		t.Errorf("report = %q", got)
	}
	if p := handedBackFile(t, j, "patch.sealed"); !strings.Contains(p, "+++ b/notes/todo.txt") {
		t.Errorf("patch = %q", p)
	}
}

// Scenario: The agent's report is handed on (spec step-artifacts), case: the agent left none, or failed.
func TestNoReportToHandOn(t *testing.T) {
	for name, line := range map[string]string{
		"no last line":  "",
		"empty result":  `{"type":"result","is_error":false,"result":"  \n"}`,
		"not a result":  `{"type":"assistant","result":"x"}`,
		"an error":      `{"type":"result","is_error":true,"result":"x"}`,
		"not even JSON": "x",
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("LAST_LINE", line)
			j := run(t, nil)
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			handedBack(t, j)
			if _, err := os.Stat(filepath.Join(j.upload, "report.sealed")); !os.IsNotExist(err) {
				t.Errorf("the job uploads a report: %v", err)
			}
		})
	}
}

// Scenario: Cloud KMS refuses before the agent starts (spec step-artifacts), case: the report's key.
func TestCloudKMSRefusesToWrapTheReportsKey(t *testing.T) {
	const refusal = "Permission denied on the key"
	t.Setenv("LAST_LINE", finished)
	// Four decryptions, the patch's key, then the report's.
	j := run(t, map[string]string{"CLOUDKMS_API_URL": envelopetest.CloudKMS(t, refusal, 5).URL})
	if files, err := os.ReadDir(j.upload); j.code == 0 || err != nil || len(files) > 0 || !strings.Contains(j.log, refusal) ||
		strings.Contains(j.calls, "podman run ") {
		t.Errorf("exit code %d, uploads %v, %v; want a failure before the agent, Cloud KMS's message and nothing uploaded:\n%s\n%s",
			j.code, files, err, j.log, j.calls)
	}
}

// Scenario: The sign-in runs out while the agent works (spec step-artifacts). Cloud KMS works for the four
// decryptions and the two keys, then answers 401 to everything.
func TestSignInRunsOutWhileTheAgentWorks(t *testing.T) {
	t.Setenv("LAST_LINE", finished)
	j := run(t, map[string]string{"CLOUDKMS_API_URL": envelopetest.ExpiringCloudKMS(t, 6).URL})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := handedBackFile(t, j, "report.sealed"); got != "the agent's report" {
		t.Errorf("report = %q", got)
	}
	if p := handedBackFile(t, j, "patch.sealed"); !strings.Contains(p, "+++ b/notes/todo.txt") {
		t.Errorf("patch = %q", p)
	}
}

// Case: the patch and the report are encrypted with two different data keys (spec step-artifacts).
func TestPatchAndReportHaveTheirOwnKeys(t *testing.T) {
	t.Setenv("LAST_LINE", finished)
	j := run(t, nil)
	wrapped := func(name string) string {
		sealed, err := os.ReadFile(filepath.Join(j.upload, name))
		if err != nil {
			t.Fatal(err)
		}
		n := int(sealed[8])<<8 | int(sealed[9])
		return string(sealed[10 : 10+n])
	}
	if wrapped("patch.sealed") == wrapped("report.sealed") {
		t.Error("the patch and the report have the same wrapped data key")
	}
}
