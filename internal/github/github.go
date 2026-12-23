// Package github calls GitHub's API for the jobs of a sandboxed step.
package github

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Call asks GitHub's API, at GITHUB_API_URL, with the job's GH_TOKEN, and reads its answer into out.
// A refusal returns GitHub's own message.
func Call(getenv func(string) string, method, path string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(method, getenv("GITHUB_API_URL")+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+getenv("GH_TOKEN"))
	resp, err := (&http.Client{Timeout: time.Minute}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	// GraphQL answers 200 to a query it can't fulfil, and says why in errors. REST says there what is
	// wrong with a request it can't process.
	var refusal struct {
		Message string
		Errors  []struct{ Message string }
	}
	// An answer that is a list holds no refusal.
	if err = json.Unmarshal(data, &refusal); errors.As(err, new(*json.UnmarshalTypeError)) {
		err = nil
	}
	if resp.StatusCode/100 != 2 {
		text := refusal.Message
		for _, e := range refusal.Errors {
			text += ": " + e.Message
		}
		return fmt.Errorf("GitHub answered %s: %s", resp.Status, text)
	}
	if err != nil {
		return fmt.Errorf("unreadable answer from GitHub: %w", err)
	}
	if len(refusal.Errors) > 0 {
		return fmt.Errorf("GitHub answered: %s", refusal.Errors[0].Message)
	}
	return json.Unmarshal(data, out)
}
