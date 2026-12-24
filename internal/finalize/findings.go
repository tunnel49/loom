package finalize

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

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
		return 0
	}
	annotate(out, "notice", made)
	return 0
}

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
	body := result.FindingsComment(kept.Step, definition, fmt.Sprintf("%s/%s/actions/runs/%s", server, run, getenv("GITHUB_RUN_ID")), kept.Findings)
	var done []int
	var failed error
	for _, p := range found {
		if p.State != "open" || p.Head.SHA != commit {
			continue
		}
		err := github.Call(getenv, http.MethodPost, fmt.Sprintf("/repos/%s/issues/%d/comments", repo, p.Number), map[string]string{"body": body}, &struct{}{})
		if err != nil {
			failed = errors.Join(failed, fmt.Errorf("finalize: the comment on pull request %d wasn't made (the findings are above): %w", p.Number, err))
			continue
		}
		done = append(done, p.Number)
	}
	if failed != nil {
		return "", failed
	}
	if len(done) == 0 {
		return fmt.Sprintf("No open pull request in %s has commit %s as its newest, so no comment is made.", repo, commit), nil
	}
	return fmt.Sprintf("The findings are a comment on pull request %v of %s.", done, repo), nil
}
