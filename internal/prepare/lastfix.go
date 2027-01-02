package prepare

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/github"
)

// fixDiff writes what the commit that commit has checked out changed from its parent to fix.diff in its root, for an
// agent that is given the last fix. The checkout holds the parent.
func fixDiff(commit string) error {
	diff, err := git(commit, "diff", "--no-ext-diff", "--no-textconv", "HEAD^", "HEAD", "--")
	if err != nil {
		return fmt.Errorf("prepare: reading what the commit changed from its parent: %w", err)
	}
	return os.WriteFile(filepath.Join(commit, "fix.diff"), []byte(diff), 0o644)
}

// readOpenFindings gives what a reviewer that is given the last fix is told of pull request p, whose newest commit is
// the fix: each finding in a thread that the factory's App started and that was open when the fix began, with the
// first comment's ID, and what others wrote in it. A thread is open then if it is open now, or if it is closed and the
// App answered in it with a link to the fix's commit, which finalize writes before it closes a thread. A thread whose first comment is
// younger than the commit was started by another reviewer of it. The fix's own answers aren't told, and nor is that
// a thread is closed; what someone without Write wrote is left out, and the log, out, names whose it was.
func readOpenFindings(getenv func(string) string, out io.Writer, p github.PullRequest) (string, error) {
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
	threads, err := pages(getenv, threadsQuery, vars, func(p pullLists) connection[thread] { return p.ReviewThreads })
	if err != nil {
		return fail("comments on lines", err)
	}
	tl := &teller{getenv: getenv, out: out, repo: repo, number: p.Number, roles: map[string]string{}}
	link := "/commit/" + p.Head.SHA
	told := ""
	for _, th := range threads {
		if len(th.Comments.Nodes) == 0 || th.Comments.Nodes[0].Author.restLogin() != FactoryApp {
			continue
		}
		if th.Comments.PageInfo.HasNextPage {
			return fail("comments on lines", fmt.Errorf("a thread has more than %d comments, which the step doesn't read", 100))
		}
		first := th.Comments.Nodes[0]
		if first.CreatedAt > since {
			continue
		}
		block, err := tl.threadBlock(th, first.FullDatabaseID, link)
		if err != nil {
			return fail("roles of the writers", err)
		}
		told += block
	}
	if told == "" {
		return "\nNo finding of the reviewers on the pull request " + p.HTMLURL + " was open when its newest commit, the last fix, began.\n", nil
	}
	return "\nThe findings of the reviewers on the pull request " + p.HTMLURL + " that were open when its newest commit, the last fix, began, each with what was written in its thread:\n" + told, nil
}

// threadBlock gives what is told of thread th, whose first comment has the ID id: nothing if it was closed before the fix
// began. The fix's answer is known by its author, whoever edited it since.
func (tl *teller) threadBlock(th thread, id int64, link string) (string, error) {
	var texts []text
	answered := false
	for i, w := range th.Comments.Nodes {
		t := inThread(th, w)
		t.thread = id
		if i > 0 && t.author.restLogin() == FactoryApp && strings.Contains(w.Body, link) {
			answered = true // the fix's own answer
			continue
		}
		texts = append(texts, t)
	}
	if th.IsResolved && !answered {
		return "", nil
	}
	block := ""
	for i, t := range texts {
		ok, err := tl.allowed(t, true)
		if err != nil {
			return "", err
		}
		if !ok {
			if i == 0 { // a finding that someone else changed is told of no more
				return "", nil
			}
			continue
		}
		if i == 0 {
			block = fmt.Sprintf("\nThe finding in thread %d, on %s:\n\n%s\n", t.thread, t.place(), t.body)
			continue
		}
		block += fmt.Sprintf("\n%s wrote this in thread %d:\n\n%s\n", t.writer, t.thread, t.body)
	}
	return block, nil
}
