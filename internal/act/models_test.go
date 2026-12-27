package act_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	fellBack  = `{"type":"system","subtype":"model_refusal_fallback","original_model":"claude-sonnet-5-5","fallback_model":"claude-sonnet-5"}`
	sentence  = "After a refusal, claude-sonnet-5 went on with the work of claude-sonnet-5-5."
	oneModel  = `{"type":"result","subtype":"success","is_error":false,"modelUsage":{"claude-sonnet-5-5":{}},"result":"the agent's report"}`
	twoModels = `{"type":"result","subtype":"success","is_error":false,"modelUsage":{"claude-sonnet-5-5":{},"claude-sonnet-5":{}},"result":"the agent's report"}`
	noReport  = `{"type":"result","subtype":"success","is_error":false,"modelUsage":{"claude-sonnet-5":{},"claude-sonnet-5-5":{}}}`
)

// lines gives the lines of the log that start with prefix.
func lines(log, prefix string) []string {
	var got []string
	for line := range strings.Lines(log) {
		if strings.HasPrefix(line, prefix) {
			got = append(got, strings.TrimSuffix(line, "\n"))
		}
	}
	return got
}

// Scenario: One model (spec agent-sandbox).
func TestOneModel(t *testing.T) {
	t.Setenv("LAST_LINE", oneModel)
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := lines(j.log, "::notice title=Models"); len(got) != 1 || !strings.HasSuffix(got[0], "::claude-sonnet-5-5") {
		t.Errorf("the run page names %q", got)
	}
	if got := lines(j.log, "::warning"); len(got) != 0 {
		t.Errorf("warnings: %q", got)
	}
	if got := handedBackFile(t, j, "report.sealed"); got != "the agent's report" {
		t.Errorf("report = %q", got)
	}
}

// Scenario: Another model went on (spec agent-sandbox).
func TestAnotherModelWentOn(t *testing.T) {
	t.Setenv("EARLIER_LINES", fellBack)
	t.Setenv("LAST_LINE", twoModels)
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := lines(j.log, "::warning")
	if len(got) != 1 || !strings.Contains(got[0], sentence) {
		t.Errorf("warnings = %q", got)
	}
	if got := handedBackFile(t, j, "report.sealed"); got != sentence+"\n\nthe agent's report" {
		t.Errorf("report = %q", got)
	}
	if p := handedBackFile(t, j, "patch.sealed"); !strings.Contains(p, "+++ b/notes/todo.txt") {
		t.Errorf("patch = %q", p)
	}
}

// Scenario: Another model went on, and there is no report (spec agent-sandbox).
func TestAnotherModelWentOnWithoutReport(t *testing.T) {
	t.Setenv("EARLIER_LINES", fellBack)
	t.Setenv("LAST_LINE", noReport)
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := handedBackFile(t, j, "report.sealed"); got != sentence {
		t.Errorf("report = %q", got)
	}
}

// Scenario: Two models without a refusal (spec agent-sandbox).
func TestTwoModelsWithoutRefusal(t *testing.T) {
	for name, earlier := range map[string]string{
		"nothing":    "",
		"no switch":  `{"type":"system","subtype":"model_refusal_no_fallback","original_model":"claude-sonnet-5-5"}`,
		"other line": `{"type":"system","subtype":"init"}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("EARLIER_LINES", earlier)
			t.Setenv("LAST_LINE", twoModels)
			j := run(t, nil)
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			got := lines(j.log, "::notice title=Models")
			if len(got) != 1 || !strings.HasSuffix(got[0], "::claude-sonnet-5, claude-sonnet-5-5") {
				t.Errorf("the run page names %q", got)
			}
			if w := lines(j.log, "::warning"); len(w) != 0 {
				t.Errorf("warnings: %q", w)
			}
			if got := handedBackFile(t, j, "report.sealed"); got != "the agent's report" {
				t.Errorf("report = %q", got)
			}
		})
	}
}

// Scenario: The other model fails too (spec agent-sandbox).
func TestOtherModelFailsToo(t *testing.T) {
	t.Setenv("EARLIER_LINES", fellBack)
	t.Setenv("LAST_LINE", maxTurns)
	t.Setenv("EXIT", "1")
	j := run(t, nil)
	if j.code == 0 {
		t.Fatalf("the job succeeded:\n%s", j.log)
	}
	if got := lines(j.log, "::warning"); len(got) != 1 || !strings.Contains(got[0], sentence) {
		t.Errorf("warnings = %q", got)
	}
	if _, err := os.Stat(filepath.Join(j.upload, "report.sealed")); !os.IsNotExist(err) {
		t.Errorf("the job uploads a report: %v", err)
	}
}

// A name that could carry a command or a link is not used.
func TestOddModelNameIsLeftOut(t *testing.T) {
	t.Setenv("EARLIER_LINES", `{"type":"system","subtype":"model_refusal_fallback","original_model":"a\n::add-mask::x","fallback_model":"b c"}`)
	t.Setenv("LAST_LINE", `{"type":"result","is_error":false,"modelUsage":{"x y":{}},"result":"r"}`)
	j := run(t, nil)
	if got := lines(j.log, "::warning"); len(got) != 0 {
		t.Errorf("warnings: %q", got)
	}
	if got := handedBackFile(t, j, "report.sealed"); got != "r" {
		t.Errorf("report = %q", got)
	}
}
