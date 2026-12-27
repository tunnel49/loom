// Package github calls GitHub's API for the jobs of a sandboxed step.
package github

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Call asks GitHub's API, at GITHUB_API_URL, with the job's GH_TOKEN, and reads its answer into out.
// A refusal returns GitHub's own message.
func Call(getenv func(string) string, method, path string, in, out any) error {
	return call(getenv, method, path, in, out, "")
}

// CallTolerating is Call, except that a GraphQL answer whose errors are all of the type tolerated, such as NOT_FOUND for
// an alias whose object isn't there, is read as it is, with null where the error is. Any other error still fails the call.
func CallTolerating(getenv func(string) string, method, path string, in, out any, tolerated string) error {
	return call(getenv, method, path, in, out, tolerated)
}

// NotReached is the error of a request that got no answer from GitHub.
type NotReached struct{ Err error }

func (e *NotReached) Error() string { return "GitHub couldn't be reached: " + e.Err.Error() }
func (e *NotReached) Unwrap() error { return e.Err }

func call(getenv func(string) string, method, path string, in, out any, tolerated string) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	status, data, err := send(getenv, method, path, body)
	if err != nil {
		return &NotReached{err}
	}
	// GraphQL answers 200 to a query it can't fulfil, and says why in errors. REST says there what is
	// wrong with a request it can't process.
	var refusal struct {
		Message string
		Errors  []struct{ Message, Type string }
	}
	// A list answer has no message to refuse with.
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] != '[' {
		err = json.Unmarshal(data, &refusal)
	}
	if status[0] != '2' {
		text := refusal.Message
		for _, e := range refusal.Errors {
			text += ": " + e.Message
		}
		return fmt.Errorf("GitHub answered %s: %s", status, text)
	}
	if err != nil {
		return fmt.Errorf("unreadable answer from GitHub: %w", err)
	}
	if len(trimmed) == 0 { // such as the 204 of a dispatch
		return nil
	}
	for _, e := range refusal.Errors {
		if tolerated == "" || e.Type != tolerated {
			return fmt.Errorf("GitHub answered: %s", e.Message)
		}
	}
	return json.Unmarshal(data, out)
}

// Download gives a file that GitHub's API has at path, such as an artifact, with the job's GH_TOKEN.
func Download(getenv func(string) string, path string) ([]byte, error) {
	status, data, err := send(getenv, http.MethodGet, path, nil)
	if err == nil && status[0] != '2' {
		err = fmt.Errorf("GitHub answered %s: %s", status, data)
	}
	return data, err
}

// send sends a request to GitHub's API and gives the answer's status, such as "200 OK", and body.
func send(getenv func(string) string, method, path string, body []byte) (status string, data []byte, err error) {
	req, err := http.NewRequest(method, getenv("GITHUB_API_URL")+path, bytes.NewReader(body))
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("Authorization", "Bearer "+getenv("GH_TOKEN"))
	resp, err := (&http.Client{Timeout: time.Minute}).Do(req)
	if err != nil {
		// GitHub sends a download on to an address that is a credential itself, and the logs are public.
		var at *url.Error
		if errors.As(err, &at) {
			at.URL, _, _ = strings.Cut(at.URL, "?")
		}
		return "", nil, err
	}
	defer resp.Body.Close()
	data, err = io.ReadAll(resp.Body)
	return resp.Status, data, err
}
