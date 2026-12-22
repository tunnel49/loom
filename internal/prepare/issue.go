package prepare

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// readIssue gives what the step's agent is told of issue ISSUE in REPOSITORY, an owner/name; empty
// when ISSUE is. It refuses an issue that an operator wasn't the last to write: that one stands for all
// of it.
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
				Issue issue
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
	i := answer.Data.Repository.Issue
	if err := checkOperator(getenv, i.lastWriter()); err != nil {
		return "", fmt.Errorf("prepare: %s#%d was last written by %w", repo, number, err)
	}
	return fmt.Sprintf("The issue to work on, %s#%d:\n\n# %s\n\n%s\n", repo, number, i.Title, i.Body), nil
}

// issueQuery asks for an issue's text and who wrote it at once, so that nobody can change the text in
// between.
const issueQuery = `query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    issue(number: $number) {
      title body
      createdAt author { login }
      lastEditedAt editor { login }
      timelineItems(last: 1, itemTypes: RENAMED_TITLE_EVENT) {
        nodes { ... on RenamedTitleEvent { createdAt actor { login } } }
      }
    }
  }
}`

// issue is GitHub's answer to issueQuery. Its times are RFC 3339 in UTC, so they sort as text; one that
// is null is empty, as is the login of a user GitHub no longer knows.
type issue struct {
	Title, Body   string
	CreatedAt     string
	Author        user
	LastEditedAt  string
	Editor        user
	TimelineItems struct {
		Nodes []struct {
			CreatedAt string
			Actor     user
		}
	}
}

type user struct{ Login string }

// lastWriter gives the login of the last one to open the issue, change its text or rename it.
func (i issue) lastWriter() string {
	last, at := i.Author, i.CreatedAt
	if i.LastEditedAt > at {
		last, at = i.Editor, i.LastEditedAt
	}
	for _, renamed := range i.TimelineItems.Nodes {
		if renamed.CreatedAt > at {
			last, at = renamed.Actor, renamed.CreatedAt
		}
	}
	return last.Login
}

// checkOperator checks that user is an operator (ADR 0007): someone with the role Admin or Maintain in
// GITHUB_REPOSITORY, the repository of the run, which is the only one whose roles its token can read.
func checkOperator(getenv func(string) string, user string) error {
	if user == "" {
		return errors.New("a user GitHub no longer knows")
	}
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
