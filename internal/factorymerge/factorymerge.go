// Package factorymerge merges a pull request of the factory without a person's approval, when every
// condition of the spec factory-merge holds. GitHub only sees that the App merges, not what, so what gets
// on main is decided here (docs/decisions/0026-an-app-merges-in-factory-repos).
package factorymerge

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/tunnel49/loom/internal/finalize"
	"github.com/tunnel49/loom/internal/github"
)

// merge is what Check hands to Merge.
type merge struct {
	Repository string
	Number     int
	URL        string
	Commit     string // the only one that may be merged
	Title      string // of the commit on main
	Text       string
}

// Check is the job's first part, and gives its exit code. From loom, a checkout of loom's main, it checks
// every condition for merging the pull request that sandbox run SANDBOX_RUN opened. It only reads, with
// GH_TOKEN, the job's own token. When all hold, MERGE_FILE says what to merge and GITHUB_OUTPUT gets
// repository, the name of the one the App is to sign in to. When one doesn't, out says which.
func Check(loom string, getenv func(string) string, out io.Writer) int {
	m, err := check(loom, getenv)
	if err == nil {
		err = handOn(m, getenv)
	}
	if err != nil {
		annotate(out, "error", "Not merged: "+err.Error())
		return 1
	}
	return 0
}

// Merge is the job's second part, and gives its exit code: it merges what MERGE_FILE says with GH_TOKEN, a
// token of the App. GitHub refuses it when the pull request has got another commit since.
func Merge(getenv func(string) string, out io.Writer) int {
	m, err := squash(getenv)
	if err != nil {
		annotate(out, "error", "Not merged: "+err.Error())
		return 1
	}
	annotate(out, "notice", "Merged: "+m.URL)
	return 0
}

func squash(getenv func(string) string) (merge, error) {
	var m merge
	data, err := os.ReadFile(getenv("MERGE_FILE"))
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return m, err
	}
	err = github.Call(getenv, http.MethodPut, fmt.Sprintf("/repos/%s/pulls/%d/merge", m.Repository, m.Number), map[string]string{
		"merge_method": "squash", "sha": m.Commit, "commit_title": m.Title, "commit_message": m.Text,
	}, &struct{}{})
	return m, err
}

func handOn(m merge, getenv func(string) string) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	if err := os.WriteFile(getenv("MERGE_FILE"), data, 0o600); err != nil {
		return err
	}
	_, name, _ := strings.Cut(m.Repository, "/")
	return os.WriteFile(getenv("GITHUB_OUTPUT"), []byte("repository="+name+"\n"), 0o644)
}

func check(loom string, getenv func(string) string) (merge, error) {
	run, handedOn, err := sandboxRun(getenv)
	if err != nil {
		return merge{}, err
	}
	repo := "/repos/" + handedOn.Repository
	var pull struct {
		HTMLURL string `json:"html_url"`
	}
	if err := github.Call(getenv, http.MethodGet, fmt.Sprintf("%s/pulls/%d", repo, handedOn.Number), nil, &pull); err != nil {
		return merge{}, fmt.Errorf("reading the pull request: %w", err)
	}
	return merge{Repository: handedOn.Repository, Number: handedOn.Number, URL: pull.HTMLURL, Commit: handedOn.Commit,
		Text: "An agent made the change in " + run}, nil
}

// sandboxRun gives the link of run SANDBOX_RUN and what it handed on.
func sandboxRun(getenv func(string) string) (link string, h finalize.HandedOn, err error) {
	id, err := strconv.ParseUint(getenv("SANDBOX_RUN"), 10, 64)
	if err != nil {
		return "", h, fmt.Errorf("the ID of the sandbox run isn't a number: %w", err)
	}
	actions := "/repos/" + getenv("GITHUB_REPOSITORY") + "/actions"
	var run struct {
		HTMLURL string `json:"html_url"`
	}
	if err := github.Call(getenv, http.MethodGet, fmt.Sprintf("%s/runs/%d", actions, id), nil, &run); err != nil {
		return "", h, fmt.Errorf("reading run %d: %w", id, err)
	}
	var answer struct{ Artifacts []struct{ ID int64 } }
	if err := github.Call(getenv, http.MethodGet, fmt.Sprintf("%s/runs/%d/artifacts?name=pull-request", actions, id), nil, &answer); err != nil {
		return "", h, fmt.Errorf("reading the artifacts of %s: %w", run.HTMLURL, err)
	}
	data, err := github.Download(getenv, fmt.Sprintf("%s/artifacts/%d/zip", actions, answer.Artifacts[0].ID))
	if err != nil {
		return "", h, fmt.Errorf("reading what %s handed on: %w", run.HTMLURL, err)
	}
	err = unpack(data, &h)
	return run.HTMLURL, h, err
}

// unpack reads the one file of the artifact pull-request.
func unpack(artifact []byte, h *finalize.HandedOn) error {
	z, err := zip.NewReader(bytes.NewReader(artifact), int64(len(artifact)))
	if err != nil {
		return err
	}
	f, err := z.Open(finalize.HandedOnFile)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewDecoder(f).Decode(h)
}

// annotation escapes text as GitHub reads it in a workflow command, so that all of it is on the run page.
var annotation = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")

func annotate(out io.Writer, level, text string) {
	fmt.Fprintf(out, "::%s::%s\n", level, annotation.Replace(text))
}

