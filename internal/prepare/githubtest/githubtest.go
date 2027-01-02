// Package githubtest is a stand-in GitHub API for the tests of the jobs that read a step's issue.
package githubtest

import (
	"encoding/base64"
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
	// Comments are the comments on it, oldest first. CommentsRefusal is why GitHub gives none of them; empty: it does.
	Comments        []Text
	CommentsRefusal string
	// SubIssues are the issue's sub-issues. SubIssuesRefusal is why GitHub gives none of them; empty: it does.
	SubIssues        []SubIssue
	SubIssuesRefusal string
	// Compare is what it answers when asked where a commit of tunnel49/loom-e2e left main; nil: it knows no commit.
	Compare *Compare
	// InLoom: the issue is tunnel49/loom#7, where the factory's own answers count, and not tunnel49/loom-e2e#7.
	InLoom bool
}

// SubIssue is a sub-issue of the issue. Nobody has written it since Author opened it, unless an Editor changed it. Repository
// is the repository's name in tunnel49, loom when it is empty; State is OPEN or CLOSED, and Reason, for a closed one, COMPLETED
// or NOT_PLANNED.
type SubIssue struct {
	Number         int
	Repository     string
	State, Reason  string
	Title, Body    string
	Author, Editor string
}

// Compare says where a commit left main: MergeBase gives the commit where it did, from the commit asked about. Refusal,
// when it isn't empty, is why GitHub gives none: it answers 500.
type Compare struct {
	MergeBase func(commit string) string
	Refusal   string
}

// repository is the name of the repository in tunnel49 that the issue is in.
func (i Issue) repository() string {
	if i.InLoom {
		return "loom"
	}
	return "loom-e2e"
}

// GitHub serves issue, and the role in tunnel49/loom of each user in roles; it doesn't know another.
// Any other request, or one with another token, gets GitHub's own answer to it. It gives the API's
// address.
func GitHub(t *testing.T, issue Issue, roles map[string]string) string {
	t.Helper()
	return GitHubWith(t, issue, roles, nil)
}

// Text is something written on a pull request. Nobody has changed it since Author wrote it at At, unless an Editor did
// at EditedAt. A comment on a line has the Path and Line.
type Text struct {
	ID               int64  // GitHub's database ID of the comment; 0: the stand-in gives one to those in threads (ThreadID)
	Body, Author, At string // At is as 2026-12-02T12:00:00Z
	// URL is the comment's address; empty: one is made up, with a number above 32 bits, as GitHub's are.
	URL              string
	Editor, EditedAt string // empty: never
	Path             string
	Line             int
	Outdated         bool // Line is one of an older commit, and GitHub gives no line of the newest
}

// Pull is the one pull request the stand-in has, tunnel49/loom-e2e#8. Its newest commit is Head, committed at CommittedAt;
// A Head that is empty stands for the ID of whatever commit it is asked about.
// Older are commits before it, which GitHub also lists it for while it is open.
type Pull struct {
	State, Author, Branch, Base string // as open, tunnel49-loom-finalize[bot], implement/7-count-words, main
	Head, CommittedAt           string
	Older                       []string
	Comments, Reviews, OnLines  []Text
	// Threads are review threads of several comments each, oldest first; OnLines are threads of one comment.
	Threads []Thread
	// Refusal is why GitHub gives none of its texts; empty: it does. Refused names the list it refuses alone: comments.
	Refusal, Refused string
	// NoCommits: GitHub lists no commit of it. ThreadsRefusal is why it gives none of its review threads.
	NoCommits      bool
	ThreadsRefusal string
	// Checks are the check runs of the newest commit, as GitHub lists them. ChecksRefusal is why it lists none.
	Checks        []Check
	ChecksRefusal string
}

// Thread is a review thread. Its path and line are those of its comments; a line of 0 is none, a thread on a whole file.
type Thread struct {
	Resolved bool
	Comments []Text
	// More: GitHub says that the thread has more comments than it gives.
	More bool
}

// Check is a check run. Its log, if it ran in GitHub Actions (App is github-actions), GitHub gives with a redirect to
// another host, which takes no token; LogRefusal is why it doesn't give it.
type Check struct {
	ID                 int64
	Name, App          string
	Status, Conclusion string // as completed and failure; Status empty is completed
	Log, LogRefusal    string
	Notes              []string // what GitHub noted on it, as why it was cancelled
	NotesRefusal       string   // why it doesn't give them
}

// GitHubWith is GitHub with pull request 8 of loom-e2e as well, if pull isn't nil.
func GitHubWith(t *testing.T, issue Issue, roles map[string]string, pull *Pull) string {
	t.Helper()
	return GitHubWithHistory(t, issue, roles, pull, nil)
}

// History is what the stand-in knows of the history of tunnel49/loom-e2e, when it isn't nil: the commit that last
// edited the change it is asked about, Edited, and the specs as they were in it, by name. A spec that isn't there
// wasn't in that commit. The messages, when they aren't empty, are why GitHub refuses to give the commit or a spec.
type History struct {
	Edited                      string
	Specs                       map[string]string
	CommitsRefusal, SpecRefusal string
}

