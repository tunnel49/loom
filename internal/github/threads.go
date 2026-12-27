package github

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// ReviewThread is a review thread of a pull request, as the finalize job needs to know it.
type ReviewThread struct {
	ID       string // GraphQL's, which resolving a thread takes
	Resolved bool
	// First is the database ID of its first comment, which REST answers a thread by, and URL that comment's address.
	First int64
	URL   string
	// Starter is who wrote the first comment, and Writers everyone who wrote or edited a comment in it, as REST names them,
	// the starter among them.
	Starter string
	Writers []string
	// Whole says whether Writers are all of them: a thread of more than 100 comments isn't read to its end.
	Whole bool
}

const threadsQuery = `query($owner: String!, $name: String!, $number: Int!, $after: String) {
  repository(owner: $owner, name: $name) {
    pullRequest(number: $number) {
      reviewThreads(first: 100, after: $after) {
        nodes {
          id isResolved
          comments(first: 100) {
            nodes { fullDatabaseId url author { __typename login } editor { __typename login } }
            pageInfo { hasNextPage }
          }
        }
        pageInfo { hasNextPage endCursor }
      }
    }
  }
}`

type graphqlUser struct {
	Typename string `json:"__typename"`
	Login    string
}

// rest gives the user's login as REST names it: GraphQL leaves out the [bot] at the end of an App's.
func (u *graphqlUser) rest() string {
	switch {
	case u == nil:
		return ""
	case u.Typename == "Bot":
		return u.Login + "[bot]"
	}
	return u.Login
}

// ReviewThreads gives every review thread of pull request number of repo, an owner/name.
func ReviewThreads(getenv func(string) string, repo string, number int) ([]ReviewThread, error) {
	owner, name, _ := strings.Cut(repo, "/")
	var all []ReviewThread
	var after any
	for {
		var answer struct {
			Data struct {
				Repository struct {
					PullRequest *struct {
						ReviewThreads struct {
							Nodes []struct {
								ID         string
								IsResolved bool
								Comments   struct {
									Nodes []struct {
										FullDatabaseID int64 `json:"fullDatabaseId,string"` // as a string, since it no longer fits GraphQL's Int, databaseId
										URL            string
										Author         *graphqlUser
										Editor         *graphqlUser
									}
									PageInfo struct{ HasNextPage bool }
								}
							}
							PageInfo struct {
								HasNextPage bool
								EndCursor   string
							}
						}
					}
				}
			}
		}
		vars := map[string]any{"owner": owner, "name": name, "number": number, "after": after}
		if err := Call(getenv, http.MethodPost, "/graphql", map[string]any{"query": threadsQuery, "variables": vars}, &answer); err != nil {
			return nil, fmt.Errorf("reading the review threads of pull request %d in %s: %w", number, repo, err)
		}
		pr := answer.Data.Repository.PullRequest
		if pr == nil {
			return nil, fmt.Errorf("reading the review threads of pull request %d in %s: GitHub has no such pull request", number, repo)
		}
		for _, n := range pr.ReviewThreads.Nodes {
			if len(n.Comments.Nodes) == 0 {
				continue
			}
			t := ReviewThread{ID: n.ID, Resolved: n.IsResolved, First: n.Comments.Nodes[0].FullDatabaseID, URL: n.Comments.Nodes[0].URL,
				Starter: n.Comments.Nodes[0].Author.rest(), Whole: !n.Comments.PageInfo.HasNextPage}
			for _, c := range n.Comments.Nodes {
				t.Writers = append(t.Writers, c.Author.rest())
				if c.Editor != nil {
					t.Writers = append(t.Writers, c.Editor.rest())
				}
			}
			all = append(all, t)
		}
		if !pr.ReviewThreads.PageInfo.HasNextPage {
			return all, nil
		}
		after = pr.ReviewThreads.PageInfo.EndCursor
	}
}

// Reply writes body in the review thread of pull request number of repo whose first comment has the database ID comment.
func Reply(getenv func(string) string, repo string, number int, comment int64, body string) error {
	return Call(getenv, http.MethodPost, fmt.Sprintf("/repos/%s/pulls/%d/comments/%d/replies", repo, number, comment),
		map[string]string{"body": body}, &struct{}{})
}

// Resolve resolves the review thread with the GraphQL ID id.
func Resolve(getenv func(string) string, id string) error {
	var answer struct {
		Data struct {
			ResolveReviewThread *struct{ Thread struct{ IsResolved bool } }
		}
	}
	err := Call(getenv, http.MethodPost, "/graphql", map[string]any{
		"query":     `mutation($id: ID!) { resolveReviewThread(input: {threadId: $id}) { thread { isResolved } } }`,
		"variables": map[string]any{"id": id},
	}, &answer)
	if err != nil {
		return err
	}
	if answer.Data.ResolveReviewThread == nil || !answer.Data.ResolveReviewThread.Thread.IsResolved {
		return errors.New("GitHub didn't resolve it")
	}
	return nil
}
