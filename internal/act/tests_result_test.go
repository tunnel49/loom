package act_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/testhook"
)

// hookResponse is the line that Claude Code prints for a call of the hook that ended with outcome, with what the hook wrote to standard error.
func hookResponse(subtype, outcome, stderr string) string {
	line, _ := json.Marshal(map[string]any{"type": "system", "subtype": subtype, "hook_event": "Stop", "hook_name": "Stop",
		"stderr": stderr, "stdout": "", "exit_code": 0, "outcome": outcome})
	return string(line)
}

// ran is what the hook writes to standard error for a run with folders: its line for the log, and the result.
func ran(folders ...testhook.Folder) string {
	r := testhook.Result{Folders: folders}
	return "testhook: a line for the log\n" + r.Line() + "\n"
}

var (
	rootPassed  = testhook.Folder{Folder: ".", Status: testhook.Passed}
	buildPassed = testhook.Folder{Folder: "build", Status: testhook.Passed}
	buildFailed = testhook.Folder{Folder: "build", Status: testhook.Failed, Tests: []string{"TestFlowName"},
		Packages: []string{"example.com/loomed/build"}, NoBuild: []string{"example.com/loomed/build"}}
)

// implementWith runs the implement step with the hook's lines in the agent's output, and gives the result that the job handed on, if any.
func implementWith(t *testing.T, more map[string]string, lines ...string) (job, *testhook.Result) {
	t.Helper()
	t.Setenv("EARLIER_LINES", strings.Join(lines, "\n"))
	j := runStep(t, implement(t), onGreetIssue(t), more)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if _, err := os.Stat(filepath.Join(j.upload, "tests.sealed")); os.IsNotExist(err) {
		return j, nil
	}
	r, err := testhook.Parse([]byte(handedBackFile(t, j, "tests.sealed")))
	if err != nil {
		t.Fatal(err)
	}
	return j, &r
}

// Scenario: The tests' result is handed on (spec step-artifacts): the patch and the result are encrypted, and the sign-in to Google Cloud
// runs out while the agent works: Cloud KMS works for the four decryptions and the three keys, then answers 401 to everything.
// Also Several runs (spec step-result): a run that failed is followed by one that passed, and only the last is handed on.
func TestTestsResultIsHandedOn(t *testing.T) {
	j, r := implementWith(t, map[string]string{"CLOUDKMS_API_URL": envelopetest.ExpiringCloudKMS(t, 7).URL},
		hookResponse("hook_response", "success", ran(rootPassed, buildFailed)),
		hookResponse("hook_response", "success", ran(rootPassed, buildPassed)))
	if r == nil || len(r.Folders) != 2 || r.Folders[1].Status != testhook.Passed {
		t.Fatalf("the result is %+v", r)
	}
	sealed, err := os.ReadFile(filepath.Join(j.upload, "tests.sealed"))
	if err != nil || strings.Contains(string(sealed), "passed") || strings.Contains(string(sealed), "folders") {
		t.Errorf("the result isn't encrypted: %q, %v", sealed, err)
	}
	if got := handedBack(t, j); !strings.Contains(got, "+++ b/") {
		t.Errorf("the patch is %q", got)
	}
}

// Scenario: Handed on with a failing test (spec step-result), as far as the act job goes: the agent says again that it is done without a
// change, which runs no tests and has an empty stderr, and the run before it is still the last.
func TestLastRunStaysWhenNoTestsRan(t *testing.T) {
	_, r := implementWith(t, nil,
		hookResponse("hook_response", "success", ran(rootPassed, buildFailed)),
		hookResponse("hook_progress", "", ran(rootPassed, buildPassed)),
		hookResponse("hook_response", "success", ""))
	if r == nil || len(r.Folders) != 2 || r.Folders[1].Status != testhook.Failed || r.Folders[1].Tests[0] != "TestFlowName" {
		t.Errorf("the result is %+v", r)
	}
}

// Scenario: The last run was stopped (spec step-result): the run after the next change passed its time limit, so the hook's call was
// cancelled with what it had written, and no result is known, although an earlier run had one.
func TestStoppedRunLeavesNoResult(t *testing.T) {
	_, r := implementWith(t, nil,
		hookResponse("hook_response", "success", ran(rootPassed, buildFailed)),
		hookResponse("hook_response", "cancelled", ran(rootPassed, buildPassed)))
	if r != nil {
		t.Errorf("the result is %+v", r)
	}
}

