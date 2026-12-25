package act_test

import (
	"slices"
	"strings"
	"testing"
)

func event(windows string) string {
	return `{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","unifiedWindows":{` + windows + `}}}`
}

const (
	five  = `"five_hour":{"utilization":0.29,"resetsAt":1798060800,"status":"allowed"}`
	week  = `"seven_day":{"utilization":0.71,"resetsAt":1798264800,"status":"allowed"}`
	fiveS = "5-hour limit: 29%25 used, resets 2026-12-23 21:20 UTC"
	weekS = "weekly limit: 71%25 used, resets 2026-12-26 06:00 UTC"
)

// limitNotices gives the notices about the limits, which the runner acts on.
func limitNotices(log string) []string {
	var got []string
	for _, l := range acted(log) {
		if strings.HasPrefix(l, "::notice title=Claude's limits::") {
			got = append(got, l)
		}
	}
	return got
}

// Scenario: Both limits (spec agent-sandbox).
func TestBothLimits(t *testing.T) {
	t.Setenv("EARLIER_LINES", event(five+","+week))
	t.Setenv("LAST_LINE", finished)
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	want := "::notice title=Claude's limits::" + fiveS + "; " + weekS
	if got := limitNotices(j.log); !slices.Equal(got, []string{want}) {
		t.Errorf("notices = %q, want %q", got, want)
	}
	if n := notices(j.log); len(n) != 2 {
		t.Errorf("notices = %q, want the limits and the figures", n)
	}
}

// Scenario: Limits given more than once (spec agent-sandbox).
func TestLimitsGivenMoreThanOnce(t *testing.T) {
	older := event(`"five_hour":{"utilization":0.05,"resetsAt":1798000000},"seven_day":{"utilization":0.5,"resetsAt":1798100000}`)
	t.Setenv("EARLIER_LINES", older+"\n"+event(five+","+week))
	j := run(t, nil)
	want := "::notice title=Claude's limits::" + fiveS + "; " + weekS
	if got := limitNotices(j.log); j.code != 0 || !slices.Equal(got, []string{want}) {
		t.Errorf("exit code %d, notices = %q, want %q", j.code, got, want)
	}
}

// Scenario: Limits of a failed agent (spec agent-sandbox).
func TestLimitsOfAFailedAgent(t *testing.T) {
	t.Setenv("EARLIER_LINES", event(five+","+week))
	t.Setenv("EXIT", "1")
	j := run(t, nil)
	want := "::notice title=Claude's limits::" + fiveS + "; " + weekS
	if got := limitNotices(j.log); j.code == 0 || !slices.Equal(got, []string{want}) {
		t.Errorf("exit code %d, notices = %q, want %q", j.code, got, want)
	}
}

// Scenario: One limit only (spec agent-sandbox).
func TestOneLimitOnly(t *testing.T) {
	for name, c := range map[string]struct{ window, want, other string }{
		"5-hour": {five, fiveS, "weekly"},
		"weekly": {week, weekS, "5-hour"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("EARLIER_LINES", event(c.window))
			j := run(t, nil)
			got := limitNotices(j.log)
			if j.code != 0 || !slices.Equal(got, []string{"::notice title=Claude's limits::" + c.want}) || strings.Contains(got[0], c.other) {
				t.Errorf("exit code %d, notices = %q, want only %q", j.code, got, c.want)
			}
		})
	}
}

// Scenario: No limits (spec agent-sandbox).
func TestNoLimits(t *testing.T) {
	for name, line := range map[string]string{
		"no such line":           "",
		"a line without the two": event(`"other":{"utilization":0.1,"resetsAt":1798060800}`),
		"no windows at all":      `{"type":"rate_limit_event","rate_limit_info":{"status":"allowed"}}`,
		"a figure not a number":  event(`"five_hour":{"utilization":"a lot","resetsAt":1798060800},"seven_day":{"utilization":0.7,"resetsAt":"soon"}`),
		"a line not JSON":        `{"type":"rate_limit_event",`,
	} {
		for _, exit := range []string{"0", "1"} {
			t.Run(name+" exit "+exit, func(t *testing.T) {
				t.Setenv("EARLIER_LINES", line)
				t.Setenv("EXIT", exit)
				j := run(t, nil)
				if (j.code != 0) != (exit != "0") {
					t.Errorf("exit code %d with status %s:\n%s", j.code, exit, j.log)
				}
				if got := limitNotices(j.log); len(got) != 0 {
					t.Errorf("notices = %q, want none", got)
				}
				if !strings.Contains(j.log, "gave no limits") {
					t.Errorf("the log doesn't say there are none:\n%s", j.log)
				}
			})
		}
	}
}

