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
        nodes { body url createdAt author { __typename login } lastEditedAt editor { __typename login } }
        pageInfo { hasNextPage endCursor }
      }
    }
  }
}`

// answerMark is what an answer of the factory begins with. Anyone can copy it, so it counts only with who wrote the comment
// last, and in loom's own repository (factoryAnswer).
const answerMark = "<!-- loom:answer"

// factoryAnswer says whether the comment is an answer of the factory: on an issue of GITHUB_REPOSITORY, loom's own, where
// every workflow is loom's, it begins with the mark and the last to write it is github-actions[bot], which is what a
// workflow's own token writes as.
func factoryAnswer(getenv func(string) string, t text) bool {
	return getenv("REPOSITORY") == getenv("GITHUB_REPOSITORY") && t.writer == "github-actions[bot]" && strings.HasPrefix(t.body, answerMark)
}

// noDesignMark is what the factory's comment begins with when its flow wrote no design for a Task. It counts like answerMark,
// but it isn't an answer.
const noDesignMark = "<!-- loom:no-design"

// factoryNoDesign says whether the comment is the factory's reason for no design, on the same terms as factoryAnswer.
func factoryNoDesign(getenv func(string) string, t text) bool {
	return getenv("REPOSITORY") == getenv("GITHUB_REPOSITORY") && t.writer == "github-actions[bot]" && strings.HasPrefix(t.body, noDesignMark)
}

// readDiscussion gives what the agent is told of the comments on issue number, the oldest first, each with who wrote it,
// its address, when it was last written, and word for word: those that someone with Write in GITHUB_REPOSITORY was the last to write, the
// factory's own answers, and its reason for writing no design, which it is told as the factory's. Of the others out names the writer, and not the text.
// readTo is the address of the newest comment told, empty when there is none. The issue's own text is told by the
// caller; taskAt is when it was last written, which is told here, so that the agent sees which is newer. For a signed Task (signed) it
// is told instead that the title and text are the approved ones.
func readDiscussion(getenv func(string) string, out io.Writer, number int, taskAt string, signed bool) (told, readTo string, err error) {
	repo := getenv("REPOSITORY")
	owner, name, _ := strings.Cut(repo, "/")
	fail := func(err error) (string, string, error) {
		return "", "", fmt.Errorf("prepare: reading the comments of %s#%d: %w", repo, number, err)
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
	for _, w := range all {
		t := text{kind: "comment", body: w.Body, createdAt: w.CreatedAt, author: w.Author, lastEditedAt: w.LastEditedAt, editor: w.Editor}
		t.last()
		if factoryAnswer(getenv, t) {
			told += fmt.Sprintf("\n[%s] The factory wrote this answer (%s):\n\n%s\n", t.at, w.URL, w.Body)
			readTo = w.URL
			continue
		}
		if factoryNoDesign(getenv, t) {
			// It names no comment that was read, so readTo stays.
			told += fmt.Sprintf("\n[%s] The factory wrote no design for this Task, and said why (%s):\n\n%s\n", t.at, w.URL, w.Body)
			continue
		}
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
		told += fmt.Sprintf("\n[%s] %s wrote this comment (%s):\n\n%s\n", t.at, t.writer, w.URL, w.Body)
		readTo = w.URL
	}
	if told == "" {
		return "\nThe Task's discussion: there are no comments on it.\n", "", nil
	}
	written := fmt.Sprintf("were last written %s", taskAt)
	if signed {
		written = "are those that were approved"
	}
	return fmt.Sprintf("\nThe Task's discussion, the comments on it, oldest first, each with when it was last written. The Task's title and text above %s.\n", written) + told, readTo, nil
}
