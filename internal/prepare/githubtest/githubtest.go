// Package githubtest is a stand-in GitHub API for the tests of the jobs that read a step's issue.
package githubtest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
)

// Token is the job token the stand-in takes.
const Token = "a-job-token"

// Issue is the one issue the stand-in has, tunnel49/loom-e2e#7. Its artifacts are numbered from 1.
type Issue struct {
	Title, Body string
	Artifacts   []Artifact
}

// Artifact is a document attached to an issue, with its versions from the oldest to the newest.
type Artifact struct {
	Name     string
	Type     string // empty: generic
	Versions []Version
}

// Version is an artifact's text as By wrote it; By is empty for a user GitHub no longer knows.
type Version struct{ Body, By string }

// WorkPackage gives the artifact that a step works on, with these versions.
func WorkPackage(versions ...Version) Artifact {
	return Artifact{Name: "Work package", Versions: versions}
}

// GitHub serves issue, and the role in tunnel49/loom of each user in roles; it doesn't know another.
// Any other request, or one with another token, gets GitHub's own answer to it. It gives the API's
// address.
func GitHub(t *testing.T, issue Issue, roles map[string]string) string {
	t.Helper()
	const path = "GET /repos/tunnel49/loom-e2e/issues/7"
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
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		answer(w, http.StatusNotFound, map[string]string{"message": NotFound})
	})
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		answer(w, http.StatusOK, map[string]any{"number": 7, "title": issue.Title, "body": issue.Body})
	})
	artifact := func(i int) map[string]any {
		a := issue.Artifacts[i]
		kind := a.Type
		if kind == "" {
			kind = "generic"
		}
		return map[string]any{"number": i + 1, "type": kind, "name": a.Name, "body": a.Versions[len(a.Versions)-1].Body}
	}
	mux.HandleFunc(path+"/artifacts", func(w http.ResponseWriter, r *http.Request) {
		list := []any{}
		for i := range issue.Artifacts {
			if a, kind := artifact(i), r.URL.Query().Get("type"); kind == "" || a["type"] == kind {
				list = append(list, a)
			}
		}
		answer(w, http.StatusOK, list)
	})
	mux.HandleFunc(path+"/artifacts/{number}", func(w http.ResponseWriter, r *http.Request) {
		n, err := strconv.Atoi(r.PathValue("number"))
		if err != nil || n < 1 || n > len(issue.Artifacts) {
			answer(w, http.StatusNotFound, map[string]string{"message": NotFound})
			return
		}
		versions := []any{}
		for i, v := range issue.Artifacts[n-1].Versions {
			var actor any // null for a user GitHub no longer knows
			if v.By != "" {
				actor = map[string]string{"login": v.By}
			}
			versions = append(versions, map[string]any{"version": i + 1, "name": issue.Artifacts[n-1].Name, "body": v.Body, "actor": actor})
		}
		slices.Reverse(versions)
		answer(w, http.StatusOK, map[string]any{"artifact": artifact(n - 1), "versions": versions, "has_next_page": false, "total_count": len(versions)})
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
	NotFound = "Not Found"
	BadToken = "Bad credentials"
)
