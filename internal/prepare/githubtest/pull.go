package githubtest

import (
	"net/http"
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
		if p.State == "open" && (sha == p.Head || contains(p.Older, sha)) {
			list = append(list, rest)
		}
		answer(w, http.StatusOK, list)
	})
	mux.HandleFunc("GET /repos/tunnel49/loom-e2e/pulls", func(w http.ResponseWriter, r *http.Request) {
		list := []any{}
		if r.URL.Query().Get("state") == "closed" && p.State == "closed" {
			list = append(list, rest)
		}
		answer(w, http.StatusOK, list)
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
		n := map[string]any{"body": t.Body, "createdAt": t.At, "author": user(t.Author), "lastEditedAt": edited, "editor": user(t.Editor)}
		if t.Path != "" {
			n["path"], n["line"], n["originalLine"] = t.Path, t.Line, t.Line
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
	case strings.Contains(query, "commits(last"):
		pullRequest(map[string]any{"commits": map[string]any{"nodes": []any{map[string]any{"commit": map[string]any{"committedDate": p.CommittedAt}}}}})
	case strings.Contains(query, "reviewThreads"):
		// Each comment on a line is a thread of its own.
		pullRequest(map[string]any{"reviewThreads": page(p.OnLines, func(n map[string]any) map[string]any {
			return map[string]any{"comments": map[string]any{"nodes": []any{n}, "pageInfo": map[string]any{"hasNextPage": false, "endCursor": ""}}}
		})})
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
