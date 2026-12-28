package build

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// GitHub starts and follows sandbox runs through GitHub's REST API.
type GitHub struct {
	URL        string // https://api.github.com
	Repository string // the one that holds sandbox.yaml: tunnel49/loom
	Ref        string // the branch whose sandbox.yaml runs: main
	Token      string // may write there what is asked for: Actions, or issues
}

// run is the part of a workflow run that a build needs.
type run struct {
	ID         int64     `json:"id"`
	Title      string    `json:"display_title"`
	Created    time.Time `json:"created_at"`
	Status     string    `json:"status"`     // completed, or one of several that aren't
	Conclusion string    `json:"conclusion"` // of a completed run: success, failure, cancelled, …
	URL        string    `json:"html_url"`
}

// start starts a sandbox run and gives its ID.
func (g GitHub) start(ctx context.Context, inputs map[string]string) (int64, error) {
	var answer struct {
		ID int64 `json:"workflow_run_id"`
	}
	err := g.call(ctx, "POST", g.actions()+"workflows/sandbox.yaml/dispatches",
		map[string]any{"ref": g.Ref, "inputs": inputs, "return_run_details": true}, &answer)
	return answer.ID, err
}

// startBuild starts a run of build.yaml and gives its ID.
func (g GitHub) startBuild(ctx context.Context, inputs map[string]string) (int64, error) {
	var answer struct {
		ID int64 `json:"workflow_run_id"`
	}
	err := g.call(ctx, "POST", g.actions()+"workflows/build.yaml/dispatches",
		map[string]any{"ref": g.Ref, "inputs": inputs, "return_run_details": true}, &answer)
	return answer.ID, err
}

func (g GitHub) read(ctx context.Context, id int64) (run, error) {
	var r run
	err := g.call(ctx, "GET", g.actions()+fmt.Sprintf("runs/%d", id), nil, &r)
	return r, err
}

// list gives the latest sandbox runs that were started on request.
func (g GitHub) list(ctx context.Context) ([]run, error) {
	var answer struct {
		Runs []run `json:"workflow_runs"`
	}
	err := g.call(ctx, "GET", g.actions()+"workflows/sandbox.yaml/runs?event=workflow_dispatch", nil, &answer)
	return answer.Runs, err
}

// listRecordings gives the latest runs of the repository's that were started by a repository_dispatch.
func (g GitHub) listRecordings(ctx context.Context, repository string) ([]run, error) {
	var answer struct {
		Runs []run `json:"workflow_runs"`
	}
	err := g.call(ctx, "GET", "/repos/"+repository+"/actions/runs?event=repository_dispatch", nil, &answer)
	return answer.Runs, err
}

func (g GitHub) cancel(ctx context.Context, id int64) error {
	return g.call(ctx, "POST", g.actions()+fmt.Sprintf("runs/%d/cancel", id), nil, nil)
}

// artifact gives one file of the artifact that a run uploaded under name.
func (g GitHub) artifact(ctx context.Context, id int64, name, file string) ([]byte, error) {
	var answer struct {
		Artifacts []struct {
			ID int64 `json:"id"`
		} `json:"artifacts"`
	}
	if err := g.call(ctx, "GET", g.actions()+fmt.Sprintf("runs/%d/artifacts?name=%s", id, name), nil, &answer); err != nil {
		return nil, err
	}
	if len(answer.Artifacts) == 0 {
		return nil, &noArtifact{id, name}
	}
	// GitHub sends on to where the file is, and Go leaves the token out there.
	packed, err := g.send(ctx, "GET", g.actions()+fmt.Sprintf("artifacts/%d/zip", answer.Artifacts[0].ID), nil)
	if err != nil {
		return nil, err
	}
	files, err := zip.NewReader(bytes.NewReader(packed), int64(len(packed)))
	if err != nil {
		return nil, fmt.Errorf("artifact %s of run %d: %w", name, id, err)
	}
	f, err := files.Open(file)
	if err != nil {
		return nil, fmt.Errorf("artifact %s of run %d: %w", name, id, err)
	}
	defer f.Close()
	return io.ReadAll(f)
}

// noArtifact is the error when a run has no artifact of the name.
type noArtifact struct {
	run  int64
	name string
}

func (e *noArtifact) Error() string { return fmt.Sprintf("run %d has no artifact %s", e.run, e.name) }

// badAnswer is an answer other than 2xx, with GitHub's own message.
type badAnswer struct {
	status     int
	message    string
	retryAfter time.Duration // GitHub's Retry-After, when it gave one
}

func (e *badAnswer) Error() string { return fmt.Sprintf("GitHub answered %d: %s", e.status, e.message) }

// actions is where GitHub's API has the Actions of the repository.
func (g GitHub) actions() string { return "/repos/" + g.Repository + "/actions/" }

// call asks GitHub's API. An answer other than 2xx is a badAnswer.
func (g GitHub) call(ctx context.Context, method, path string, body, answer any) error {
	data, err := g.send(ctx, method, path, body)
	if err != nil || answer == nil {
		return err
	}
	return json.Unmarshal(data, answer)
}

// send is call for an answer that isn't JSON, which it gives as it is.
func (g GitHub) send(ctx context.Context, method, path string, body any) ([]byte, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return fetch(ctx, method, g.URL+path, g.Token, data)
}

// fetch asks an address with a bearer token and gives the body of a 2xx answer, or a badAnswer.
func fetch(ctx context.Context, method, address, token string, data []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if data, err = io.ReadAll(resp.Body); err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		wait, _ := strconv.Atoi(resp.Header.Get("Retry-After"))
		return nil, &badAnswer{resp.StatusCode, string(data), time.Duration(max(wait, 0)) * time.Second}
	}
	return data, nil
}

// exitCode is the annotation that GitHub adds to every job that fails, which is no reason.
var exitCode = regexp.MustCompile(`^Process completed with exit code \d+\.$`)

// reason gives the first failed job of a run, with the message that the job's own annotations of the level failure
// give. It fails with GitHub's own message when GitHub gives none.
func (g GitHub) reason(ctx context.Context, id int64) (job, message string, err error) {
	var jobs struct {
		Jobs []struct {
			ID         int64  `json:"id"`
			Name       string `json:"name"`
			Conclusion string `json:"conclusion"`
		} `json:"jobs"`
	}
	if err := g.call(ctx, "GET", g.actions()+fmt.Sprintf("runs/%d/jobs?per_page=100", id), nil, &jobs); err != nil {
		return "", "", err
	}
	failed := false
	for _, j := range jobs.Jobs {
		if j.Conclusion != "failure" {
			continue
		}
		failed = true
		var notes []struct {
			Level   string `json:"annotation_level"`
			Message string `json:"message"`
		}
		path := "/repos/" + g.Repository + fmt.Sprintf("/check-runs/%d/annotations?per_page=100", j.ID)
		if err := g.call(ctx, "GET", path, nil, &notes); err != nil {
			return "", "", err
		}
		for _, n := range notes {
			if m := strings.TrimSpace(n.Message); n.Level == "failure" && m != "" && !exitCode.MatchString(m) {
				if len(m) > 1000 {
					m = strings.ToValidUTF8(m[:1000], "") + "…"
				}
				return j.Name, m, nil
			}
		}
	}
	if failed {
		return "", "", errors.New("GitHub gives no message of the failed job")
	}
	return "", "", errors.New("GitHub lists no failed job")
}
