package prepare

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"slices"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/github"
)

// FactoryApp is the user that finalize opens its pull requests as.
const FactoryApp = "tunnel49-loom-finalize[bot]"

// pageSize is how many of a list GraphQL is asked for at once, which is the most it gives.
const pageSize = 100

// fixedPullRequest gives the open pull request that the step fix works on: the one of the factory's for ISSUE whose
// head is the commit checked out in COMMIT_DIR.
func fixedPullRequest(getenv func(string) string) (github.PullRequest, string, error) {
	return pullRequestEndingIn(getenv, "the step "+definition.Fix+" works on")
}

// pullRequestEndingIn is fixedPullRequest for a step that needs the pull request that what names: "the step fix works on".
func pullRequestEndingIn(getenv func(string) string, what string) (github.PullRequest, string, error) {
	repo, issue := getenv("REPOSITORY"), getenv("ISSUE")
	if issue == "" {
		return github.PullRequest{}, "", fmt.Errorf("prepare: %s the pull request of an issue, and there is no issue", what)
	}
	var refusal bytes.Buffer
	cmd := exec.Command("git", "-C", getenv("COMMIT_DIR"), "rev-parse", "HEAD")
	cmd.Stderr = &refusal
	out, err := cmd.Output()
	if err != nil {
		return github.PullRequest{}, "", fmt.Errorf("prepare: reading the commit's ID: git rev-parse: %w\n%s", err, bytes.TrimSpace(refusal.Bytes()))
	}
	commit := strings.TrimSpace(string(out))
	found, err := github.FactoryPullRequests(getenv, repo, FactoryApp, issue, commit)
	if err != nil {
		return github.PullRequest{}, "", fmt.Errorf("prepare: %w", err)
	}
	for _, p := range found {
		if p.State == "open" && p.Head.SHA == commit {
			return p, commit, nil
		}
	}
	return github.PullRequest{}, "", fmt.Errorf("prepare: commit %s: no open pull request of the factory's for %s#%s ends in it", commit, repo, issue)
}

// text is something written on a pull request.
type text struct {
	kind         string // comment, review or line comment
	body         string
	writer       string // the last one to write it
	at           string // when, RFC 3339 in UTC, so it sorts as text
	path         string
	line         int   // 0: none
	outdated     bool  // line is one of an older commit
	thread       int64 // for a text in a thread: the ID of the thread's first comment
	createdAt    string
	author       user
	lastEditedAt string
	editor       user
}

// last sets who wrote the text last, and when.
func (t *text) last() {
	t.writer, t.at = t.author.restLogin(), t.createdAt
	if t.lastEditedAt > t.createdAt {
		t.writer, t.at = t.editor.restLogin(), t.lastEditedAt
	}
}

// place is where t stands, in words.
func (t text) place() string {
	switch {
	case t.line == 0:
		return t.path + ", on no line"
	case t.outdated:
		return fmt.Sprintf("%s, line %d of an older commit", t.path, t.line)
	}
	return fmt.Sprintf("%s, line %d", t.path, t.line)
}

// connection is a list of GraphQL's, in pages.
type connection[T any] struct {
	Nodes    []T
	PageInfo struct {
		HasNextPage bool
		EndCursor   string
	}
}

type written struct {
	FullDatabaseID int64 `json:"fullDatabaseId,string"` // as a string, since it no longer fits GraphQL's Int, databaseId
	Body           string
	URL            string // its address, when the query asks for it
	CreatedAt      string
	Author         user
	LastEditedAt   string
	Editor         user
	Path           string
	Line           *int
	OriginalLine   *int
}

// pullLists are the lists of a pull request that the queries ask for, one each.
type pullLists struct {
	Comments, Reviews connection[written]
	ReviewThreads     connection[thread]
}

type thread struct {
	IsResolved  bool
	SubjectType string // LINE or FILE; for FILE GitHub gives line 1
	Comments    connection[written]
}

const written_ = `body createdAt author { __typename login } lastEditedAt editor { __typename login }`

// pullQuery is the query for one list of the pull request's, which lists, and the fields of each of its nodes.
func pullQuery(list, nodes string) string {
	return `query($owner: String!, $name: String!, $number: Int!, $first: Int!, $after: String) {
  repository(owner: $owner, name: $name) {
    pullRequest(number: $number) {
      ` + list + `(first: $first, after: $after) {
        nodes { ` + nodes + ` }
        pageInfo { hasNextPage endCursor }
      }
    }
  }
}`
}

