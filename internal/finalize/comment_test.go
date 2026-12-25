package finalize_test

import (
	"bytes"
	"encoding/json"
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
}

func newCommentHub(t *testing.T, pulls ...map[string]any) *commentHub {
	t.Helper()
	g := &commentHub{pulls: pulls, comments: map[string][]string{}}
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
	j := g.review(t, "review", oneOfEach, t.TempDir())
	if j.code != 0 || len(g.comments["42"]) != 1 || len(g.comments) != 1 {
		t.Fatalf("exit code %d, comments %v, log %s", j.code, g.comments, j.log)
	}
	c := g.comments["42"][0]
	for _, want := range []string{
		"`review`", "https://github.com/tunnel49/loom/blob/abc123/config/sandbox/review.yaml", "https://github.com/tunnel49/loom/actions/runs/123",
		"1 block, 1 soon and 1 note", "block: a.go:1\nIt never starts.", "soon: b.go:2\nIt is slow.",
	} {
		if !strings.Contains(c, want) {
			t.Errorf("the comment lacks %q:\n%s", want, c)
		}
	}
	if strings.Contains(c, "c.go:3") || strings.Contains(c, "It is odd.") {
		t.Errorf("the comment holds the note:\n%s", c)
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

// Scenario: A finding that tries to act (spec step-result).
func TestFindingsCommentTriesToAct(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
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

// Scenario: Long findings (spec step-result).
func TestFindingsCommentLong(t *testing.T) {
	g := newCommentHub(t, pr(42, "open", "c0ff33"))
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
		if got := j.onRunPage(t, "notice"); j.code != 0 || len(g.comments) != 0 || !strings.Contains(got, "No open pull request") {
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