// GitHubWithHistory is GitHubWith with history as well, if it isn't nil.
func GitHubWithHistory(t *testing.T, issue Issue, roles map[string]string, pull *Pull, history *History) string {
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
	if c := issue.Compare; c != nil {
		mux.HandleFunc("GET /repos/tunnel49/loom-e2e/compare/{range}", func(w http.ResponseWriter, r *http.Request) {
			if c.Refusal != "" {
				answer(w, http.StatusInternalServerError, map[string]string{"message": c.Refusal})
				return
			}
			commit, ok := strings.CutPrefix(r.PathValue("range"), "main...")
			if !ok {
				answer(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
				return
			}
			answer(w, http.StatusOK, map[string]any{"merge_base_commit": map[string]string{"sha": c.MergeBase(commit)}})
		})
	}
	if history != nil {
		mux.HandleFunc("GET /repos/tunnel49/loom-e2e/commits", func(w http.ResponseWriter, r *http.Request) {
			if history.CommitsRefusal != "" {
				answer(w, http.StatusForbidden, map[string]string{"message": history.CommitsRefusal})
				return
			}
			if r.URL.Query().Get("per_page") != "1" || !strings.HasPrefix(r.URL.Query().Get("path"), "openspec/changes/") || r.URL.Query().Get("sha") == "" {
				answer(w, http.StatusUnprocessableEntity, map[string]string{"message": "Unexpected query"})
				return
			}
			answer(w, http.StatusOK, []map[string]string{{"sha": history.Edited}})
		})
		mux.HandleFunc("GET /repos/tunnel49/loom-e2e/contents/openspec/specs/{spec}/spec.md", func(w http.ResponseWriter, r *http.Request) {
			if history.SpecRefusal != "" {
				answer(w, http.StatusForbidden, map[string]string{"message": history.SpecRefusal})
				return
			}
			text, ok := history.Specs[r.PathValue("spec")]
			if !ok || r.URL.Query().Get("ref") != history.Edited {
				answer(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
				return
			}
			answer(w, http.StatusOK, map[string]string{"encoding": "base64", "content": base64.StdEncoding.EncodeToString([]byte(text))})
		})
	}
	if pull != nil {
		servePull(t, mux, answer, pull)
	}
	mux.HandleFunc("POST /graphql", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Query     string
			Variables struct {
				Owner, Name string
				Number      int
				First       int
				After       string
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || !strings.HasPrefix(in.Query, "query") {
			answer(w, http.StatusBadRequest, map[string]string{"message": "Problems parsing JSON"})
			return
		}
		if strings.Contains(in.Query, "subIssues(") {
			if issue.SubIssuesRefusal != "" {
				answer(w, http.StatusOK, map[string]any{"data": map[string]any{"repository": map[string]any{"issue": nil}},
					"errors": []any{map[string]string{"type": "FORBIDDEN", "message": issue.SubIssuesRefusal}}})
				return
			}
			answerSubIssues(w, answer, issue.SubIssues)
			return
		}
		if strings.Contains(in.Query, "comments(") && !strings.Contains(in.Query, "pullRequest(") {
			if issue.CommentsRefusal != "" {
				answer(w, http.StatusOK, map[string]any{"data": map[string]any{"repository": map[string]any{"issue": nil}},
					"errors": []any{map[string]string{"type": "FORBIDDEN", "message": issue.CommentsRefusal}}})
				return
			}
			answerComments(w, answer, issue.repository(), issue.Comments, in.Variables.After)
			return
		}
		if strings.Contains(in.Query, "pullRequest(") {
			if pull == nil || in.Variables.Owner != "tunnel49" || in.Variables.Name != "loom-e2e" || in.Variables.Number != 8 {
				answer(w, http.StatusOK, map[string]any{"data": map[string]any{"repository": map[string]any{"pullRequest": nil}}})
				return
			}
			answerPull(w, answer, pull, in.Query, in.Variables.After)
			return
		}
		if v := in.Variables; v.Owner != "tunnel49" || v.Name != issue.repository() || v.Number != 7 {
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
			if name, bot := strings.CutSuffix(login, "[bot]"); bot {
				return map[string]string{"__typename": "Bot", "login": name}
			}
			return map[string]string{"__typename": "User", "login": login}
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

// answerSubIssues gives an issue's sub-issues, all written on the first day, and edited on the second by their Editor.
func answerSubIssues(w http.ResponseWriter, answer func(http.ResponseWriter, int, any), subs []SubIssue) {
	user := func(login string) any {
		if login == "" {
			return nil
		}
		if name, bot := strings.CutSuffix(login, "[bot]"); bot {
			return map[string]string{"__typename": "Bot", "login": name}
		}
		return map[string]string{"__typename": "User", "login": login}
	}
	nodes := []any{}
	for _, s := range subs {
		repo := s.Repository
		if repo == "" {
			repo = "loom"
		}
		var edited, reason any
		if s.Editor != "" {
			edited = "2026-12-02T12:00:00Z"
		}
		if s.Reason != "" {
			reason = s.Reason
		}
		nodes = append(nodes, map[string]any{"number": s.Number, "state": s.State, "stateReason": reason,
			"repository": map[string]string{"nameWithOwner": "tunnel49/" + repo}, "title": s.Title, "body": s.Body,
			"createdAt": "2026-12-01T12:00:00Z", "author": user(s.Author), "lastEditedAt": edited, "editor": user(s.Editor),
			"timelineItems": map[string]any{"nodes": []any{}}})
	}
	answer(w, http.StatusOK, map[string]any{"data": map[string]any{"repository": map[string]any{"issue": map[string]any{
		"subIssues": map[string]any{"nodes": nodes}}}}})
}