// Case: a line of the agent's own that quotes such an event inside its text isn't taken for one (spec agent-sandbox).
func TestQuotedEventIsNotOne(t *testing.T) {
	quoted := `{"type":"assistant","message":{"content":[{"type":"text","text":` +
		strings.ReplaceAll(`"`+strings.ReplaceAll(event(five+","+week), `"`, `\"`)+`"`, "\n", "") + `}]}}`
	t.Setenv("EARLIER_LINES", quoted)
	j := run(t, nil)
	if got := limitNotices(j.log); j.code != 0 || len(got) != 0 {
		t.Errorf("exit code %d, notices = %q, want none", j.code, got)
	}
}

// rejected is what Claude Code prints when the 5-hour limit stops it; 1798095600 is 2026-12-24T07:00:00Z.
func rejected(resets string) string {
	return `{"type":"rate_limit_event","rate_limit_info":{"status":"rejected"` + resets + `,"rateLimitType":"five_hour"}}`
}

const (
	usedUp      = "Claude's limit is used up"
	stoppedLine = `{"type":"result","subtype":"success","is_error":true,"result":"You've hit your limit"}`
)

// Scenario: The limit stops the agent (spec agent-sandbox).
func TestTheLimitStopsTheAgent(t *testing.T) {
	t.Setenv("EARLIER_LINES", rejected(`,"resetsAt":1798095600`))
	t.Setenv("LAST_LINE", stoppedLine)
	t.Setenv("EXIT", "1")
	j := run(t, nil)
	if j.code != 1 || !strings.Contains(j.log, usedUp+" until 2026-12-24T07:00:00Z.") ||
		!strings.Contains(j.log, "Claude Code says: You've hit your limit") {
		t.Errorf("exit code %d:\n%s", j.code, j.log)
	}
}

// Scenario: No time (spec agent-sandbox).
func TestNoTimeOfTheLimit(t *testing.T) {
	for name, resets := range map[string]string{"missing": "", "not a number": `,"resetsAt":"soon"`, "null": `,"resetsAt":null`} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("EARLIER_LINES", rejected(resets))
			t.Setenv("LAST_LINE", stoppedLine)
			t.Setenv("EXIT", "1")
			j := run(t, nil)
			if j.code != 1 || !strings.Contains(j.log, usedUp+".") || strings.Contains(j.log, usedUp+" until") {
				t.Errorf("exit code %d:\n%s", j.code, j.log)
			}
		})
	}
}

// Scenario: Extra usage pays (spec agent-sandbox).
func TestExtraUsagePays(t *testing.T) {
	t.Setenv("EARLIER_LINES", rejected(`,"resetsAt":1798095600,"isUsingOverage":true`))
	t.Setenv("LAST_LINE", `{"type":"result","subtype":"error_max_turns","is_error":true,"errors":["Reached maximum number of turns"]}`)
	t.Setenv("EXIT", "1")
	j := run(t, nil)
	if j.code != 1 || strings.Contains(j.log, usedUp) || !strings.Contains(j.log, "Reached maximum number of turns") {
		t.Errorf("exit code %d:\n%s", j.code, j.log)
	}
}

// Scenario: The agent goes on after a refusal (spec agent-sandbox).
func TestTheAgentGoesOnAfterARefusal(t *testing.T) {
	t.Setenv("EARLIER_LINES", rejected(`,"resetsAt":1798095600`)+"\n"+event(five))
	t.Setenv("LAST_LINE", stoppedLine)
	t.Setenv("EXIT", "1")
	j := run(t, nil)
	if j.code != 1 || strings.Contains(j.log, usedUp) {
		t.Errorf("exit code %d:\n%s", j.code, j.log)
	}
}

// Scenario: The agent finishes after a refusal (spec agent-sandbox).
func TestTheAgentFinishesAfterARefusal(t *testing.T) {
	t.Setenv("EARLIER_LINES", rejected(`,"resetsAt":1798095600`))
	t.Setenv("LAST_LINE", finished)
	j := run(t, nil)
	if j.code != 0 || strings.Contains(j.log, usedUp) {
		t.Errorf("exit code %d:\n%s", j.code, j.log)
	}
}

// Case: a line of the agent's own that quotes a refusal inside its text isn't taken for one (spec agent-sandbox).
func TestQuotedRefusalIsNotOne(t *testing.T) {
	text := strings.ReplaceAll(rejected(`,"resetsAt":1798095600`), `"`, `\"`)
	t.Setenv("EARLIER_LINES", `{"type":"assistant","message":{"content":[{"type":"text","text":"`+text+`"}]}}`)
	t.Setenv("LAST_LINE", stoppedLine)
	t.Setenv("EXIT", "1")
	j := run(t, nil)
	if j.code != 1 || strings.Contains(j.log, usedUp) {
		t.Errorf("exit code %d:\n%s", j.code, j.log)
	}
}
