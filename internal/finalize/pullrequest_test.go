package finalize_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"

	"github.com/tunnel49/loom/internal/finalize"
	"github.com/tunnel49/loom/internal/prtext"
)

const appToken = "an-app-token"

// pullRequest is what the job asks GitHub to open.
type pullRequest struct{ Title, Head, Base, Body string }

// gitHub is a stand-in for GitHub with one repo, tunnel49/loom-e2e, in the folder repo. It takes only
// appToken, for git and for the API.
type gitHub struct {
	url, repo string
	refusal   string // why it opens no pull request; empty: it does
	opening   func() // what happens just before it opens one; nil: nothing
	opened    []pullRequest
	// comments are the bodies of the comments made on pull request 8; commentRefusal is why it takes none, if so.
	comments       []string
	commentRefusal string
	// containing are the open pull requests that GitHub lists for a commit that is on their branch, and closed the closed
	// ones, as REST gives them.
	containing, closed []map[string]any
	// dispatches are the repository_dispatch requests that tunnel49/starling got; dispatchRefusal is why it takes none.
	dispatches      []map[string]any
	dispatchRefusal string
	// threads are the review threads of pull request 8 (threads_test.go), replies the answers written in them by the
	// first comment's ID, resolved the IDs of those resolved, and the refusals why GitHub refuses to reply (by the first
	// comment's ID) or to resolve (by the thread's ID).
	threads        []fakeThread
	replies        map[int64][]string
	resolved       []string
	replyRefusal   map[int64]string
	resolveRefusal map[string]string
	// texts are the title, the What and the Why that the agent of a propose or a record handed back; nil: defaultTexts.
	texts *prtext.Texts
}

// newGitHub gives a GitHub whose repo has main at the commit that checkout has checked out.
func newGitHub(t *testing.T, checkout string) *gitHub {
	t.Helper()
	root := t.TempDir()
	g := &gitHub{repo: filepath.Join(root, "tunnel49", "loom-e2e.git")}
	git(t, root, "init", "--quiet", "--bare", g.repo)
	git(t, g.repo, "config", "http.receivepack", "true")
	git(t, checkout, "push", "--quiet", g.repo, "HEAD:refs/heads/main")
	backend := strings.TrimSpace(string(git(t, root, "--exec-path"))) + "/git-http-backend"
	mux := http.NewServeMux()
	mux.Handle("/tunnel49/", &cgi.Handler{Path: backend, Env: []string{"GIT_PROJECT_ROOT=" + root, "GIT_HTTP_EXPORT_ALL=1"}})
	mux.HandleFunc("GET /users/{user}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("user") != "loom-finalize[bot]" {
			http.Error(w, `{"message": "Not Found"}`, http.StatusNotFound)
			return
		}
		w.Write([]byte(`{"id": 49}`))
	})
	list := func(w http.ResponseWriter, pulls []map[string]any) {
		if pulls == nil {
			pulls = []map[string]any{}
		}
		json.NewEncoder(w).Encode(pulls)
	}
	mux.HandleFunc("GET /repos/tunnel49/loom-e2e/commits/{sha}/pulls", func(w http.ResponseWriter, r *http.Request) { list(w, g.containing) })
	mux.HandleFunc("GET /repos/tunnel49/loom-e2e/pulls", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != "closed" {
			http.Error(w, `{"message": "only closed"}`, http.StatusBadRequest)
			return
		}
		list(w, g.closed)
	})
	mux.HandleFunc("POST /repos/tunnel49/loom-e2e/pulls", func(w http.ResponseWriter, r *http.Request) {
		if g.opening != nil {
			g.opening()
		}
		if g.refusal != "" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(map[string]any{"message": "Validation Failed", "errors": []any{map[string]string{"message": g.refusal}}})
			return
		}
		var p pullRequest
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Error(err)
		}
		g.opened = append(g.opened, p)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"html_url": "https://github.com/tunnel49/loom-e2e/pull/8", "number": 8}`))
	})
	mux.HandleFunc("POST /repos/tunnel49/starling/dispatches", func(w http.ResponseWriter, r *http.Request) {
		if g.dispatchRefusal != "" {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"message": g.dispatchRefusal})
			return
		}
		var d map[string]any
		if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
			t.Error(err)
		}
		g.dispatches = append(g.dispatches, d)
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /repos/tunnel49/loom-e2e/issues/8/comments", func(w http.ResponseWriter, r *http.Request) {
		if g.commentRefusal != "" {
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(map[string]string{"message": g.commentRefusal})
			return
		}
		var c struct{ Body string }
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			t.Error(err)
		}
		g.comments = append(g.comments, c.Body)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": 1}`))
	})
	g.serveThreads(mux)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, password, _ := r.BasicAuth()
		if password != appToken && r.Header.Get("Authorization") != "Bearer "+appToken {
			http.Error(w, `{"message": "Bad credentials"}`, http.StatusUnauthorized)
			return
		}
		// GitHub's server for git is told who pushes, or refuses to take it.
		r.Header.Del("Authorization")
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	g.url = srv.URL
	return g
}

