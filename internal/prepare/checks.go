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

// logsLimit is the most of all the logs together. The agent's command gets the whole prompt as one argument, and
// Linux allows an argument 128 KiB. So when many checks have long logs, each gets less than logLimit.
const logsLimit = 64 << 10

// outOfTime is in what GitHub notes on a job of GitHub Actions that ran out of time. Such a job ends as cancelled.
const outOfTime = "has exceeded the maximum execution time"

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

// ranOut says whether c, a cancelled check of GitHub Actions in repo, was cancelled because it ran out of time.
func ranOut(getenv func(string) string, repo string, c checkRun) (bool, error) {
	var notes []struct{ Message string }
	path := fmt.Sprintf("/repos/%s/check-runs/%d/annotations?per_page=%d", repo, c.ID, pageSize)
	if err := github.Call(getenv, http.MethodGet, path, nil, &notes); err != nil {
		return false, err
	}
	for _, n := range notes {
		if strings.Contains(n.Message, outOfTime) {
			return true, nil
		}
	}
	return false, nil
}

// failedCheck is a check that failed or ran out of time.
type failedCheck struct {
	name, how string
	hasLog    bool
	log       []byte
}

// limitFor gives how much of each log fits, so that all of them together stay within logsLimit.
func limitFor(checks []failedCheck) int {
	limit := logLimit
	for {
		total := 0
		for _, c := range checks {
			total += min(len(c.log), limit)
		}
		if total <= logsLimit {
			return limit
		}
		limit /= 2
	}
}

// readChecks gives what the step fix's agent is told of the checks of commit that failed or ran out of time, empty if
// none did, and the names of those still running.
func readChecks(getenv func(string) string, repo, commit string) (told string, running []string, err error) {
	runs, err := checksOf(getenv, repo, commit)
	if err != nil {
		return "", nil, fmt.Errorf("prepare: reading the checks of %s@%s: %w", repo, commit, err)
	}
	var failed []failedCheck
	for _, c := range runs {
		if c.Status != "completed" {
			running = append(running, c.Name)
			continue
		}
		f := failedCheck{name: c.Name, how: "failed", hasLog: c.App.Slug == "github-actions"}
		late := c.Conclusion == "timed_out"
		if c.Conclusion == "cancelled" && f.hasLog {
			if late, err = ranOut(getenv, repo, c); err != nil {
				return "", nil, fmt.Errorf("prepare: reading why the check %s of %s@%s was cancelled: %w", c.Name, repo, commit, err)
			}
		}
		if late {
			f.how = "ran out of time"
		} else if c.Conclusion != "failure" {
			continue
		}
		if f.hasLog {
			f.log, err = github.Download(getenv, fmt.Sprintf("/repos/%s/actions/jobs/%d/logs", repo, c.ID))
			if err != nil {
				return "", nil, fmt.Errorf("prepare: reading the log of the check %s of %s@%s: %w", c.Name, repo, commit, err)
			}
		}
		failed = append(failed, f)
	}
	limit := limitFor(failed)
	for _, f := range failed {
		if !f.hasLog {
			told += fmt.Sprintf("\nThe check %s %s. It has no log, as it didn't run in GitHub Actions.\n", f.name, f.how)
			continue
		}
		end, cut := tail(f.log, limit)
		note := "its log"
		if cut {
			note = "the end of its log, whose beginning is left out"
		}
		told += fmt.Sprintf("\nThe check %s %s; %s:\n\n%s\n", f.name, f.how, note, strings.TrimSuffix(string(end), "\n"))
	}
	if told != "" {
		told = "\nThe checks that failed on the pull request's newest commit:\n" + told
	}
	return told, running, nil
}