var (
	commitQuery = `query($owner: String!, $name: String!, $number: Int!) {
  repository(owner: $owner, name: $name) {
    pullRequest(number: $number) { commits(last: 1) { nodes { commit { committedDate } } } }
  }
}`
	commentsQuery = pullQuery("comments", written_)
	reviewsQuery  = pullQuery("reviews", written_)
	threadsQuery  = pullQuery("reviewThreads", "isResolved subjectType comments(first: 100) { nodes { fullDatabaseId "+written_+" path line originalLine } pageInfo { hasNextPage endCursor } }")
)

// pages reads every page of the list that query asks for.
func pages[T any](getenv func(string) string, query string, vars map[string]any, list func(pullLists) connection[T]) ([]T, error) {
	var all []T
	var after any
	for {
		var answer struct {
			Data struct {
				Repository struct {
					PullRequest *pullLists
				}
			}
		}
		v := map[string]any{"first": pageSize, "after": after}
		for k, x := range vars {
			v[k] = x
		}
		if err := github.Call(getenv, http.MethodPost, "/graphql", map[string]any{"query": query, "variables": v}, &answer); err != nil {
			return nil, err
		}
		if answer.Data.Repository.PullRequest == nil {
			return nil, errors.New("GitHub has no such pull request")
		}
		c := list(*answer.Data.Repository.PullRequest)
		all = append(all, c.Nodes...)
		if !c.PageInfo.HasNextPage {
			return all, nil
		}
		after = c.PageInfo.EndCursor
	}
}

// readPullRequest gives what the step fix's agent is told of pull request p: first what stands in each open review thread
// that the factory's App started, then each comment on it, each comment on a line
// of it and each review's text that someone with Write in GITHUB_REPOSITORY was the last to write after its newest
// commit, oldest first. A text that someone else was the last to write is left out, and the log, out, names who.
// After them come the checks of its newest commit that failed (checks.go).
func readPullRequest(getenv func(string) string, out io.Writer, p github.PullRequest) (string, error) {
	said, err := readTexts(getenv, out, p)
	if err != nil {
		return "", err
	}
	failed, running, err := readChecks(getenv, getenv("REPOSITORY"), p.Head.SHA)
	if err != nil {
		return "", err
	}
	if said == "" && failed == "" {
		msg := fmt.Sprintf("prepare: nothing on %s says what to fix: nobody with Write in %s has written on it since its newest commit, %s has no open thread there, and none of that commit's checks has failed", p.HTMLURL, getenv("GITHUB_REPOSITORY"), FactoryApp)
		if len(running) > 0 {
			msg += "; still running: " + strings.Join(running, ", ")
		}
		return "", errors.New(msg)
	}
	return said + failed, nil
}

// readTexts gives what the reviewers' open threads say, then what people wrote, as readPullRequest does, and nothing if
// there is neither.
func readTexts(getenv func(string) string, out io.Writer, p github.PullRequest) (string, error) { //nolint:gocognit // older than the limit
	repo := getenv("REPOSITORY")
	owner, name, _ := strings.Cut(repo, "/")
	vars := map[string]any{"owner": owner, "name": name, "number": p.Number}
	fail := func(what string, err error) (string, error) {
		return "", fmt.Errorf("prepare: reading the %s of %s#%d: %w", what, repo, p.Number, err)
	}
	since, err := committedAt(getenv, repo, p.Number)
	if err != nil {
		return fail("newest commit", err)
	}

	var texts []text
	add := func(kind string, w written) { texts = append(texts, toText(kind, w)) }
	comments, err := pages(getenv, commentsQuery, vars, func(p pullLists) connection[written] {
		return p.Comments
	})
	if err != nil {
		return fail("comments", err)
	}
	for _, w := range comments {
		add("comment", w)
	}
	reviews, err := pages(getenv, reviewsQuery, vars, func(p pullLists) connection[written] {
		return p.Reviews
	})
	if err != nil {
		return fail("reviews", err)
	}
	for _, w := range reviews {
		// A review that says nothing beside its comments on lines.
		if strings.TrimSpace(w.Body) != "" {
			add("review", w)
		}
	}
	threads, err := pages(getenv, threadsQuery, vars, func(p pullLists) connection[thread] {
		return p.ReviewThreads
	})
	if err != nil {
		return fail("comments on lines", err)
	}
	var reviewers []text // what stands in the open threads that the factory's App started, thread by thread
	for _, th := range threads {
		if th.Comments.PageInfo.HasNextPage {
			return fail("comments on lines", fmt.Errorf("a thread has more than %d comments, which the step doesn't read", 100))
		}
		if len(th.Comments.Nodes) > 0 && th.Comments.Nodes[0].Author.restLogin() == FactoryApp {
			if th.IsResolved { // whoever resolved it wants it left alone, with what was answered in it
				continue
			}
			for _, w := range th.Comments.Nodes {
				t := inThread(th, w)
				t.thread = th.Comments.Nodes[0].FullDatabaseID
				reviewers = append(reviewers, t)
			}
			continue
		}
		for _, w := range th.Comments.Nodes {
			texts = append(texts, inThread(th, w))
		}
	}

	slices.SortStableFunc(texts, func(a, b text) int { return strings.Compare(a.at, b.at) })
	tl := &teller{getenv: getenv, out: out, repo: repo, number: p.Number, roles: map[string]string{}}
	allowed := tl.allowed
	inThreads := ""
	for _, t := range reviewers {
		ok, err := allowed(t, true)
		if err != nil {
			return fail("roles of the writers", err)
		}
		if !ok {
			continue
		}
		inThreads += fmt.Sprintf("\n%s wrote this in thread %d on %s:\n\n%s\n", t.writer, t.thread, t.place(), t.body)
	}
	told := ""
	for _, t := range texts {
		if t.at <= since {
			continue
		}
		ok, err := allowed(t, false)
		if err != nil {
			return fail("roles of the writers", err)
		}
		if !ok {
			continue
		}
		who := t.writer
		switch t.kind {
		case "line comment":
			told += fmt.Sprintf("\n%s wrote this comment on %s:\n\n%s\n", who, t.place(), t.body)
		case "review":
			told += fmt.Sprintf("\n%s wrote this review:\n\n%s\n", who, t.body)
		default:
			told += fmt.Sprintf("\n%s wrote this comment:\n\n%s\n", who, t.body)
		}
	}
	result := ""
	if inThreads != "" {
		result = fmt.Sprintf("\nThe open threads of the reviewers on the pull request %s, each with what was written in it, oldest first:\n%s", p.HTMLURL, inThreads)
	}
	if told != "" {
		result += fmt.Sprintf("\nWhat was written on the pull request %s since its newest commit, oldest first:\n%s", p.HTMLURL, told)
	}
	return result, nil
}

