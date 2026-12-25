package prepare

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/tunnel49/loom/internal/github"
)

// issueCommentsQuery asks for a page of an issue's comments, each with its text and who wrote it, so that nobody can change
// the text in between.
const issueCommentsQuery = `query($owner: String!, $name: String!, $number: Int!, $first: Int!, $after: String) {
  repository(owner: $owner, name: $name) {
    issue(number: $number) {
      comments(first: $first, after: $after) {
        nodes { body createdAt author { __typename login } lastEditedAt editor { __typename login } }
        pageInfo { hasNextPage endCursor }
      }
    }
  }
}`

// readDiscussion gives what the agent is told of the comments on issue number, the oldest first, each with who wrote it
// and word for word: those that someone with Write in GITHUB_REPOSITORY was the last to write. Of the others out names
// the writer, and not the text. The issue's own text is told by the caller.
func readDiscussion(getenv func(string) string, out io.Writer, number int) (string, error) {
	repo := getenv("REPOSITORY")
	owner, name, _ := strings.Cut(repo, "/")
	fail := func(err error) (string, error) {
		return "", fmt.Errorf("prepare: reading the comments of %s#%d: %w", repo, number, err)
	}
	var all []written
	var after any
	for {
		var answer struct {
			Data struct {
				Repository struct {
					Issue *struct{ Comments connection[written] }
				}
			}
		}
		vars := map[string]any{"owner": owner, "name": name, "number": number, "first": pageSize, "after": after}
		if err := github.Call(getenv, http.MethodPost, "/graphql", map[string]any{"query": issueCommentsQuery, "variables": vars}, &answer); err != nil {
			return fail(err)
		}
		if answer.Data.Repository.Issue == nil {
			return fail(errors.New("GitHub has no such issue"))
		}
		c := answer.Data.Repository.Issue.Comments
		all = append(all, c.Nodes...)
		if !c.PageInfo.HasNextPage {
			break
		}
		after = c.PageInfo.EndCursor
	}
	roles := map[string]string{}
	told := ""
	for _, w := range all {
		t := text{kind: "comment", createdAt: w.CreatedAt, author: w.Author, lastEditedAt: w.LastEditedAt, editor: w.Editor}
		t.last()
		role, known := roles[t.writer]
		if !known && t.writer != "" {
			var err error
			if role, err = roleOf(getenv, t.writer); err != nil {
				return fail(err)
			}
			roles[t.writer] = role
		}
		if t.writer == "" || !writes(role) {
			who := fmt.Sprintf("%s, who lacks Write in %s (role: %s)", t.writer, getenv("GITHUB_REPOSITORY"), role)
			if t.writer == "" {
				who = "a user GitHub no longer knows"
			}
			fmt.Fprintf(out, "::notice::%s\n", annotation.Replace(fmt.Sprintf("prepare: left out a comment on %s#%d, last written by %s", repo, number, who)))
			continue
		}
		told += fmt.Sprintf("\n%s wrote this comment:\n\n%s\n", t.writer, w.Body)
	}
	if told == "" {
		return "\nThe Task's discussion: there are no comments on it.\n", nil
	}
	return "\nThe Task's discussion, the comments on it, oldest first:\n" + told, nil
}
