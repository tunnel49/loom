package githubtest

import (
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// PageSize is the most that the stand-in gives of a list in one answer.
const PageSize = 100

// servePull serves what REST tells of the pull request.
func servePull(t *testing.T, mux *http.ServeMux, answer func(http.ResponseWriter, int, any), p *Pull) {
	rest := map[string]any{
		"number": 8, "state": p.State, "html_url": "https://github.com/tunnel49/loom-e2e/pull/8",
		"user": map[string]any{"login": p.Author},
		"base": map[string]any{"ref": p.Base},
		"head": map[string]any{"ref": p.Branch, "sha": p.Head, "repo": map[string]any{"full_name": "tunnel49/loom-e2e"}},
	}
	mux.HandleFunc("GET /repos/tunnel49/loom-e2e/commits/{sha}/pulls", func(w http.ResponseWriter, r *http.Request) {
		list := []any{}
		sha := r.PathValue("sha")
		// Only the open ones: a pull request that was closed unmerged isn't listed.
		if p.State == "open" && (p.Head == "" || sha == p.Head || contains(p.Older, sha)) {
			found := rest
			if p.Head == "" { // the test doesn't know its commit's ID: any is the pull request's newest
				found = maps.Clone(rest)
				found["head"] = map[string]any{"ref": p.Branch, "sha": sha, "repo": map[string]any{"full_name": "tunnel49/loom-e2e"}}
			}
			list = append(list, found)
		}
		answer(w, http.StatusOK, list)
	})
	serveChecks(t, mux, answer, p)
	mux.HandleFunc("GET /repos/tunnel49/loom-e2e/pulls", func(w http.ResponseWriter, r *http.Request) {
		list := []any{}
		if r.URL.Query().Get("state") == "closed" && p.State == "closed" {
			list = append(list, rest)
		}
		answer(w, http.StatusOK, list)
	})
}

// serveChecks serves the check runs of the newest commit and the logs of those of GitHub Actions. A log is on a host of
// another name (localhost, where the API is on 127.0.0.1) that answers a request with a token, or without the key
// that the redirect carries, with a refusal.
func serveChecks(t *testing.T, mux *http.ServeMux, answer func(http.ResponseWriter, int, any), p *Pull) {
	logs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || r.URL.Query().Get("key") != "a-log-key" {
			answer(w, http.StatusForbidden, map[string]string{"message": "the log's host takes no token, only its key"})
			return
		}
		id, _ := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/log/"), 10, 64)
		for _, c := range p.Checks {
			if c.ID == id {
				io.WriteString(w, c.Log)
			}
		}
	}))
	t.Cleanup(logs.Close)
	host := strings.Replace(logs.URL, "127.0.0.1", "localhost", 1)
	mux.HandleFunc("GET /repos/tunnel49/loom-e2e/commits/{sha}/check-runs", func(w http.ResponseWriter, r *http.Request) {
		if p.ChecksRefusal != "" {
			answer(w, http.StatusForbidden, map[string]string{"message": p.ChecksRefusal})
			return
		}
		if r.PathValue("sha") != p.Head {
			answer(w, http.StatusOK, map[string]any{"total_count": 0, "check_runs": []any{}})
			return
		}
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		start := min((max(page, 1)-1)*PageSize, len(p.Checks))
		end := min(start+PageSize, len(p.Checks))
		runs := []any{}
		for _, c := range p.Checks[start:end] {
			status := c.Status
			if status == "" {
				status = "completed"
			}
			runs = append(runs, map[string]any{"id": c.ID, "name": c.Name, "status": status, "conclusion": c.Conclusion,
				"app": map[string]any{"slug": c.App}})
		}
		answer(w, http.StatusOK, map[string]any{"total_count": len(p.Checks), "check_runs": runs})
	})
	mux.HandleFunc("GET /repos/tunnel49/loom-e2e/check-runs/{id}/annotations", func(w http.ResponseWriter, r *http.Request) {
		notes := []any{}
		for _, c := range p.Checks {
			if strconv.FormatInt(c.ID, 10) != r.PathValue("id") {
				continue
			}
			if c.NotesRefusal != "" {
				answer(w, http.StatusForbidden, map[string]string{"message": c.NotesRefusal})
				return
			}
			for _, n := range c.Notes {
				notes = append(notes, map[string]string{"annotation_level": "failure", "message": n})
			}
		}
		answer(w, http.StatusOK, notes)
	})
	mux.HandleFunc("GET /repos/tunnel49/loom-e2e/actions/jobs/{id}/logs", func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		for _, c := range p.Checks {
			if c.ID != id || c.App != "github-actions" {
				continue
			}
			if c.LogRefusal != "" {
				answer(w, http.StatusForbidden, map[string]string{"message": c.LogRefusal})
				return
			}
			http.Redirect(w, r, host+"/log/"+r.PathValue("id")+"?key=a-log-key", http.StatusFound)
			return
		}
		answer(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
	})
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// answerPull answers a GraphQL query for the pull request.
func answerPull(w http.ResponseWriter, answer func(http.ResponseWriter, int, any), p *Pull, query, after string) {
	pullRequest := func(fields map[string]any) {
		answer(w, http.StatusOK, map[string]any{"data": map[string]any{"repository": map[string]any{"pullRequest": fields}}})
	}
	refuse := func(why string) {
		answer(w, http.StatusOK, map[string]any{"data": map[string]any{"repository": map[string]any{"pullRequest": nil}},
			"errors": []any{map[string]string{"type": "FORBIDDEN", "message": why}}})
	}
	if p.Refusal != "" {
		refuse(p.Refusal)
		return
	}
	// GraphQL gives an App's user without the [bot] that REST has at the end of its name.
	user := func(login string) any {
		if login == "" {
			return nil
		}
		if name, bot := strings.CutSuffix(login, "[bot]"); bot {
			return map[string]string{"__typename": "Bot", "login": name}
		}
		return map[string]string{"__typename": "User", "login": login}
	}
	node := func(t Text) map[string]any {
		var edited any
		if t.EditedAt != "" {
			edited = t.EditedAt
		}
		n := map[string]any{"fullDatabaseId": strconv.FormatInt(t.ID, 10), "body": t.Body, "createdAt": t.At, "author": user(t.Author), "lastEditedAt": edited, "editor": user(t.Editor)}
		if t.Path != "" {
			n["path"] = t.Path
			n["line"], n["originalLine"] = max(t.Line, 1), max(t.Line, 1) // GitHub gives a whole file's comment line 1
			if t.Outdated {
				n["line"] = nil
			}
		}
		return n
	}
	page := func(texts []Text, wrap func(map[string]any) map[string]any) map[string]any {
		start, _ := strconv.Atoi(after)
		end := min(start+PageSize, len(texts))
		nodes := []any{}
		for _, t := range texts[start:end] {
			nodes = append(nodes, wrap(node(t)))
		}
		info := map[string]any{"hasNextPage": end < len(texts), "endCursor": strconv.Itoa(end)}
		return map[string]any{"nodes": nodes, "pageInfo": info}
	}
	same := func(n map[string]any) map[string]any { return n }
	switch {
	case strings.Contains(query, "commits(last") && p.NoCommits:
		pullRequest(map[string]any{"commits": map[string]any{"nodes": []any{}}})
	case strings.Contains(query, "commits(last"):
		pullRequest(map[string]any{"commits": map[string]any{"nodes": []any{map[string]any{"commit": map[string]any{"committedDate": p.CommittedAt}}}}})
	case strings.Contains(query, "reviewThreads") && p.ThreadsRefusal != "":
		refuse(p.ThreadsRefusal)
	case strings.Contains(query, "reviewThreads"):
		// Each comment on a line is a thread of its own, and so open; then come the threads.
		threads := []Thread{}
		for _, t := range p.OnLines {
			threads = append(threads, Thread{Comments: []Text{t}})
		}
		threads = append(threads, p.Threads...)
		start, _ := strconv.Atoi(after)
		end := min(start+PageSize, len(threads))
		nodes := []any{}
		for i, th := range threads[start:end] {
			comments := []any{}
			for j, t := range th.Comments {
				// The ID of a thread's first comment, unless the test gave it, is ThreadID of the thread's place in the list.
				if t.ID == 0 {
					t.ID = ThreadID(start + i)
					if j > 0 {
						t.ID = 5000 + int64(10*(start+i)+j)
					}
				}
				comments = append(comments, node(t))
			}
			subject := "LINE"
			if th.Comments[0].Line == 0 {
				subject = "FILE"
			}
			nodes = append(nodes, map[string]any{"isResolved": th.Resolved, "subjectType": subject,
				"comments": map[string]any{"nodes": comments, "pageInfo": map[string]any{"hasNextPage": th.More, "endCursor": ""}}})
		}
		pullRequest(map[string]any{"reviewThreads": map[string]any{"nodes": nodes,
			"pageInfo": map[string]any{"hasNextPage": end < len(threads), "endCursor": strconv.Itoa(end)}}})
	case strings.Contains(query, "reviews("):
		pullRequest(map[string]any{"reviews": page(p.Reviews, same)})
	default:
		if p.Refused == "comments" {
			refuse("Resource not accessible by integration")
			return
		}
		pullRequest(map[string]any{"comments": page(p.Comments, same)})
	}
}

