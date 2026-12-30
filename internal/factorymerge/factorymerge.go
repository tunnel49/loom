// Package factorymerge merges a pull request of the factory without a person's approval, when every
// condition of the spec factory-merge holds. GitHub only sees that the App merges, not what, so what gets
// on main is decided here (docs/decisions/0026-an-app-merges-in-factory-repos).
package factorymerge

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/finalize"
	"github.com/tunnel49/loom/internal/github"
)

// merge is what Check hands to Merge.
type merge struct {
	Repository string
	Number     int
	URL        string
	Commit     string // the only one that may be merged
	Queue      bool   // whether main has a merge queue: GitHub merges, and takes the title and text from the pull request
	Title      string // of the commit on main
	Text       string
}

// Check is the job's first part, and gives its exit code. From loom, a checkout of loom's main, it checks
// every condition for merging the pull request that sandbox run SANDBOX_RUN opened. It only reads, with
// GH_TOKEN, the job's own token. When all hold, MERGE_FILE says what to merge and GITHUB_OUTPUT gets
// repository, the name of the one the App is to sign in to. When one doesn't, out says which.
func Check(loom string, getenv func(string) string, out io.Writer) int {
	m, err := check(loom, getenv)
	if errors.Is(err, errMerged) {
		annotate(out, "notice", m.URL+" is merged")
		return 0
	}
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
// token of the App, or puts it in the merge queue when main has one. GitHub refuses it when the pull request
// has got another commit since.
func Merge(getenv func(string) string, out io.Writer) int {
	var m merge
	data, err := os.ReadFile(getenv("MERGE_FILE"))
	if err == nil {
		err = json.Unmarshal(data, &m)
	}
	if err == nil && m.Queue {
		merged, err := enqueue(getenv, m)
		switch {
		case err != nil:
			annotate(out, "error", "Not put in the queue: "+err.Error())
			return 1
		case merged:
			annotate(out, "notice", "Merged: "+m.URL)
		default:
			annotate(out, "notice", "In the merge queue, not merged yet: "+m.URL)
		}
		return 0
	}
	if err == nil {
		err = squash(getenv, m)
	}
	if err != nil {
		annotate(out, "error", "Not merged: "+err.Error())
		return 1
	}
	annotate(out, "notice", "Merged: "+m.URL)
	return 0
}

// pollEvery and giveUp are how often the queue's answer is asked for, and for how long: the job ends after 10
// minutes.
var pollEvery, giveUp = 5 * time.Second, 5 * time.Minute

// enqueue puts the pull request in the merge queue, waits until GitHub says that it is in or merged, and gives
// whether it is merged.
func enqueue(getenv func(string) string, m merge) (merged bool, err error) {
	path := fmt.Sprintf("/repos/%s/pulls/%d/merge-async", m.Repository, m.Number)
	var answer struct {
		Status  string
		Details struct{ UUID, Message string }
	}
	// bypass_rules is what skips the approval, for the App alone.
	err = github.Call(getenv, http.MethodPut, path, map[string]any{"sha": m.Commit, "merge_action": "merge_queue", "bypass_rules": true}, &answer)
	if err != nil {
		return false, err
	}
	deadline := time.Now().Add(giveUp)
	for {
		switch answer.Status {
		case "enqueued", "merged":
			return answer.Status == "merged", nil
		case "failed":
			return false, fmt.Errorf("GitHub says it failed: %s", answer.Details.Message)
		case "pending":
		default:
			return false, fmt.Errorf("GitHub answered with the status %q", answer.Status)
		}
		if answer.Details.UUID == "" {
			return false, errors.New("GitHub says it is pending, and gives no way to ask again")
		}
		if !time.Now().Before(deadline) {
			return false, fmt.Errorf("GitHub still says after %s that the request is pending: the pull request may still get in the queue", giveUp)
		}
		time.Sleep(pollEvery)
		uuid := answer.Details.UUID
		answer.Status = ""
		if err := github.Call(getenv, http.MethodGet, path+"/"+uuid, nil, &answer); err != nil {
			return false, err
		}
		if answer.Details.UUID == "" {
			answer.Details.UUID = uuid
		}
	}
}

func squash(getenv func(string) string, m merge) error {
	return github.Call(getenv, http.MethodPut, fmt.Sprintf("/repos/%s/pulls/%d/merge", m.Repository, m.Number), map[string]string{
		"merge_method": "squash", "sha": m.Commit, "commit_title": m.Title, "commit_message": m.Text,
	}, &struct{}{})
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

// check gives what to merge, or the condition that doesn't hold.
func check(loom string, getenv func(string) string) (merge, error) {
	run, h, err := sandboxRun(getenv)
	if err != nil {
		return merge{}, err
	}
	if h.Step == definition.Propose {
		return merge{}, fmt.Errorf("a person has to approve a proposal: %s#%d was opened by the step %s", h.Repository, h.Number, h.Step)
	}
	if h.Step == definition.Record {
		return merge{}, fmt.Errorf("a person has to approve a decision: %s#%d was opened by the step %s", h.Repository, h.Number, h.Step)
	}
	var list struct{ Repositories []string }
	if err := readConfig(loom, "factory-repositories.yaml", &list); err != nil {
		return merge{}, err
	}
	if !slices.Contains(list.Repositories, h.Repository) {
		return merge{}, fmt.Errorf("%s isn't on the list of factory repositories, config/factory-repositories.yaml", h.Repository)
	}
	repo := "/repos/" + h.Repository
	var pull struct {
		HTMLURL      string `json:"html_url"`
		State        string
		Merged       bool
		ChangedFiles int `json:"changed_files"`
		User         struct{ Login string }
		Base         struct{ Ref string }
		Head         struct{ SHA string }
	}
	if err := github.Call(getenv, http.MethodGet, fmt.Sprintf("%s/pulls/%d", repo, h.Number), nil, &pull); err != nil {
		return merge{}, fmt.Errorf("reading the pull request: %w", err)
	}
	m := merge{Repository: h.Repository, Number: h.Number, URL: pull.HTMLURL, Commit: h.Commit}
	switch {
	case pull.Head.SHA != h.Commit:
		return m, fmt.Errorf("the latest commit of %s is %s, and the run pushed %s", pull.HTMLURL, pull.Head.SHA, h.Commit)
	case pull.Merged:
		return m, errMerged
	case pull.State != "open":
		return m, fmt.Errorf("%s is %s", pull.HTMLURL, pull.State)
	case pull.User.Login != finalizeApp:
		return m, fmt.Errorf("%s was opened by %s, not by %s", pull.HTMLURL, pull.User.Login, finalizeApp)
	case pull.Base.Ref != "main":
		return m, fmt.Errorf("%s goes to %s, not to main", pull.HTMLURL, pull.Base.Ref)
	}
	var rules []struct{ Type string }
	if err := github.Call(getenv, http.MethodGet, repo+"/rules/branches/main?per_page=100", nil, &rules); err != nil {
		return m, fmt.Errorf("reading the rules for main: %w", err)
	}
	for _, r := range rules {
		m.Queue = m.Queue || r.Type == "merge_queue"
	}
	message, files, err := onMain(getenv, repo, h.Commit, m.Queue)
	if err != nil {
		return m, err
	}
	if len(files) < pull.ChangedFiles {
		return m, fmt.Errorf("GitHub lists %d of the %d files that %s changes: it is too large to check", len(files), pull.ChangedFiles, pull.HTMLURL)
	}
	if err := allowed(loom, h.Step, files); err != nil {
		return m, err
	}
	if err := ciPassed(getenv, repo, h.Commit); err != nil {
		return m, err
	}
	// A built commit's message holds the result of its tests after the title: only the title goes to main.
	title, _, _ := strings.Cut(message, "\n")
	m.Title = fmt.Sprintf("%s (#%d)", strings.TrimSpace(title), h.Number)
	m.Text = fmt.Sprintf("An agent made this change: %s\n\nCloses %s#%s\n", run, h.Repository, h.Issue)
	return m, nil
}

// finalizeApp is the author of the pull requests that finalize opens.
const finalizeApp = "tunnel49-loom-finalize[bot]"

// errMerged says that there is nothing left to do.
var errMerged = errors.New("the pull request is merged already")

// readConfig reads a file under config/ of loom's main.
func readConfig(loom, name string, into any) error {
	data, err := os.ReadFile(filepath.Join(loom, "config", name))
	if err != nil {
		return err
	}
	if err := yaml.Unmarshal(data, into); err != nil {
		return fmt.Errorf("config/%s: %w", name, err)
	}
	return nil
}

// sandboxRun gives the link of run SANDBOX_RUN and what it handed on.
func sandboxRun(getenv func(string) string) (link string, h finalize.HandedOn, err error) {
	id, err := strconv.ParseUint(getenv("SANDBOX_RUN"), 10, 64)
	if err != nil {
		return "", h, fmt.Errorf("the ID of the sandbox run isn't a number: %w", err)
	}
	loom := "/repos/" + getenv("GITHUB_REPOSITORY")
	var run struct {
		HTMLURL                         string `json:"html_url"`
		HeadSHA                         string `json:"head_sha"`
		Path, Event, Status, Conclusion string
	}
	if err := github.Call(getenv, http.MethodGet, fmt.Sprintf("%s/actions/runs/%d", loom, id), nil, &run); err != nil {
		return "", h, fmt.Errorf("reading run %d: %w", id, err)
	}
	// Not the name of its branch: a tag can be called main too, and hold another sandbox.yaml.
	var main struct{ Status string }
	if err := github.Call(getenv, http.MethodGet, loom+"/compare/"+run.HeadSHA+"...main", nil, &main); err != nil {
		return "", h, fmt.Errorf("comparing the commit of %s with main: %w", run.HTMLURL, err)
	}
	switch {
	case run.Path != ".github/workflows/sandbox.yaml" || main.Status != "ahead" && main.Status != "identical":
		return "", h, fmt.Errorf("%s isn't a sandbox run on loom's main: it ran %s at %s", run.HTMLURL, run.Path, run.HeadSHA)
	case run.Event != "workflow_dispatch":
		return "", h, fmt.Errorf("%s wasn't started on request, but by a %s", run.HTMLURL, run.Event)
	case run.Status != "completed" || run.Conclusion != "success":
		return "", h, fmt.Errorf("%s didn't end in success: %s", run.HTMLURL, state(run.Status, run.Conclusion))
	}
	var answer struct {
		Artifacts []struct {
			ID      int64
			Expired bool
		}
	}
	if err := github.Call(getenv, http.MethodGet, fmt.Sprintf("%s/actions/runs/%d/artifacts?name=pull-request", loom, id), nil, &answer); err != nil {
		return "", h, fmt.Errorf("reading the artifacts of %s: %w", run.HTMLURL, err)
	}
	if len(answer.Artifacts) == 0 {
		return "", h, fmt.Errorf("%s handed on no pull request: it opened none", run.HTMLURL)
	}
	if answer.Artifacts[0].Expired {
		return "", h, fmt.Errorf("what %s handed on is no longer kept", run.HTMLURL)
	}
	data, err := github.Download(getenv, fmt.Sprintf("%s/actions/artifacts/%d/zip", loom, answer.Artifacts[0].ID))
	if err == nil {
		err = unpack(data, &h)
	}
	if err != nil {
		return "", h, fmt.Errorf("reading what %s handed on: %w", run.HTMLURL, err)
	}
	return run.HTMLURL, h, nil
}

// state is how a run stands: its conclusion once it has ended, and its status until then.
func state(status, conclusion string) string {
	if status == "completed" {
		return conclusion
	}
	return status
}

// file is one that a commit changes.
type file struct {
	Filename         string
	PreviousFilename string `json:"previous_filename"` // when the commit renames it
}

// onMain gives the message of the commit and the files it changes, as far as GitHub lists them. Its only
// parent has to be the latest commit on main, or with a queue any commit on it, so these are all that the
// pull request changes there.
func onMain(getenv func(string) string, repo, sha string, queue bool) (message string, files []file, err error) {
	var parents []string
	const size, pages = 100, 30 // GitHub lists 3,000 files at most
	for page := 1; page <= pages && len(files) == (page-1)*size; page++ {
		var commit struct {
			Commit  struct{ Message string }
			Parents []struct{ SHA string }
			Files   []file
		}
		if err := github.Call(getenv, http.MethodGet, fmt.Sprintf("%s/commits/%s?per_page=%d&page=%d", repo, sha, size, page), nil, &commit); err != nil {
			return "", nil, fmt.Errorf("reading the commit %s: %w", sha, err)
		}
		message, files, parents = commit.Commit.Message, append(files, commit.Files...), nil
		for _, p := range commit.Parents {
			parents = append(parents, p.SHA)
		}
	}
	if len(parents) != 1 {
		return "", nil, fmt.Errorf("the commit %s has %d parents, not one", sha, len(parents))
	}
	if queue {
		var c struct{ Status string }
		if err := github.Call(getenv, http.MethodGet, repo+"/compare/"+parents[0]+"...main", nil, &c); err != nil {
			return "", nil, fmt.Errorf("comparing the commit %s with main: %w", parents[0], err)
		}
		if c.Status != "ahead" && c.Status != "identical" {
			return "", nil, fmt.Errorf("the commit sits on %s, which isn't on main: the pull request brings in other commits too", parents[0])
		}
		return message, files, nil
	}
	var main struct{ Object struct{ SHA string } }
	if err := github.Call(getenv, http.MethodGet, repo+"/git/ref/heads/main", nil, &main); err != nil {
		return "", nil, fmt.Errorf("reading main: %w", err)
	}
	if parents[0] != main.Object.SHA {
		return "", nil, fmt.Errorf("the commit sits on %s, and the latest on main is %s: main has moved, or the pull request brings in other commits too",
			parents[0], main.Object.SHA)
	}
	return message, files, nil
}

// allowed checks that the step may change every one of the files, and that none is under .github/.
func allowed(loom, step string, files []file) error {
	data, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", step+".yaml"))
	if err != nil {
		return err
	}
	d, err := definition.Parse(data)
	if err != nil {
		return err
	}
	var outside, github []string
	for _, f := range files {
		for _, path := range []string{f.Filename, f.PreviousFilename} {
			switch {
			case path == "":
			case strings.HasPrefix(path, ".github/"):
				github = append(github, strconv.Quote(path))
			case !d.Allowed(path):
				outside = append(outside, strconv.Quote(path))
			}
		}
	}
	if len(github) > 0 {
		return fmt.Errorf("a person has to approve a change under .github/:\n%s", strings.Join(github, "\n"))
	}
	if len(outside) > 0 {
		return fmt.Errorf("the policy of step %s doesn't allow a change to:\n%s", step, strings.Join(outside, "\n"))
	}
	return nil
}

// ciPassed checks the latest run of the repository's own ci.yaml on the commit. A check of that name says
// less: any workflow can post one.
func ciPassed(getenv func(string) string, repo, sha string) error {
	var answer struct {
		Runs []struct {
			HTMLURL            string `json:"html_url"`
			Status, Conclusion string
		} `json:"workflow_runs"` // the newest first
	}
	if err := github.Call(getenv, http.MethodGet, repo+"/actions/workflows/ci.yaml/runs?event=pull_request&head_sha="+sha, nil, &answer); err != nil {
		return fmt.Errorf("reading the runs of ci.yaml: %w", err)
	}
	if len(answer.Runs) == 0 {
		return fmt.Errorf("ci.yaml hasn't run for a pull request on %s", sha)
	}
	if latest := answer.Runs[0]; state(latest.Status, latest.Conclusion) != "success" {
		return fmt.Errorf("ci hasn't passed: %s is %s", latest.HTMLURL, state(latest.Status, latest.Conclusion))
	}
	return nil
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