// open runs the job's second part for step implement on issue 7, Count words, whose checked change to
// internal/run/a_test.go is in the index of checkout. more is added to its environment.
func (g *gitHub) open(t *testing.T, checkout string, more map[string]string) job {
	t.Helper()
	write(t, checkout, map[string]string{"internal/run/a_test.go": "a2\n"})
	git(t, checkout, "add", ".")
	env := map[string]string{
		"STEP": "implement", "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "ISSUE_TITLE": "Count words",
		"COMMIT_DIR": checkout, "GH_TOKEN": appToken, "APP_SLUG": "loom-finalize",
		"GITHUB_API_URL": g.url, "GITHUB_SERVER_URL": g.url, "GITHUB_REPOSITORY": "tunnel49/loom", "GITHUB_RUN_ID": "123",
		"UPLOAD_DIR": t.TempDir(),
	}
	maps.Copy(env, more)
	g.keepTexts(t, env)
	var log bytes.Buffer
	code := finalize.OpenPullRequest(func(name string) string { return env[name] }, &log)
	if strings.Contains(log.String(), appToken) {
		t.Errorf("the App's token is in the log:\n%s", &log)
	}
	return job{code: code, log: log.String()}
}

// Scenario: An issue becomes a pull request (spec step-result).
func TestIssueBecomesPullRequest(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	j := g.open(t, c, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := j.onRunPage(t, "notice"); !strings.Contains(got, "https://github.com/tunnel49/loom-e2e/pull/8") {
		t.Errorf("run page = %q, want the pull request's address", got)
	}
	const branch = "implement/7-count-words"
	if len(g.opened) != 1 || g.opened[0].Head != branch || g.opened[0].Base != "main" ||
		g.opened[0].Title != "feat: count words" || !strings.HasSuffix(g.opened[0].Body, "\n\nCloses tunnel49/loom-e2e#7\n") {
		t.Errorf("opened %+v, want one from %s to main that closes issue 7", g.opened, branch)
	}
	if got, want := string(git(t, g.repo, "log", "--format=%an <%ae> %s", "main.."+branch)),
		"loom-finalize[bot] <49+loom-finalize[bot]@users.noreply.github.com> feat: count words\n"; got != want {
		t.Errorf("commits on the branch = %q, want %q", got, want)
	}
	if got, want := string(git(t, g.repo, "diff", "--name-only", "main", branch)), "internal/run/a_test.go\n"; got != want {
		t.Errorf("the branch changes %q, want %q", got, want)
	}
}

// Scenario: An issue becomes a pull request (spec step-result), case: main moved while the agent
// worked, and the job's checkout holds the step's commit alone, as actions/checkout makes it.
func TestMainMovedMeanwhile(t *testing.T) {
	c := checkout(t)
	write(t, c, map[string]string{"internal/run/a_test.go": "a1\n"})
	git(t, c, "commit", "--quiet", "--all", "-m", "a second commit")
	g := newGitHub(t, c)
	shallow := filepath.Join(t.TempDir(), "commit")
	git(t, c, "clone", "--quiet", "--depth=1", "--branch=main", "file://"+g.repo, shallow)
	start := string(git(t, shallow, "rev-parse", "HEAD"))
	write(t, c, map[string]string{"internal/run/b_test.go": "b2\n"})
	git(t, c, "commit", "--quiet", "--all", "-m", "someone else's")
	git(t, c, "push", "--quiet", g.repo, "HEAD:refs/heads/main")

	j := g.open(t, shallow, nil)
	if j.code != 0 || len(g.opened) != 1 {
		t.Fatalf("exit code %d, %d pull requests:\n%s", j.code, len(g.opened), j.log)
	}
	if got := string(git(t, g.repo, "rev-parse", "implement/7-count-words^")); got != start {
		t.Errorf("the commit is on top of %s, want the step's commit %s", got, start)
	}
}

// handedOn gives the files that a job has left in upload, by name.
func handedOn(t *testing.T, upload string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(upload)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(upload, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		files[e.Name()] = string(data)
	}
	return files
}

// Scenarios: A run that opens a pull request (spec step-result), Downloading a run's artifacts (spec
// step-artifacts): nothing but this is in the artifact.
func TestHandsOnPullRequest(t *testing.T) {
	c, upload := checkout(t), t.TempDir()
	g := newGitHub(t, c)
	if j := g.open(t, c, map[string]string{"UPLOAD_DIR": upload}); j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	pushed := strings.TrimSpace(string(git(t, g.repo, "rev-parse", "implement/7-count-words")))
	want := map[string]string{
		"pull-request.json": `{"repository":"tunnel49/loom-e2e","number":8,"commit":"` + pushed + `","step":"implement","issue":7}` + "\n",
	}
	if got := handedOn(t, upload); !maps.Equal(got, want) {
		t.Errorf("handed on %q, want %q", got, want)
	}
}

// Scenario: Someone else pushes right after (spec step-result).
func TestSomeoneElsePushesRightAfter(t *testing.T) {
	c, upload := checkout(t), t.TempDir()
	g := newGitHub(t, c)
	const branch = "implement/7-count-words"
	var pushed, newer string
	g.opening = func() {
		pushed = strings.TrimSpace(string(git(t, g.repo, "rev-parse", branch)))
		other := filepath.Join(t.TempDir(), "other")
		git(t, c, "clone", "--quiet", "--branch="+branch, g.repo, other)
		git(t, other, "commit", "--quiet", "--allow-empty", "-m", "someone else's")
		git(t, other, "push", "--quiet", "origin", "HEAD")
		newer = strings.TrimSpace(string(git(t, g.repo, "rev-parse", branch)))
	}
	if j := g.open(t, c, map[string]string{"UPLOAD_DIR": upload}); j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := handedOn(t, upload)["pull-request.json"]; pushed == newer || !strings.Contains(got, `"commit":"`+pushed+`"`) {
		t.Errorf("handed on %s, want the run's commit %s, not the newer %s", got, pushed, newer)
	}
}

// Scenarios: The branch moved, what the job says of it; A run that opens none, case: the push is refused
// (spec step-result).
func TestBranchMoved(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	if j := g.open(t, c, nil); j.code != 0 {
		t.Fatalf("the first run: exit code %d:\n%s", j.code, j.log)
	}
	first := string(git(t, g.repo, "rev-parse", "implement/7-count-words"))
	again := filepath.Join(t.TempDir(), "commit")
	git(t, c, "clone", "--quiet", "--branch=main", g.repo, again)
	write(t, again, map[string]string{"internal/run/b_test.go": "another\n"})

	upload := t.TempDir()
	j := g.open(t, again, map[string]string{"UPLOAD_DIR": upload})
	if got := handedOn(t, upload); len(got) > 0 {
		t.Errorf("handed on %q, want nothing", got)
	}
	if got := j.onRunPage(t, "error"); j.code == 0 || !strings.Contains(got, "implement/7-count-words") || !strings.Contains(got, "rejected") {
		t.Errorf("exit code %d, run page %q; want a failure with git's reason and the branch", j.code, got)
	}
	if now := string(git(t, g.repo, "rev-parse", "implement/7-count-words")); now != first || len(g.opened) != 1 {
		t.Errorf("the branch is at %s with %d pull requests opened, want it left at %s with one", now, len(g.opened), first)
	}
}

// Scenarios: GitHub refuses the pull request; A run that opens none, case: that refusal (spec step-result).
func TestGitHubRefusesPullRequest(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	g.refusal = "No commits between main and implement/7-count-words"
	upload := t.TempDir()
	j := g.open(t, c, map[string]string{"UPLOAD_DIR": upload})
	if got := handedOn(t, upload); len(got) > 0 {
		t.Errorf("handed on %q, want nothing", got)
	}
	if got := j.onRunPage(t, "error"); j.code == 0 || !strings.Contains(got, "Validation Failed: "+g.refusal) ||
		!strings.Contains(got, "The branch implement/7-count-words was pushed") {
		t.Errorf("exit code %d, run page %q; want a failure with GitHub's message and the branch", j.code, got)
	}
}

// Scenarios: The repo's check of the title and description, A long issue title (spec step-result). The
// check is loom's own, from its workflow.
func TestFollowsConventions(t *testing.T) {
	const prefix = "feat: "
	for issue, want := range map[string]string{
		"Print only the most frequent lines": prefix + "print only the most frequent lines",
		"HTTP errors say why.":               prefix + "HTTP errors say why",
		"Räkna ord":                          prefix + "räkna ord",
		// 60 characters with the prefix, and 61.
		"Count every word of a very long input without readings":        prefix + "count every word of a very long input without readings",
		"Count every word of a very long input without readings,":       prefix + "count every word of a very long input without…",
		"Ord som är långa räknas också när raden är över hundra tecken": prefix + "ord som är långa räknas också när raden är över…",
	} {
		t.Run(issue, func(t *testing.T) {
			c := checkout(t)
			g := newGitHub(t, c)
			if j := g.open(t, c, map[string]string{"ISSUE_TITLE": issue}); j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			p := g.opened[0]
			if p.Title != want || utf8.RuneCountInString(p.Title) > 60 {
				t.Errorf("title = %q, want %q", p.Title, want)
			}
			checkConventions(t, p)
		})
	}
}

// checkConventions runs the check of .github/workflows/pr-title.yaml on p, with a stand-in for gh that
// says p closes an issue.
func checkConventions(t *testing.T, p pullRequest) {
	t.Helper()
	data, err := os.ReadFile("../../.github/workflows/pr-title.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]struct{ Steps []struct{ Run string } }
	}
	if err := yaml.Unmarshal(data, &workflow); err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte("#!/bin/sh\necho 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", "-e", "-c", workflow.Jobs["pr-title"].Steps[0].Run)
	cmd.Env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "LC_ALL=C.UTF-8", "TITLE="+p.Title, "BODY="+p.Body,
		"PR=8", "GH_REPO=tunnel49/loom-e2e", "GITHUB_STEP_SUMMARY="+filepath.Join(bin, "summary"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Errorf("the check of the title and description: %v:\n%s", err, out)
	}
}

const designPage = "https://tunnel49.github.io/starling/loom-e2e-7.html"

// Scenario: A proposal with a design (spec step-result).
func TestProposalWithDesignLinksItsPage(t *testing.T) {
	const long = "Count every word of a very long input without any readings at once now"
	for _, title := range []string{"Count words", long} {
		c := checkout(t)
		g := newGitHub(t, c)
		write(t, c, map[string]string{"openspec/changes/count-words/proposal.md": "## Why\n", "openspec/changes/count-words/design.md": "A design.\n"})
		if j := g.open(t, c, map[string]string{"STEP": "propose", "ISSUE_TITLE": title}); j.code != 0 {
			t.Fatalf("exit code %d:\n%s", j.code, j.log)
		}
		p := g.opened[0]
		const paragraph = "\n\nListen to the design: " + designPage + " (the page comes a few minutes after this pull request).\n\n## Why\n"
		what, _, _ := strings.Cut(p.Body, "## Why")
		if strings.Count(p.Body, "tunnel49.github.io/starling") != 1 || !strings.HasPrefix(p.Body, "## What\n") || !strings.HasSuffix(what+"## Why\n", paragraph) {
			t.Errorf("the description lacks the link as the last paragraph under What:\n%s", p.Body)
		}
		checkConventions(t, p)
	}
}

// Scenario: A proposal without a design (spec step-result).
func TestProposalWithoutDesignHasNoLink(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	write(t, c, map[string]string{"openspec/changes/count-words/proposal.md": "## Why\n"})
	if j := g.open(t, c, map[string]string{"STEP": "propose"}); j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if strings.Contains(g.opened[0].Body, "tunnel49.github.io/starling") {
		t.Errorf("the description has a link:\n%s", g.opened[0].Body)
	}
	checkConventions(t, g.opened[0])
}

// Scenario: A pull request that builds a change (spec step-result).
func TestImplementHasNoLink(t *testing.T) {
	c := checkout(t)
	g := newGitHub(t, c)
	write(t, c, map[string]string{"openspec/changes/count-words/design.md": "A design.\n"})
	if j := g.open(t, c, nil); j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if strings.Contains(g.opened[0].Body, "tunnel49.github.io/starling") {
		t.Errorf("the description has a link:\n%s", g.opened[0].Body)
	}
}
