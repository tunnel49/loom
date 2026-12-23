package act_test

import (
	"strings"
	"testing"
)

const (
	finished = `{"type":"result","subtype":"success","is_error":false,"num_turns":15,"duration_ms":245288,"total_cost_usd":0.2376139,"usage":{"input_tokens":26,"cache_creation_input_tokens":21787,"cache_read_input_tokens":206039,"output_tokens":12981},"result":"the agent's secret report"}`
	figures  = "::notice::The agent took 15 turns, 245 seconds, 21,813 input tokens and 206,039 read from the cache, 12,981 output tokens, $0.24 at list price."
)

func notices(log string) []string {
	var found []string
	for _, line := range acted(log) {
		if strings.HasPrefix(line, "::notice::") {
			found = append(found, line)
		}
	}
	return found
}

// Scenario: An agent that finished (spec agent-sandbox).
func TestAgentThatFinished(t *testing.T) {
	t.Setenv("CLAUDE_LAST", finished)
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("the job failed:\n%s", j.log)
	}
	if got := notices(j.log); len(got) != 1 || got[0] != figures {
		t.Errorf("notices = %q, want only %q", got, figures)
	}
	if strings.Contains(strings.Join(acted(j.log), "\n"), "secret report") {
		t.Errorf("the agent's report is on the run page:\n%s", j.log)
	}
	// Case 1.5: all that Claude Code printed is in the log, unchanged.
	if !strings.Contains(j.log, finished+"\n") {
		t.Errorf("Claude Code's last line is not in the log as printed:\n%s", j.log)
	}
}

// Scenario: An agent that failed (spec agent-sandbox).
func TestAgentThatFailed(t *testing.T) {
	for name, tc := range map[string]struct{ last, reason string }{
		"limit of turns": {`{"type":"result","subtype":"error_max_turns","is_error":true,"num_turns":61,"duration_ms":1000,"total_cost_usd":1.5,"usage":{"input_tokens":1,"cache_read_input_tokens":2,"output_tokens":3},"errors":["Reached maximum number of turns (60)"]}`,
			"Reached maximum number of turns (60)"},
		"refused": {`{"type":"result","subtype":"success","is_error":true,"num_turns":1,"duration_ms":1000,"total_cost_usd":0,"usage":{"input_tokens":1},"result":"Failed to authenticate. API Error: 401 Invalid bearer token"}`,
			"Failed to authenticate. API Error: 401 Invalid bearer token"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("CLAUDE_LAST", tc.last)
			t.Setenv("CLAUDE_EXIT", "1")
			j := run(t, nil)
			if j.code == 0 {
				t.Error("the job succeeded")
			}
			if want := "::error::act: the step's command: exit status 1: " + tc.reason; !strings.Contains(j.log, want+"\n") {
				t.Errorf("the log lacks the error %q:\n%s", want, j.log)
			}
			if got := notices(j.log); len(got) != 1 || !strings.Contains(got[0], "turns") {
				t.Errorf("want the figures in one notice: %q", got)
			}
		})
	}
}

// Scenario: A reason of several lines (spec agent-sandbox).
func TestReasonOfSeveralLines(t *testing.T) {
	t.Setenv("CLAUDE_LAST", `{"type":"result","subtype":"error_during_execution","is_error":true,"num_turns":2,"errors":["first","::add-mask::x","##[error]old","100% sure"]}`)
	t.Setenv("CLAUDE_EXIT", "1")
	j := run(t, nil)
	var errs []string
	for _, line := range acted(j.log) {
		if strings.HasPrefix(line, "::error::") {
			errs = append(errs, line)
			continue
		}
		if strings.Contains(line, "add-mask") || strings.Contains(line, "##[") {
			t.Errorf("the runner acts on %q", line)
		}
	}
	want := "::error::act: the step's command: exit status 1: first%0A::add-mask::x%0A# #[error]old%0A100%25 sure"
	if len(errs) != 1 || errs[0] != want {
		t.Errorf("errors = %q, want only %q", errs, want)
	}
}

// Scenario: No figures (spec agent-sandbox).
func TestNoFigures(t *testing.T) {
	for _, exit := range []string{"0", "1"} {
		t.Run("exit "+exit, func(t *testing.T) {
			t.Setenv("CLAUDE_LAST", "not json at all")
			t.Setenv("CLAUDE_EXIT", exit)
			j := run(t, nil)
			if (j.code == 0) != (exit == "0") {
				t.Errorf("the job's code = %d:\n%s", j.code, j.log)
			}
			if !strings.Contains(j.log, "Claude Code gave no figures for its run.\n") || len(notices(j.log)) != 0 {
				t.Errorf("want the log to say there are none:\n%s", j.log)
			}
			if exit == "1" && !strings.Contains(j.log, "::error::act: the step's command: exit status 1\n") {
				t.Errorf("want only the exit status:\n%s", j.log)
			}
		})
	}
}
