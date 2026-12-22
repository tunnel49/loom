// Package githubtest is a stand-in GitHub API for the tests of the jobs that read a step's issue.
package githubtest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Token is the job token the stand-in takes.
const Token = "a-job-token"

// Issue is the one issue the stand-in has, tunnel49/loom-e2e#7. Nobody has written it since Author
// opened it, on the first day, unless an Editor changed its text or a Renamer its title, on the day
// given with them.
type Issue struct {
	Title, Body         string
	Author              string
	Editor, Renamer     string
	EditedOn, RenamedOn string // as 2026-12-02; empty: never
}

// GitHub serves issue, and the role in tunnel49/loom of each user in roles; it doesn't know another.
// Any other request, or one with another token, gets GitHub's own answer to it. It gives the API's
// address.
func GitHub(t *testing.T, issue Issue, roles map[string]string) string {
	t.Helper()
	mux := http.NewServeMux()
	answer := func(w http.ResponseWriter, status int, v any) {
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("GET /repos/tunnel49/loom/collaborators/{user}/permission", func(w http.ResponseWriter, r *http.Request) {
		role, ok := roles[r.PathValue("user")]
		if !ok {
			answer(w, http.StatusNotFound, map[string]string{"message": r.PathValue("user") + " is not a user"})
			return
		}
		answer(w, http.StatusOK, map[string]string{"role_name": role, "permission": "write"})
	})
	mux.HandleFunc("POST /graphql", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Query     string
			Variables struct {
				Owner, Name string
				Number      int
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || !strings.HasPrefix(in.Query, "query") {
			answer(w, http.StatusBadRequest, map[string]string{"message": "Problems parsing JSON"})
			return
		}
		if v := in.Variables; v.Owner != "tunnel49" || v.Name != "loom-e2e" || v.Number != 7 {
			answer(w, http.StatusOK, map[string]any{
				"data":   map[string]any{"repository": map[string]any{"issue": nil}},
				"errors": []any{map[string]string{"type": "NOT_FOUND", "message": NoSuchIssue}}})
			return
		}
		// A user GitHub no longer knows is null.
		user := func(login string) any {
			if login == "" {
				return nil
			}
			return map[string]string{"login": login}
		}
		renames := []any{}
		if issue.RenamedOn != "" {
			renames = append(renames, map[string]any{"createdAt": issue.RenamedOn + "T12:00:00Z", "actor": user(issue.Renamer)})
		}
		var edited any
		if issue.EditedOn != "" {
			edited = issue.EditedOn + "T12:00:00Z"
		}
		answer(w, http.StatusOK, map[string]any{"data": map[string]any{"repository": map[string]any{"issue": map[string]any{
			"title": issue.Title, "body": issue.Body,
			"createdAt": "2026-12-01T12:00:00Z", "author": user(issue.Author),
			"lastEditedAt": edited, "editor": user(issue.Editor),
			"timelineItems": map[string]any{"nodes": renames},
		}}}})
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+Token {
			answer(w, http.StatusUnauthorized, map[string]string{"message": BadToken})
			return
		}
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// GitHub's own messages.
const (
	NoSuchIssue = "Could not resolve to an Issue with that number."
	BadToken    = "Bad credentials"
)