// answerComments gives a page of an issue's comments.
func answerComments(w http.ResponseWriter, answer func(http.ResponseWriter, int, any), repo string, texts []Text, after string) {
	user := func(login string) any {
		if login == "" {
			return nil
		}
		if name, bot := strings.CutSuffix(login, "[bot]"); bot {
			return map[string]string{"__typename": "Bot", "login": name}
		}
		return map[string]string{"__typename": "User", "login": login}
	}
	start, _ := strconv.Atoi(after)
	end := min(start+PageSize, len(texts))
	nodes := []any{}
	for i, t := range texts[start:end] {
		var edited any
		if t.EditedAt != "" {
			edited = t.EditedAt
		}
		url := t.URL
		if url == "" {
			url = fmt.Sprintf("https://github.com/tunnel49/%s/issues/7#issuecomment-%d", repo, 4_000_000_000+start+i)
		}
		nodes = append(nodes, map[string]any{"body": t.Body, "url": url, "createdAt": t.At, "author": user(t.Author), "lastEditedAt": edited, "editor": user(t.Editor)})
	}
	comments := map[string]any{"nodes": nodes, "pageInfo": map[string]any{"hasNextPage": end < len(texts), "endCursor": strconv.Itoa(end)}}
	answer(w, http.StatusOK, map[string]any{"data": map[string]any{"repository": map[string]any{"issue": map[string]any{"comments": comments}}}})
}

// ThreadID is the ID that the stand-in gives the first comment of the thread at place i, from 0, of its list: the threads
// that are comments on lines first, then Threads.
func ThreadID(i int) int64 { return 5058081001 + int64(i) }