// toText gives what w says as a text of kind, with who wrote it last and when.
func toText(kind string, w written) text {
	t := text{kind: kind, body: w.Body, path: w.Path, createdAt: w.CreatedAt, author: w.Author, lastEditedAt: w.LastEditedAt, editor: w.Editor}
	if w.Line != nil {
		t.line = *w.Line
	} else if w.OriginalLine != nil {
		t.line, t.outdated = *w.OriginalLine, true
	}
	t.last()
	return t
}

// inThread gives w, a comment of thread th, as a text.
func inThread(th thread, w written) text {
	if th.SubjectType == "FILE" {
		w.Line, w.OriginalLine = nil, nil
	}
	return toText("line comment", w)
}

// committedAt gives when the newest commit of pull request number of repo was committed.
func committedAt(getenv func(string) string, repo string, number int) (string, error) {
	owner, name, _ := strings.Cut(repo, "/")
	var committed struct {
		Data struct {
			Repository struct {
				PullRequest *struct {
					Commits struct {
						Nodes []struct {
							Commit struct{ CommittedDate string }
						}
					}
				}
			}
		}
	}
	vars := map[string]any{"owner": owner, "name": name, "number": number}
	if err := github.Call(getenv, http.MethodPost, "/graphql", map[string]any{"query": commitQuery, "variables": vars}, &committed); err != nil {
		return "", err
	}
	pr := committed.Data.Repository.PullRequest
	if pr == nil || len(pr.Commits.Nodes) == 0 {
		return "", errors.New("GitHub has no commit of it")
	}
	return pr.Commits.Nodes[0].Commit.CommittedDate, nil
}

// teller says which texts of a pull request an agent may be told, and logs whose the others were.
type teller struct {
	getenv func(string) string
	out    io.Writer
	repo   string
	number int
	roles  map[string]string // by login
}

// allowed says whether t may be told, and if not, logs whose it was and none of its text. inThread is whether the
// factory's App may be its writer.
func (tl *teller) allowed(t text, inThread bool) (bool, error) {
	if inThread && t.writer == FactoryApp {
		return true, nil
	}
	role, known := tl.roles[t.writer]
	if !known && t.writer != "" {
		var err error
		if role, err = roleOf(tl.getenv, t.writer); err != nil {
			return false, err
		}
	}
	tl.roles[t.writer] = role
	if t.writer == "" || !writes(role) {
		who := fmt.Sprintf("%s, who lacks Write in %s (role: %s)", t.writer, tl.getenv("GITHUB_REPOSITORY"), role)
		if t.writer == "" {
			who = "a user GitHub no longer knows"
		}
		fmt.Fprintf(tl.out, "::notice::%s\n", annotation.Replace(fmt.Sprintf("prepare: left out a %s on %s#%d, last written by %s", t.kind, tl.repo, tl.number, who)))
		return false, nil
	}
	return true, nil
}
