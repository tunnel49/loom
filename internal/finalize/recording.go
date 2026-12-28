package finalize

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/github"
)

// RecordingFile is the file of the artifact pull-request that says what became of the request for a recording.
const RecordingFile = "recording.json"

// Recording is what the run hands on of its request that tunnel49/starling records the design of a proposal.
type Recording struct {
	Asked bool   `json:"asked"`
	Why   string `json:"why"` // GitHub's message, when the request failed
}

// recordingEvent is the type of the repository_dispatch that tunnel49/starling's workflow takes.
const recordingEvent = "record-a-design"

// fullSHA is a commit's whole ID, of a repository whose commits are SHA-1 or SHA-256.
var fullSHA = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

// RequestRecording is the job's part after OpenPullRequest, and gives the job's exit code. For the step propose, whose
// pull request has a change with a design.md, it asks tunnel49/starling once, with GH_TOKEN, to record the design, and
// leaves what became of the request in UPLOAD_DIR as recording.json. It never fails the job because of the request:
// what went wrong is a warning. For another step, or a change without a design, it asks nothing and writes nothing.
func RequestRecording(getenv func(string) string, out io.Writer) int {
	if getenv("STEP") != definition.Propose {
		return 0
	}
	recording, err := requestRecording(getenv)
	if err != nil {
		annotate(out, "warning", "The design isn't recorded: "+err.Error())
	}
	if recording == nil {
		return 0
	}
	data, err := json.Marshal(recording)
	if err == nil {
		err = os.WriteFile(filepath.Join(getenv("UPLOAD_DIR"), RecordingFile), append(data, '\n'), 0o644)
	}
	if err != nil {
		annotate(out, "warning", "The run can't hand on whether the design is recorded: "+err.Error())
	} else if recording.Asked {
		annotate(out, "notice", "tunnel49/starling is asked to record the design.")
	}
	return 0
}

// requestRecording gives what became of the request, or nil when there is nothing to ask. An error with a Recording
// is the request's failure, which the artifact holds; one without is why it couldn't be made.
func requestRecording(getenv func(string) string) (*Recording, error) {
	data, err := os.ReadFile(filepath.Join(getenv("UPLOAD_DIR"), HandedOnFile))
	if err != nil {
		return nil, fmt.Errorf("the pull request isn't handed on: %w", err)
	}
	var pr HandedOn
	if err := json.Unmarshal(data, &pr); err != nil {
		return nil, fmt.Errorf("%s is unreadable: %w", HandedOnFile, err)
	}
	if !fullSHA.MatchString(pr.Commit) {
		return nil, fmt.Errorf("%q is not a commit's full ID", pr.Commit)
	}
	change, found, err := designedChange(getenv("COMMIT_DIR"), pr.Commit)
	if err != nil || !found {
		return nil, err
	}
	issue, err := pr.Issue.Int64()
	if err != nil {
		return nil, fmt.Errorf("the issue %q is not a number", pr.Issue)
	}
	_, name, _ := strings.Cut(getenv("REPOSITORY"), "/")
	err = github.Call(getenv, http.MethodPost, "/repos/tunnel49/starling/dispatches", map[string]any{
		"event_type": recordingEvent,
		"client_payload": map[string]any{
			"repository": name, "issue": issue, "pull_request": pr.Number, "title": pr.Title, "commit": pr.Commit, "change": change,
		},
	}, &struct{}{})
	if err != nil {
		return &Recording{Why: err.Error()}, err
	}
	return &Recording{Asked: true}, nil
}

// designedChange gives the name of the change that the commit adds or changes under openspec/changes, and whether
// the commit has a design.md for it. The step's patch has been checked to touch one change only.
func designedChange(checkout, commit string) (string, bool, error) {
	return designed(checkout, []string{commit + "^", commit}, commit+":")
}

// stagedDesign says whether the patch in the index of checkout changes one change that has a design.md, which the
// description of the pull request says before there is a commit.
func stagedDesign(checkout string) (bool, error) {
	_, found, err := designed(checkout, []string{"--cached"}, ":")
	return found, err
}

// designed is designedChange for the files that git diff takes the revisions in diff for, and for the tree that
// tree names, such as "<commit>:" or ":" for the index.
func designed(checkout string, diff []string, tree string) (string, bool, error) {
	out, err := exec.Command("git", append([]string{"-C", checkout, "diff", "--name-only", "-z", "--no-renames"}, diff...)...).Output()
	if err != nil {
		return "", false, fmt.Errorf("reading what the commit changes: %w", err)
	}
	change := ""
	for _, file := range strings.Split(string(out), "\x00") {
		rest, ok := strings.CutPrefix(file, "openspec/changes/")
		name, _, inside := strings.Cut(rest, "/")
		if !ok || !inside || name == "archive" || !definition.ChangeName.MatchString(name) {
			continue
		}
		if change != "" && change != name {
			return "", false, fmt.Errorf("the commit changes more than one change: %s and %s", change, name)
		}
		change = name
	}
	if change == "" {
		return "", false, nil
	}
	err = exec.Command("git", "-C", checkout, "cat-file", "-e", tree+"openspec/changes/"+change+"/design.md").Run()
	var failed *exec.ExitError
	if errors.As(err, &failed) {
		return change, false, nil
	}
	return change, err == nil, err
}
