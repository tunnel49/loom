package prepare

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// readIssue gives what the step's agent is told of issue ISSUE in REPOSITORY, an owner/name; empty
// when ISSUE is.
func readIssue(getenv func(string) string) (string, error) {
	if getenv("ISSUE") == "" {
		return "", nil
	}
	repo := getenv("REPOSITORY")
	number, err := strconv.Atoi(getenv("ISSUE"))
	if err != nil {
		return "", fmt.Errorf("prepare: ISSUE: %w", err)
	}
	owner, name, _ := strings.Cut(repo, "/")
	var answer struct {
		Data struct {
			Repository struct {
				Issue struct {
					Title, Body string
					Author      struct{ Login string }
				}
			}
		}
	}
	err = github(getenv, http.MethodPost, "/graphql", map[string]any{
		"query":     issueQuery,
		"variables": map[string]any{"owner": owner, "name": name, "number": number},
	}, &answer)
	if err != nil {
		return "", fmt.Errorf("prepare: reading %s#%d: %w", repo, number, err)
	}
	issue := answer.Data.Repository.Issue
	if err := checkOperator(getenv, issue.Author.Login); err != nil {
		return "", fmt.Errorf("prepare: %s#%d was last written by %w", repo, number, err)
	}
	return fmt.Sprintf("The issue to work on, %s#%d:\n\n# %s\n\n%s\n", repo, number, issue.Title, issue.Body), nil
}

const issueQuery = `query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    issue(number: $number) { title body author { login } }
  }
}`

// checkOperator checks that user is an operator (ADR 0007): someone with the role Admin or Maintain in
// GITHUB_REPOSITORY, the repository of the run, which is the only one whose roles its token can read.
func checkOperator(getenv func(string) string, user string) error {
	repo := getenv("GITHUB_REPOSITORY")
	var answer struct {
		RoleName string `json:"role_name"`
	}
	if err := github(getenv, http.MethodGet, "/repos/"+repo+"/collaborators/"+url.PathEscape(user)+"/permission", nil, &answer); err != nil {
		return fmt.Errorf("%s, whose role in %s can't be read: %w", user, repo, err)
	}
	if answer.RoleName != "admin" && answer.RoleName != "maintain" {
		return fmt.Errorf("%s, who is no operator of %s (role: %s; needs admin or maintain)", user, repo, answer.RoleName)
	}
	return nil
}

// github asks GitHub's API, at GITHUB_API_URL, with the job's GH_TOKEN, and reads its answer into out.
// A refusal returns GitHub's own message.
func github(getenv func(string) string, method, path string, in, out any) error {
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
	// GraphQL answers 200 to a query it can't fulfil, and says why in errors.
	var refusal struct {
		Message string
		Errors  []struct{ Message string }
	}
	err = json.Unmarshal(data, &refusal)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub answered %s: %s", resp.Status, refusal.Message)
	}
	if err != nil {
		return fmt.Errorf("unreadable answer from GitHub: %w", err)
	}
	if len(refusal.Errors) > 0 {
		return fmt.Errorf("GitHub answered: %s", refusal.Errors[0].Message)
	}
	return json.Unmarshal(data, out)
}
