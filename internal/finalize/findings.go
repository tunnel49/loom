package finalize

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/tunnel49/loom/internal/findings"
	"github.com/tunnel49/loom/internal/github"
	"github.com/tunnel49/loom/internal/result"
)

// FindingsFile is where the first part leaves a review's findings, in RUNNER_TEMP, for the second part that
// comments them: it has no key. The folder is emptied when the job ends.
const FindingsFile = "review-findings.json"

// KeptFindings is what FindingsFile holds: the findings, and which review they are of.
type KeptFindings struct {
	Repository string             `json:"repository"`
	Commit     string             `json:"commit"`
	Step       string             `json:"step"`
	Findings   []findings.Finding `json:"findings"`
}

// CommentFindings is the job's second part for a step that reviews, once Main has passed the findings, and gives the
// job's exit code. It comments the findings, which Main left in RUNNER_TEMP, on each open pull request of REPOSITORY
// whose newest commit is COMMIT, with GH_TOKEN. A comment that isn't made is no failure: why not goes to out as a
// warning or notice on the run page.
func CommentFindings(getenv func(string) string, out io.Writer) int {
	made, err := commentFindings(getenv)
	if err != nil {
		annotate(out, "warning", err.Error())
	}
	if made != "" {
		annotate(out, "notice", made)
	}
	return 0
}

// commentFindings gives what it made, and the reasons for what it couldn't make: both may be given.
func commentFindings(getenv func(string) string) (string, error) {
	data, err := os.ReadFile(filepath.Join(getenv("RUNNER_TEMP"), FindingsFile))
	if err != nil {
		return "", fmt.Errorf("finalize: no findings of this run to comment: %w", err)
	}
	var kept KeptFindings
	if err := json.Unmarshal(data, &kept); err != nil {
		return "", fmt.Errorf("finalize: the findings can't be read: %w", err)
	}
	repo, commit := getenv("REPOSITORY"), getenv("COMMIT")
	if kept.Repository != repo || kept.Commit != commit || kept.Step != getenv("STEP") {
		return "", errors.New("finalize: the findings left are of another review, so nothing is commented")
	}
	var found []github.PullRequest
	if err := github.Call(getenv, http.MethodGet, fmt.Sprintf("/repos/%s/commits/%s/pulls?per_page=100", repo, commit), nil, &found); err != nil {
		return "", fmt.Errorf("finalize: reading the pull requests of commit %s in %s, so no comment is made (the findings are above): %w", commit, repo, err)
	}
	server, run := getenv("GITHUB_SERVER_URL"), getenv("GITHUB_REPOSITORY")
	definition := fmt.Sprintf("%s/%s/blob/%s/config/sandbox/%s.yaml", server, run, getenv("GITHUB_SHA"), kept.Step)
	run = fmt.Sprintf("%s/%s/actions/runs/%s", server, run, getenv("GITHUB_RUN_ID"))
	var done []int
	var failed error
	for _, p := range found {
		if p.State != "open" || p.Head.SHA != commit {
			continue
		}
		threaded, err := makeThreads(getenv, repo, commit, p.Number, kept.Step, run, kept.Findings)
		failed = errors.Join(failed, err)
		body := result.FindingsComment(kept.Step, definition, run, kept.Findings, threaded)
		err = github.Call(getenv, http.MethodPost, fmt.Sprintf("/repos/%s/issues/%d/comments", repo, p.Number), map[string]string{"body": body}, &struct{}{})
		if err != nil {
			failed = errors.Join(failed, fmt.Errorf("finalize: the comment on pull request %d wasn't made (the findings are above): %w", p.Number, err))
			continue
		}
		done = append(done, p.Number)
	}
	if len(done) == 0 && failed == nil {
		return fmt.Sprintf("No open pull request in %s has commit %s as its newest, so no comment is made.", repo, commit), nil
	}
	if len(done) == 0 {
		return "", failed
	}
	return fmt.Sprintf("The findings are a comment on pull request %v of %s.", done, repo), failed
}

// makeThreads makes a review thread on pull request number for each finding that weighs block or soon, and says which
// of the findings got one. A finding that gets none is no failure; why not is in the error.
func makeThreads(getenv func(string) string, repo, commit string, number int, step, run string, found []findings.Finding) ([]bool, error) {
	threaded := make([]bool, len(found))
	wanting := false
	for _, f := range found {
		wanting = wanting || f.Weight != "note"
	}
	if !wanting {
		return threaded, nil
	}
	files, err := github.ChangedFiles(getenv, repo, number)
	if err != nil {
		return threaded, fmt.Errorf("finalize: no thread is made on pull request %d (the findings stand in its comment): %w", number, err)
	}
	if len(files) == 0 {
		return threaded, fmt.Errorf("finalize: pull request %d changes no file, so it has no thread (the findings stand in its comment)", number)
	}
	changed := map[string]bool{}
	for _, f := range files {
		changed[f] = true
	}
	var failed error
	for i, f := range found {
		if f.Weight == "note" {
			continue
		}
		path, line := splitPlace(f.Place, changed)
		body := result.FindingThread(step, run, f)
		var tries []map[string]any
		if path == "" {
			path = files[0]
		} else if line > 0 {
			tries = append(tries, map[string]any{"line": line, "side": "RIGHT"})
		}
		tries = append(tries, map[string]any{"subject_type": "file"})
		var last error
		for _, t := range tries {
			t["body"], t["commit_id"], t["path"] = body, commit, path
			last = github.Call(getenv, http.MethodPost, fmt.Sprintf("/repos/%s/pulls/%d/comments", repo, number), t, &struct{}{})
			if last == nil {
				threaded[i] = true
				break
			}
		}
		if last != nil {
			failed = errors.Join(failed, fmt.Errorf("finalize: the thread for a %s finding on pull request %d wasn't made (it stands in the comment): %w", f.Weight, number, last))
		}
	}
	return threaded, failed
}

var placeLine = regexp.MustCompile(`^(.+?):(\d+)`)

// splitPlace takes from a finding's place, free text, a path that the pull request changes and a line number, or
// no path, and no line if there is none.
func splitPlace(place string, changed map[string]bool) (string, int) {
	place = strings.TrimSpace(place)
	if changed[place] {
		return place, 0
	}
	if m := placeLine.FindStringSubmatch(place); m != nil && changed[m[1]] {
		n, err := strconv.Atoi(m[2])
		if err != nil || n < 1 {
			n = 0
		}
		return m[1], n
	}
	return "", 0
}
