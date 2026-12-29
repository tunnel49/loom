package finalize_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/finalize"
)

// recorded runs the job's part for a pull request that g opened for step in checkout c, with the files of a change
// in its commit, and gives the log, the exit code and the artifact's files.
func (g *gitHub) recorded(t *testing.T, c, step string, files map[string]string, more map[string]string) (job, map[string]string) {
	t.Helper()
	write(t, c, files)
	upload := t.TempDir()
	env := map[string]string{"STEP": step, "ISSUE": "652", "UPLOAD_DIR": upload, "ISSUE_TITLE": "Publish the recording", "REPOSITORY": "tunnel49/loom"}
	// The repository the stand-in has is loom-e2e: the pull request is opened there, and the request is for the name it has.
	opened := map[string]string{"STEP": step, "ISSUE": "652", "UPLOAD_DIR": upload, "ISSUE_TITLE": "Publish the recording"}
	git(t, c, "add", "--all")
	if j := g.open(t, c, opened); j.code != 0 {
		t.Fatalf("opening: exit code %d:\n%s", j.code, j.log)
	}
	env["REPOSITORY"], env["COMMIT_DIR"], env["GH_TOKEN"], env["GITHUB_API_URL"] = "tunnel49/loom-e2e", c, appToken, g.url
	for k, v := range more {
		env[k] = v
	}
	var log bytes.Buffer
	code := finalize.RequestRecording(func(name string) string { return env[name] }, &log)
	if strings.Contains(log.String(), appToken) {
		t.Errorf("the token is in the log:\n%s", &log)
	}
	return job{code: code, log: log.String()}, handedOn(t, upload)
}

var designed = map[string]string{
	"openspec/changes/publish-the-recording/proposal.md": "## Why\n", "openspec/changes/publish-the-recording/design.md": "A design.\n",
}

// Scenario: A proposal with a design (spec step-result).
func TestProposalWithDesignIsRecorded(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	j, files := g.recorded(t, c, "propose", designed, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	pushed := strings.TrimSpace(string(git(t, g.repo, "rev-parse", "propose/652-publish-the-recording")))
	if len(pushed) != 40 {
		t.Fatalf("the pushed commit %q is no SHA-1", pushed)
	}
	want := map[string]any{"event_type": "record-a-design", "client_payload": map[string]any{
		"repository": "loom-e2e", "issue": 652.0, "pull_request": 8.0, "title": "docs: words in a file are counted", "commit": pushed, "change": "publish-the-recording",
	}}
	if len(g.dispatches) != 1 || !reflect.DeepEqual(g.dispatches[0], want) {
		t.Errorf("GitHub got %v, want once %v", g.dispatches, want)
	}
	var got finalize.Recording
	if err := json.Unmarshal([]byte(files["recording.json"]), &got); err != nil || !got.Asked || got.Why != "" {
		t.Errorf("recording.json = %q (%v), want that it was asked for", files["recording.json"], err)
	}
	if strings.Contains(j.log, "::warning::") {
		t.Errorf("warning in the log:\n%s", j.log)
	}
}

// Scenario: A proposal without a design (spec step-result).
func TestProposalWithoutDesignIsNotRecorded(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	j, files := g.recorded(t, c, "propose", map[string]string{"openspec/changes/publish-the-recording/proposal.md": "## Why\n"}, nil)
	if _, there := files["recording.json"]; j.code != 0 || len(g.dispatches) != 0 || there || strings.Contains(j.log, "::warning::") {
		t.Errorf("exit code %d, %d requests, files %v, log:\n%s; want a success without request, file or warning", j.code, len(g.dispatches), files, j.log)
	}
}

// Scenario: GitHub refuses the request (spec step-result).
func TestRefusedRecordingIsAWarning(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	g.dispatchRefusal = "Not Found"
	j, files := g.recorded(t, c, "propose", designed, nil)
	var got finalize.Recording
	if err := json.Unmarshal([]byte(files["recording.json"]), &got); err != nil || got.Asked || !strings.Contains(got.Why, "Not Found") {
		t.Errorf("recording.json = %q (%v), want the message", files["recording.json"], err)
	}
	if w := j.onRunPage(t, "warning"); j.code != 0 || !strings.Contains(w, "Not Found") {
		t.Errorf("exit code %d, warning %q, want a success with the message", j.code, w)
	}
	if len(g.opened) != 1 {
		t.Errorf("%d pull requests", len(g.opened))
	}
}

// Scenario: GitHub refuses the request (spec step-result), case: GitHub can't be reached.
func TestUnreachableGitHubIsAWarning(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	j, files := g.recorded(t, c, "propose", designed, map[string]string{"GITHUB_API_URL": "http://127.0.0.1:1"})
	var got finalize.Recording
	if err := json.Unmarshal([]byte(files["recording.json"]), &got); err != nil || got.Asked || got.Why == "" {
		t.Errorf("recording.json = %q (%v), want why it failed", files["recording.json"], err)
	}
	if w := j.onRunPage(t, "warning"); j.code != 0 || w == "" {
		t.Errorf("exit code %d, warning %q, want a success with a warning", j.code, w)
	}
}

// Scenario: Another step (spec step-result).
func TestOtherStepAsksNoRecording(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	j, files := g.recorded(t, c, "implement", designed, nil)
	if _, there := files["recording.json"]; j.code != 0 || len(g.dispatches) != 0 || there || j.log != "" {
		t.Errorf("exit code %d, %d requests, files %v, log %q; want nothing", j.code, len(g.dispatches), files, j.log)
	}
}
