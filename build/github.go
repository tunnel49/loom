package build

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
		return nil, fmt.Errorf("run %d has no artifact %s", id, name)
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

// badAnswer is an answer other than 2xx, with GitHub's own message.
type badAnswer struct {
	status  int
	message string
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
	req, err := http.NewRequestWithContext(ctx, method, g.URL+path, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+g.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if data, err = io.ReadAll(resp.Body); err != nil {
		return nil, err
	}
	if resp.StatusCode/100 != 2 {
		return nil, &badAnswer{resp.StatusCode, string(data)}
	}
	return data, nil
}
