package prepare

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/tunnel49/loom/internal/github"
)

// subIssuesQuery asks for an issue's sub-issues, with the fields that issueQuery asks for, so that nobody can change a
// text in between. GitHub allows an issue at most 100 of them.
const subIssuesQuery = `query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    issue(number: $number) {
      subIssues(first: 100) {
        nodes {
          number state stateReason repository { nameWithOwner }
          ` + issueFields + `
        }
      }
    }
  }
}`

// subIssue is a sub-issue as GitHub answers subIssuesQuery.
type subIssue struct {
	issue
	Number      int
	State       string
	StateReason string
	Repository  struct{ NameWithOwner string }
}

// stateWords says in words how the sub-issue stands.
func (s subIssue) stateWords() string {
	switch {
	case s.State == "OPEN":
		return "open"
	case s.StateReason == "NOT_PLANNED":
		return "closed as not planned"
	case s.StateReason == "DUPLICATE":
		return "closed as a duplicate"
	}
	return "closed as completed"
}

// factoryWrote says whether the sub-issue is an issue of GITHUB_REPOSITORY, loom's own, that github-actions[bot], which is what a
// workflow's own token writes as, was the last to write: where every workflow is loom's.
func factoryWrote(getenv func(string) string, s subIssue) bool {
	return s.Repository.NameWithOwner == getenv("GITHUB_REPOSITORY") && s.lastWritingUser().restLogin() == "github-actions[bot]"
}

// readSubIssues gives what the agent is told of the sub-issues of issue number, open and closed: each with its number, its
// state, its title and its text. Of one that someone without Write in GITHUB_REPOSITORY was the last to write, and that
// the factory didn't write, out names the writer, and the agent is told neither title nor text.
func readSubIssues(getenv func(string) string, out io.Writer, number int) (string, error) {
	repo := getenv("REPOSITORY")
	owner, name, _ := strings.Cut(repo, "/")
	fail := func(err error) (string, error) {
		return "", fmt.Errorf("prepare: reading the sub-issues of %s#%d: %w", repo, number, err)
	}
	var answer struct {
		Data struct {
			Repository struct {
				Issue *struct{ SubIssues struct{ Nodes []subIssue } }
			}
		}
	}
	vars := map[string]any{"owner": owner, "name": name, "number": number}
	if err := github.Call(getenv, http.MethodPost, "/graphql", map[string]any{"query": subIssuesQuery, "variables": vars}, &answer); err != nil {
		return fail(err)
	}
	if answer.Data.Repository.Issue == nil {
		return fail(errors.New("GitHub has no such issue"))
	}
	subs := answer.Data.Repository.Issue.SubIssues.Nodes
	if len(subs) == 0 {
		return "\nThe issue has no sub-issues.\n", nil
	}
	told := "\nThe issue's sub-issues, open and closed:\n"
	roles := map[string]string{}
	for _, s := range subs {
		told += fmt.Sprintf("\n%s#%d (%s)", s.Repository.NameWithOwner, s.Number, s.stateWords())
		writer := s.lastWritingUser().restLogin()
		if !factoryWrote(getenv, s) {
			role, known := roles[writer]
			if !known && s.lastWritingUser().Login != "" {
				var err error
				if role, err = roleOf(getenv, writer); err != nil {
					return fail(err)
				}
				roles[writer] = role
			}
			if s.lastWritingUser().Login == "" || !writes(role) {
				who := fmt.Sprintf("%s, who lacks Write in %s (role: %s)", writer, getenv("GITHUB_REPOSITORY"), role)
				if s.lastWritingUser().Login == "" {
					who = "a user GitHub no longer knows"
				}
				fmt.Fprintf(out, "::notice::%s\n", annotation.Replace(fmt.Sprintf("prepare: left out the title and text of sub-issue %s#%d of %s#%d, last written by %s",
					s.Repository.NameWithOwner, s.Number, repo, number, who)))
				told += ": its title and text are left out, because someone without Write wrote it last\n"
				continue
			}
		}
		told += fmt.Sprintf(":\n\n# %s\n\n%s\n", s.Title, s.Body)
	}
	return told, nil
}
