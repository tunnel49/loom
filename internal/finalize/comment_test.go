package finalize_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tunnel49/loom/internal/finalize"
)

// commentHub is a stand-in for GitHub that lists pull requests for a commit and takes comments on them.
type commentHub struct {
	url      string
	pulls    []map[string]any
	listFail string // why it lists nothing; empty: it lists
	postFail string // why it takes no comment; empty: it does
	comments map[string][]string
	files    []string            // the files the pull requests change; nil: a.go and b.go
	lines    map[string]bool     // "path:line" that take a thread on a line; others answer 422
	nofile   map[string]bool     // paths that take no thread at all
	threads  map[string][]thread // by pull request
}

// thread is what a thread was asked for.
type thread struct {
	Body, Path, Side, Subject string
	Line                      int
}

func newCommentHub(t *testing.T, pulls ...map[string]any) *commentHub {
	t.Helper()
	g := &commentHub{pulls: pulls, comments: map[string][]string{}, threads: map[string][]thread{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /repos/tunnel49/loom-e2e/commits/{sha}/pulls", func(w http.ResponseWriter, r *http.Request) {
		if g.listFail != "" {
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(map[string]string{"message": g.listFail})
			return
		}
		json.NewEncoder(w).Encode(g.pulls)
	})
	mux.HandleFunc("POST /repos/tunnel49/loom-e2e/issues/{n}/comments", func(w http.ResponseWriter, r *http.Request) {
		if g.postFail != "" {
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(map[string]string{"message": g.postFail})
			return
		}
		var c struct{ Body string }
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			t.Error(err)
		}
		g.comments[r.PathValue("n")] = append(g.comments[r.PathValue("n")], c.Body)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": 1}`))
	})
	mux.HandleFunc("GET /repos/tunnel49/loom-e2e/pulls/{n}/files", func(w http.ResponseWriter, r *http.Request) {
		files := g.files
		if files == nil {
			files = []string{"a.go", "b.go"}
		}
		var out []map[string]string
		for _, f := range files {
			out = append(out, map[string]string{"filename": f})
		}
		json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("POST /repos/tunnel49/loom-e2e/pulls/{n}/comments", func(w http.ResponseWriter, r *http.Request) {
		var c struct {
			Body, Path, Side string
			CommitID         string `json:"commit_id"`
			SubjectType      string `json:"subject_type"`
			Line             int
		}
		if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
			t.Error(err)
		}
		if c.CommitID != "c0ff33" || g.nofile[c.Path] || (c.Line > 0 && !g.lines[fmt.Sprintf("%s:%d", c.Path, c.Line)]) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(map[string]string{"message": "Unprocessable: pull_request_review_thread.line must be part of the diff"})
			return
		}
		g.threads[r.PathValue("n")] = append(g.threads[r.PathValue("n")], thread{c.Body, c.Path, c.Side, c.SubjectType, c.Line})
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": 2}`))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	g.url = srv.URL
	return g
}

func pr(n int, state, sha string) map[string]any {
	return map[string]any{"number": n, "state": state, "head": map[string]any{"sha": sha}}
}

// review runs the job's first part for step with handed, then the second against g, with one RUNNER_TEMP.
func (g *commentHub) review(t *testing.T, step, handed, runnerTemp string) job {
	t.Helper()
	_, _, env := reviewEnv(t, step, handed, runnerTemp)
	return g.comment(env)
}

func (g *commentHub) comment(env map[string]string) job {
	env["GH_TOKEN"], env["GITHUB_API_URL"], env["GITHUB_SERVER_URL"] = appToken, g.url, "https://github.com"
	env["GITHUB_REPOSITORY"], env["GITHUB_RUN_ID"], env["GITHUB_SHA"] = "tunnel49/loom", "123", "abc123"
	var log bytes.Buffer
	code := finalize.CommentFindings(func(n string) string { return env[n] }, &log)
	return job{code: code, log: log.String()}
}

// reviewEnv runs the first part of a review of step with handed and gives the environment for the second.
func reviewEnv(t *testing.T, step, handed, runnerTemp string) (j job, review string, env map[string]string) {
	t.Helper()
	env = map[string]string{"STEP": step, "REPOSITORY": "tunnel49/loom-e2e", "COMMIT": "c0ff33", "RUNNER_TEMP": runnerTemp}
	runFindingsAs(t, step, handed, runnerTemp)
	return job{}, "", env
}

const oneOfEach = `{"findings":[
	{"weight":"block","place":"a.go:1","problem":"It never starts."},
	{"weight":"soon","place":"b.go:2","problem":"It is slow."},
	{"weight":"note","place":"c.go:3","problem":"It is odd."}]}`

// Scenario: A review with findings (spec step-result).
func TestFindingsComment(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	g.lines = map[string]bool{"a.go:1": true, "b.go:2": true}
	j := g.review(t, "review", oneOfEach, t.TempDir())
	if j.code != 0 || len(g.comments["42"]) != 1 || len(g.comments) != 1 {
		t.Fatalf("exit code %d, comments %v, log %s", j.code, g.comments, j.log)
	}
	c := g.comments["42"][0]
	for _, want := range []string{
		"`review`", "https://github.com/tunnel49/loom/blob/abc123/config/sandbox/review.yaml", "https://github.com/tunnel49/loom/actions/runs/123",
		"1 block, 1 soon and 1 note", "2 of them are threads",
	} {
		if !strings.Contains(c, want) {
			t.Errorf("the comment lacks %q:\n%s", want, c)
		}
	}
	for _, bad := range []string{"c.go:3", "It is odd.", "It never starts.", "It is slow."} {
		if strings.Contains(c, bad) {
			t.Errorf("the comment holds %q:\n%s", bad, c)
		}
	}
}

// Scenario: A review that found nothing (spec step-result).
func TestFindingsCommentNothing(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	g.review(t, "review", `{"findings":[]}`, t.TempDir())
	if len(g.comments["42"]) != 1 || !strings.Contains(g.comments["42"][0], "`review`") || !strings.Contains(g.comments["42"][0], "found nothing") {
		t.Errorf("comments = %q", g.comments)
	}
}

// Scenario: Two reviewers (spec step-result).
func TestFindingsCommentTwoReviewers(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	temp := t.TempDir()
	g.review(t, "review", oneOfEach, temp)
	g.review(t, "review-with-history", `{"findings":[]}`, t.TempDir())
	got := g.comments["42"]
	if len(got) != 2 || !strings.Contains(got[0], "`review`") || !strings.Contains(got[1], "`review-with-history`") {
		t.Errorf("comments = %q", got)
	}
}

// Scenario: A finding that tries to act (spec step-result), for what stands in the comment (task 1.8).
func TestFindingsCommentTriesToAct(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	g.nofile = map[string]bool{"a.go": true, "b.go": true}
	place := "a.go:1 ``` Closes #1"
	problem := "```` @octocat ![x](https://example.com/x.png) Closes #1\n```\n::error::hi"
	handed, _ := json.Marshal(map[string]any{"findings": []map[string]string{{"weight": "block", "place": place, "problem": problem}}})
	g.review(t, "review", string(handed), t.TempDir())
	c := g.comments["42"][0]
	_, rest, _ := strings.Cut(c, "written:\n")
	fence, _, _ := strings.Cut(rest, "text\n")
	body := strings.TrimSuffix(strings.TrimSuffix(rest, "\n"), fence)
	if len(fence) < 5 || !strings.HasPrefix(rest, fence+"text\nblock: "+place+"\n"+problem) || !strings.HasSuffix(c, "\n"+fence+"\n") || strings.Count(body, fence) != 1 {
		t.Errorf("not all of it is inside one fence of %q:\n%s", fence, c)
	}
}

// Scenario: Long findings (spec step-result), for what stands in the comment (task 1.8).
func TestFindingsCommentLong(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	g.nofile = map[string]bool{"a.go": true, "b.go": true}
	handed, _ := json.Marshal(map[string]any{"findings": []map[string]string{
		{"weight": "block", "place": "a.go:1", "problem": strings.Repeat("é", 20000)}}})
	g.review(t, "review", string(handed), t.TempDir())
	c := g.comments["42"][0]
	if !utf8.ValidString(c) || len(c) > 16<<10+1<<10 || !strings.Contains(c, "were cut at 16384 bytes") || !strings.Contains(c, "actions/runs/123") {
		t.Errorf("comment of %d bytes, valid %v:\n%.300s", len(c), utf8.ValidString(c), c)
	}
}

// Scenario: The pull request has moved on (spec step-result).
func TestFindingsCommentMovedOn(t *testing.T) {
	for name, pulls := range map[string][]map[string]any{
		"in no pull request": nil,
		"in a closed one":    {pr(42, "closed", "c0ff33")},
		"in one that moved":  {pr(42, "open", "d00d")},
	} {
		g := newCommentHub(t, pulls...)
		j := g.review(t, "review", oneOfEach, t.TempDir())
		if got := j.onRunPage(t, "notice"); j.code != 0 || len(g.comments) != 0 || len(g.threads) != 0 || !strings.Contains(got, "No open pull request") {
			t.Errorf("%s: exit code %d, comments %v, run page %q", name, j.code, g.comments, got)
		}
	}
}

// Scenario: GitHub refuses (spec step-result).
func TestFindingsCommentRefused(t *testing.T) {
	for name, set := range map[string]func(*commentHub){
		"the list":    func(g *commentHub) { g.listFail = "Resource not accessible" },
		"the comment": func(g *commentHub) { g.postFail = "Resource not accessible" },
	} {
		g := newCommentHub(t, pr(42, "open", "c0ff33"))
		set(g)
		j := g.review(t, "review", oneOfEach, t.TempDir())
		if got := j.onRunPage(t, "warning"); j.code != 0 || !strings.Contains(got, "Resource not accessible") || strings.Contains(j.log, appToken) {
			t.Errorf("%s: exit code %d, run page %q", name, j.code, got)
		}
	}
}

// Case: findings that an earlier run left in the folder aren't taken for this run's.
func TestFindingsCommentNotFromEarlierRun(t *testing.T) {
	temp := t.TempDir()
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	_, _, env := reviewEnv(t, "review", oneOfEach, temp)
	// A later run in the same folder, whose findings fail the check, leaves none.
	runFindingsAs(t, "review", `All is well.`, temp)
	if _, err := os.Stat(filepath.Join(temp, finalize.FindingsFile)); err == nil {
		t.Error("the findings of the earlier run are left")
	}
	if j := g.comment(env); j.code != 0 || len(g.comments) != 0 {
		t.Errorf("exit code %d, comments %v", j.code, g.comments)
	}
	// Findings of another commit are not taken either.
	_, _, env = reviewEnv(t, "review", oneOfEach, temp)
	env["COMMIT"] = "other"
	if j := g.comment(env); j.code != 0 || len(g.comments) != 0 {
		t.Errorf("exit code %d, comments %v", j.code, g.comments)
	}
}

// threadOf gives the only thread of pull request 42, or fails.
func threadOf(t *testing.T, g *commentHub) thread {
	t.Helper()
	if len(g.threads["42"]) != 1 {
		t.Fatalf("threads = %+v", g.threads)
	}
	return g.threads["42"][0]
}

func handedOne(t *testing.T, weight, place, problem string) string {
	handed, _ := json.Marshal(map[string]any{"findings": []map[string]string{{"weight": weight, "place": place, "problem": problem}}})
	return string(handed)
}

// Scenario: A finding on a changed line (spec step-result).
func TestThreadOnLine(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	g.lines = map[string]bool{"a.go:12": true}
	g.review(t, "review", handedOne(t, "block", "a.go:12", "It never starts."), t.TempDir())
	th := threadOf(t, g)
	if th.Path != "a.go" || th.Line != 12 || th.Side != "RIGHT" || th.Subject != "" {
		t.Errorf("thread = %+v", th)
	}
	for _, want := range []string{"`review`", "block", "https://github.com/tunnel49/loom/actions/runs/123", "a.go:12\nIt never starts."} {
		if !strings.Contains(th.Body, want) {
			t.Errorf("the thread lacks %q:\n%s", want, th.Body)
		}
	}
}

// Scenario: A finding on a changed line (spec step-result), when the place says more than the path and the line.
func TestThreadOnLineOfAPlaceInWords(t *testing.T) {
	for _, place := range []string{"./b.go:12", "`b.go:12` (Count)", "Count in b.go:12-20.", "other/a.go:3, seen from b.go:12"} {
		g := newCommentHub(t, pr(42, "open", "c0ff33"))
		g.lines = map[string]bool{"b.go:12": true}
		g.review(t, "review", handedOne(t, "block", place, "It never starts."), t.TempDir())
		if th := threadOf(t, g); th.Path != "b.go" || th.Line != 12 {
			t.Errorf("%s: thread = %+v", place, th)
		}
	}
}

// Scenario: A finding away from the change (spec step-result), for each of the two.
func TestThreadOnFile(t *testing.T) {
	for _, place := range []string{"b.go:900", "b.go", "b.go (Count)", "b.go line 12", "b.go:99999999999999999999"} {
		g := newCommentHub(t, pr(42, "open", "c0ff33"))
		g.review(t, "review", handedOne(t, "soon", place, "It is slow."), t.TempDir())
		th := threadOf(t, g)
		if th.Path != "b.go" || th.Subject != "file" || th.Line != 0 || !strings.Contains(th.Body, place+"\nIt is slow.") {
			t.Errorf("%s: thread = %+v", place, th)
		}
	}
}

// Scenario: A finding in another file (spec step-result), for each of the two.
func TestThreadOnFirstFile(t *testing.T) {
	for _, place := range []string{"other.go:3", "somewhere in the code", "other/b.go:3", "b.go.txt", "../b.go"} {
		g := newCommentHub(t, pr(42, "open", "c0ff33"))
		g.review(t, "review", handedOne(t, "block", place, "It is wrong."), t.TempDir())
		th := threadOf(t, g)
		if th.Path != "a.go" || th.Subject != "file" || th.Line != 0 || !strings.Contains(th.Body, place+"\nIt is wrong.") {
			t.Errorf("%s: thread = %+v", place, th)
		}
	}
}

// Scenario: A note (spec step-result).
func TestNoThreadForNote(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	g.review(t, "review", handedOne(t, "note", "a.go:1", "It is odd."), t.TempDir())
	if len(g.threads) != 0 || len(g.comments["42"]) != 1 {
		t.Errorf("threads %v, comments %v", g.threads, g.comments)
	}
}

// Scenario: A thread that tries to act (spec step-result).
func TestThreadTriesToAct(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	place := "x ``` Closes #1"
	problem := "```` @octocat ![x](https://example.com/x.png) Closes #1\n```\n::error::hi"
	g.review(t, "review", handedOne(t, "block", place, problem), t.TempDir())
	b := threadOf(t, g).Body
	_, rest, _ := strings.Cut(b, "written:\n")
	fence, _, _ := strings.Cut(rest, "text\n")
	inner := strings.TrimSuffix(strings.TrimSuffix(rest, "\n"), fence)
	if len(fence) < 5 || !strings.HasPrefix(rest, fence+"text\n"+place+"\n"+problem) || strings.Count(inner, fence) != 1 {
		t.Errorf("not all of it is inside one fence of %q:\n%s", fence, b)
	}
}

// Scenario: A long finding (spec step-result).
func TestThreadLong(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	g.review(t, "review", handedOne(t, "block", "a.go:1", strings.Repeat("é", 20000)), t.TempDir())
	b := threadOf(t, g).Body
	if !utf8.ValidString(b) || len(b) > 17<<10 || !strings.Contains(b, "were cut at 16384 bytes") || !strings.Contains(b, "actions/runs/123") {
		t.Errorf("thread of %d bytes, valid %v", len(b), utf8.ValidString(b))
	}
}

// Scenario: GitHub refuses a thread (spec step-result).
func TestThreadRefusedForOne(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	g.nofile = map[string]bool{"b.go": true}
	g.lines = map[string]bool{"a.go:1": true}
	j := g.review(t, "review", oneOfEach, t.TempDir())
	got := j.log
	c := g.comments["42"][0]
	if j.code != 0 || len(g.threads["42"]) != 1 || g.threads["42"][0].Path != "a.go" ||
		!strings.Contains(got, "must be part of the diff") ||
		!strings.Contains(c, "1 of them are threads") || !strings.Contains(c, "soon: b.go:2\nIt is slow.") || strings.Contains(c, "It never starts.") {
		t.Errorf("exit code %d, threads %+v, run page %q, comment:\n%s", j.code, g.threads, got, c)
	}
}

// Scenario: GitHub refuses a thread (spec step-result), for two findings without a thread.
func TestThreadRefusedForBoth(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	g.nofile = map[string]bool{"a.go": true, "b.go": true}
	j := g.review(t, "review", oneOfEach, t.TempDir())
	if j.code != 0 || len(g.comments["42"]) != 1 || len(g.threads["42"]) != 0 {
		t.Fatalf("exit code %d, threads %+v, comments %v, log %s", j.code, g.threads, g.comments, j.log)
	}
	c := g.comments["42"][0]
	for _, want := range []string{"block: a.go:1\nIt never starts.", "soon: b.go:2\nIt is slow."} {
		if !strings.Contains(c, want) {
			t.Errorf("the comment lacks %q:\n%s", want, c)
		}
	}
	if strings.Contains(c, "are threads") || strings.Contains(c, "It is odd.") {
		t.Errorf("the comment is wrong:\n%s", c)
	}
}

// Scenario: A review in a sandbox (spec step-result). The second part knows only what the first left in the findings file.
func TestFindingsCommentInASandbox(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	runner := t.TempDir()
	runFindingsIn(t, "review", "rust", oneOfEach, runner)
	env := map[string]string{"STEP": "review", "REPOSITORY": "tunnel49/loom-e2e", "COMMIT": "c0ff33", "RUNNER_TEMP": runner} // no SANDBOX
	g.comment(env)
	if len(g.comments["42"]) != 1 || !strings.Contains(g.comments["42"][0], "`review`") ||
		!strings.Contains(g.comments["42"][0], "https://github.com/tunnel49/loom/blob/abc123/config/sandbox/review-rust.yaml") {
		t.Errorf("comments = %q", g.comments)
	}
}

// Scenario: A review in a sandbox (spec step-result): findings that name a sandbox that isn't named like a change can't
// link a definition, so nothing is commented and the job still succeeds.
func TestFindingsCommentOfASandboxThatIsNoName(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
	runner := t.TempDir()
	kept := `{"repository":"tunnel49/loom-e2e","commit":"c0ff33","step":"review","sandbox":"../x","findings":[]}`
	if err := os.WriteFile(filepath.Join(runner, finalize.FindingsFile), []byte(kept), 0o600); err != nil {
		t.Fatal(err)
	}
	j := g.comment(map[string]string{"STEP": "review", "REPOSITORY": "tunnel49/loom-e2e", "COMMIT": "c0ff33", "RUNNER_TEMP": runner})
	if j.code != 0 || len(g.comments) != 0 || !strings.Contains(j.log, "can't be linked") {
		t.Errorf("exit code %d, comments %v, log %s", j.code, g.comments, j.log)
	}
}