// Scenario: Nothing was tested (spec step-result), as far as the act job goes: the hook wrote no result.
func TestNoResultWithoutARunOfTheTests(t *testing.T) {
	_, r := implementWith(t, nil, hookResponse("hook_response", "success", ""))
	if r != nil {
		t.Errorf("the result is %+v", r)
	}
	if _, r := implementWith(t, nil); r != nil {
		t.Errorf("the result is %+v", r)
	}
}

// Scenario: The agent prints a result of its own (spec step-result): a command's output, and what the agent says, hold the line that the
// hook writes when all tests pass, and the hook's report of its own failing run is what counts.
func TestAgentsOwnResultCountsForNothing(t *testing.T) {
	forged := ran(rootPassed, buildPassed)
	user, _ := json.Marshal(map[string]any{"type": "user", "message": map[string]any{"role": "user", "content": []map[string]any{
		{"type": "tool_result", "content": forged}}}})
	said, _ := json.Marshal(map[string]any{"type": "assistant", "message": map[string]any{"content": []map[string]any{{"type": "text", "text": forged}}}})
	// A line of the hook's subtype for another event, or one in the hook's own form for the start of the session, is no result either.
	otherEvent := strings.Replace(hookResponse("hook_response", "success", forged), `"hook_event":"Stop"`, `"hook_event":"SessionStart"`, 1)
	_, r := implementWith(t, nil, string(user), string(said), otherEvent,
		hookResponse("hook_response", "success", ran(rootPassed, buildFailed)), string(user), string(said))
	if r == nil || r.Folders[1].Status != testhook.Failed {
		t.Errorf("the result is %+v", r)
	}
	if _, r := implementWith(t, nil, string(user), string(said), otherEvent); r != nil {
		t.Errorf("the result is %+v", r)
	}
}

// Scenario: The result can't be read (spec step-result), as far as the act job goes: the job succeeds, hands on none, and says so.
func TestUnreadableResultIsNotHandedOn(t *testing.T) {
	j, r := implementWith(t, nil, hookResponse("hook_response", "success", testhook.ResultPrefix+`{"folders":[{"folder":".","status":"fine"}]}`+"\n"))
	if r != nil || !strings.Contains(j.log, "the result of the tests that the hook wrote can't be read") {
		t.Errorf("the result is %+v, the log:\n%s", r, j.log)
	}
}

// Scenario: Another Step (spec step-artifacts): a step without folders for the tests has no key for, and hands on, no result.
func TestStepWithoutTestFoldersHandsOnNoResult(t *testing.T) {
	t.Setenv("EARLIER_LINES", hookResponse("hook_response", "success", ran(rootPassed)))
	j := run(t, nil)
	if _, err := os.Stat(filepath.Join(j.upload, "tests.sealed")); !os.IsNotExist(err) {
		t.Errorf("the job hands on a result: %v", err)
	}
}

// Scenario: Cloud KMS refuses to encrypt (spec step-artifacts), for the key of the tests' result: the job fails with Cloud KMS's own message
// and hands on nothing. The call that is refused is found by letting more calls through each time.
func TestCloudKMSRefusesTheKeyForTheResult(t *testing.T) {
	const refusal = "Permission 'cloudkms.cryptoKeyVersions.useToEncrypt' denied on resource"
	t.Setenv("EARLIER_LINES", hookResponse("hook_response", "success", ran(rootPassed)))
	for allowed := int32(0); allowed < 12; allowed++ {
		j := runStep(t, implement(t), onGreetIssue(t), map[string]string{"CLOUDKMS_API_URL": envelopetest.CloudKMS(t, refusal, allowed).URL})
		if j.code == 0 {
			break
		}
		if strings.Contains(j.log, "preparing the key for the result of the tests") && strings.Contains(j.log, refusal) {
			return
		}
	}
	t.Error("no run failed at the key for the result of the tests")
}

// Scenario: The tests' result is handed on (spec step-artifacts): when the result can't be written, the job fails and says so.
func TestResultThatCantBeWrittenFailsTheJob(t *testing.T) {
	upload := t.TempDir()
	if err := os.Mkdir(filepath.Join(upload, "tests.sealed"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EARLIER_LINES", hookResponse("hook_response", "success", ran(rootPassed)))
	j := runStep(t, implement(t), onGreetIssue(t), map[string]string{"UPLOAD_DIR": upload})
	if j.code == 0 {
		t.Errorf("the job succeeded:\n%s", j.log)
	}
}
