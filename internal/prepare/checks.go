package prepare

import (
	"bytes"
	"fmt"
	"net/http"
	"strings"

	"github.com/tunnel49/loom/internal/github"
)

// logLimit is the most of a check's log that the step fix's agent is told.
const logLimit = 32 << 10

// checkRun is a check run of GitHub's, so far as the step needs it.
type checkRun struct {
	ID         int64
	Name       string
	Status     string
	Conclusion string
	App        struct{ Slug string }
}

// checksOf gives the check runs of commit in repo, the latest of each check, as GitHub lists them page by page.
func checksOf(getenv func(string) string, repo, commit string) ([]checkRun, error) {
	latest := map[string]int{} // by app and name, the index in runs
	var runs []checkRun
	for page, seen := 1, 0; ; page++ {
		var answer struct {
			TotalCount int        `json:"total_count"`
			CheckRuns  []checkRun `json:"check_runs"`
		}
		path := fmt.Sprintf("/repos/%s/commits/%s/check-runs?per_page=%d&page=%d", repo, commit, pageSize, page)
		if err := github.Call(getenv, http.MethodGet, path, nil, &answer); err != nil {
			return nil, err
		}
		for _, c := range answer.CheckRuns {
			key := c.App.Slug + "\x00" + c.Name
			if i, ok := latest[key]; !ok {
				latest[key] = len(runs)
				runs = append(runs, c)
			} else if c.ID > runs[i].ID {
				runs[i] = c
			}
		}
		seen += len(answer.CheckRuns)
		if len(answer.CheckRuns) == 0 || seen >= answer.TotalCount {
			return runs, nil
		}
	}
}

// tail gives the end of log of at most limit bytes, from the start of a line, and whether it left out the beginning.
func tail(log []byte, limit int) ([]byte, bool) {
	if len(log) <= limit {
		return log, false
	}
	end := log[len(log)-limit:]
	if log[len(log)-limit-1] == '\n' {
		return end, true
	}
	if i := bytes.IndexByte(end, '\n'); i >= 0 {
		return end[i+1:], true
	}
	return nil, true
}

// readChecks gives what the step fix's agent is told of the checks of commit that failed or ran out of time, empty if
// none did, and the names of those still running.
func readChecks(getenv func(string) string, repo, commit string) (told string, running []string, err error) {
	runs, err := checksOf(getenv, repo, commit)
	if err != nil {
		return "", nil, fmt.Errorf("prepare: reading the checks of %s@%s: %w", repo, commit, err)
	}
	for _, c := range runs {
		if c.Status != "completed" {
			running = append(running, c.Name)
			continue
		}
		if c.Conclusion != "failure" && c.Conclusion != "timed_out" {
			continue
		}
		how := "failed"
		if c.Conclusion == "timed_out" {
			how = "ran out of time"
		}
		if c.App.Slug != "github-actions" {
			told += fmt.Sprintf("\nThe check %s %s. It has no log, as it didn't run in GitHub Actions.\n", c.Name, how)
			continue
		}
		log, err := github.Download(getenv, fmt.Sprintf("/repos/%s/actions/jobs/%d/logs", repo, c.ID))
		if err != nil {
			return "", nil, fmt.Errorf("prepare: reading the log of the check %s of %s@%s: %w", c.Name, repo, commit, err)
		}
		end, cut := tail(log, logLimit)
		note := "its log"
		if cut {
			note = "the end of its log, whose beginning is left out"
		}
		told += fmt.Sprintf("\nThe check %s %s; %s:\n\n%s\n", c.Name, how, note, strings.TrimSuffix(string(end), "\n"))
	}
	if told != "" {
		told = "\nThe checks that failed on the pull request's newest commit:\n" + told
	}
	return told, running, nil
}
