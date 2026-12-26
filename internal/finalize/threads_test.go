package finalize_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/finalize"
)

const bot = "loom-finalize[bot]"

// fakeThread is a review thread of pull request 8, as GitHub has it when the second run reads it.
type fakeThread struct {
	id       string   // GraphQL's
	first    int64    // the database ID of its first comment
	resolved bool     // is resolved already
	starter  string   // who wrote its first comment
	then     []string // who wrote the comments after it
	editor   string   // who edited the first comment, if anyone
}

func (th fakeThread) url() string {
	return fmt.Sprintf("https://github.com/tunnel49/loom-e2e/pull/8#discussion_r%d", th.first)
}

// serveThreads makes g serve the threads in g.threads: the query for them, resolving one, and replying in one.
// g.replyRefusal and g.resolveRefusal are why GitHub refuses, by the thread's first comment and its ID.
func (g *gitHub) serveThreads(mux *http.ServeMux) {
	g.replyRefusal, g.resolveRefusal = map[int64]string{}, map[string]string{}
	g.replies = map[int64][]string{}
	user := func(login string) any {
		if login == "" {
			return nil
		}
		if name, isBot := strings.CutSuffix(login, "[bot]"); isBot {
			return map[string]string{"__typename": "Bot", "login": name}
		}
		return map[string]string{"__typename": "User", "login": login}
	}
	mux.HandleFunc("POST /graphql", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Query     string
			Variables struct {
				ID     string
				Number int
			}
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, `{"message": "Problems parsing JSON"}`, http.StatusBadRequest)
			return
		}
		if strings.Contains(in.Query, "resolveReviewThread") {
			if why := g.resolveRefusal[in.Variables.ID]; why != "" {
				json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"resolveReviewThread": nil},
					"errors": []any{map[string]string{"type": "FORBIDDEN", "message": why}}})
				return
			}
			g.resolved = append(g.resolved, in.Variables.ID)
			json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"resolveReviewThread": map[string]any{"thread": map[string]any{"isResolved": true}}}})
			return
		}
		nodes := []any{}
		for _, th := range g.threads {
			comments := []any{map[string]any{"fullDatabaseId": strconv.FormatInt(th.first, 10), "url": th.url(), "author": user(th.starter), "editor": user(th.editor)}}
			for i, who := range th.then {
				comments = append(comments, map[string]any{"fullDatabaseId": strconv.FormatInt(th.first+int64(i)+1, 10), "url": th.url(), "author": user(who), "editor": nil})
			}
			nodes = append(nodes, map[string]any{"id": th.id, "isResolved": th.resolved,
				"comments": map[string]any{"nodes": comments, "pageInfo": map[string]any{"hasNextPage": false}}})
		}
		json.NewEncoder(w).Encode(map[string]any{"data": map[string]any{"repository": map[string]any{"pullRequest": map[string]any{
			"reviewThreads": map[string]any{"nodes": nodes, "pageInfo": map[string]any{"hasNextPage": false, "endCursor": ""}}}}}})
	})
	mux.HandleFunc("POST /repos/tunnel49/loom-e2e/pulls/8/comments/{id}/replies", func(w http.ResponseWriter, r *http.Request) {
		var id int64
		fmt.Sscan(r.PathValue("id"), &id)
		if why := g.replyRefusal[id]; why != "" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(map[string]string{"message": why})
			return
		}
		var c struct{ Body string }
		json.NewDecoder(r.Body).Decode(&c)
		g.replies[id] = append(g.replies[id], c.Body)
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id": 2}`))
	})
}

const fixDefinition = `
instructions: Fix it.
answers: true
policy:
  allow: ["/internal/**/*_test.go"]
`

// answering runs both runs of finalize for the step fix, as its workflow does: the first checks the patch and the agent's
// answers, with the key, and the second pushes and answers the threads of pull request 8, which GitHub has as
// threads, after change has changed it. It gives GitHub and the second run's job, and the commit it pushed.
func answering(t *testing.T, answers any, threads []fakeThread, change func(g *gitHub, start string)) (*gitHub, job, string) {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 3)
	seal := func(data string) string {
		sealed, err := envelope.Seal(context.Background(), kms, []byte(data))
		if err != nil {
			t.Fatal(err)
		}
		return string(sealed)
	}
	given, err := json.Marshal(answers)
	if err != nil {
		t.Fatal(err)
	}
	c := checkout(t)
	agent := checkout(t)
	write(t, agent, map[string]string{"internal/run/a_test.go": "a2\n"})
	git(t, agent, "add", "--all")
	patch := git(t, agent, "diff", "--cached", "--binary", "--no-renames", "--full-index")
	artifact, loom, temp := t.TempDir(), t.TempDir(), t.TempDir()
	write(t, artifact, map[string]string{"patch.sealed": seal(string(patch)), "report.sealed": seal("I fixed it."), "answers.sealed": seal(string(given))})
	write(t, loom, map[string]string{"config/sandbox/fix.yaml": fixDefinition})
	g := newGitHub(t, c)
	git(t, c, "push", "--quiet", g.repo, "HEAD:refs/heads/"+fixBranch)
	start := strings.TrimSpace(string(git(t, c, "rev-parse", "HEAD")))
	g.containing = []map[string]any{pull("open", start)}
	g.threads = threads
	if change != nil {
		change(g, start)
	}
	first := map[string]string{
		"STEP": "fix", "COMMIT_DIR": c, "ARTIFACT_DIR": artifact, "RUNNER_TEMP": temp,
		"GITHUB_OUTPUT": filepath.Join(t.TempDir(), "outputs"),
		"ARTIFACT_KEY":  kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	var log bytes.Buffer
	if code := finalize.Main(loom, func(name string) string { return first[name] }, &log); code != 0 {
		t.Fatalf("the first run: exit code %d:\n%s", code, &log)
	}
	j := g.open(t, c, map[string]string{"STEP": "fix", "RUNNER_TEMP": temp})
	return g, j, strings.TrimSpace(string(git(t, g.repo, "rev-parse", fixBranch)))
}

type answer struct {
	Thread int64  `json:"thread"`
	State  string `json:"state"`
	Words  string `json:"words"`
}

// warnings gives the text of each warning on the run page.
func (j job) warnings() []string {
	var all []string
	for line := range strings.Lines(j.log) {
		if text, ok := strings.CutPrefix(strings.TrimSuffix(line, "\n"), "::warning::"); ok {
			all = append(all, strings.NewReplacer("%25", "%", "%0D", "\r", "%0A", "\n").Replace(text))
		}
	}
	return all
}

func (j job) wantNoWarning(t *testing.T) {
	t.Helper()
	if w := j.warnings(); len(w) > 0 {
		t.Errorf("warnings %q, want none", w)
	}
}

var (
	oneThread = fakeThread{id: "T1", first: 5058081101, starter: bot}
	other     = fakeThread{id: "T2", first: 5058081102, starter: bot}
)

// Scenario: A fixed thread (spec step-result).
func TestAFixedThreadIsAnsweredAndResolved(t *testing.T) {
	g, j, pushed := answering(t, []answer{{5058081101, "fixed", "Now it counts the last word."}}, []fakeThread{oneThread}, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if len(g.replies[5058081101]) != 1 {
		t.Fatalf("replies = %v, want one in the thread", g.replies)
	}
	body := g.replies[5058081101][0]
	for _, want := range []string{"**fixed**", "Now it counts the last word.", "/tunnel49/loom-e2e/commit/" + pushed, "/tunnel49/loom/actions/runs/123"} {
		if !strings.Contains(body, want) {
			t.Errorf("the answer lacks %q:\n%s", want, body)
		}
	}
	if strings.Join(g.resolved, ",") != "T1" {
		t.Errorf("resolved %v, want T1", g.resolved)
	}
	j.wantNoWarning(t)
}

// Scenario: A thread for a person (spec step-result).
func TestAThreadForAPersonStaysOpen(t *testing.T) {
	g, j, _ := answering(t, []answer{{5058081101, "person", "The finding asks for a new flag."}}, []fakeThread{oneThread}, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if len(g.replies[5058081101]) != 1 || !strings.Contains(g.replies[5058081101][0], "**for a person**") || !strings.Contains(g.replies[5058081101][0], "The finding asks for a new flag.") {
		t.Errorf("replies = %v, want one that says it is for a person, with the reason", g.replies)
	}
	if len(g.resolved) != 0 {
		t.Errorf("resolved %v, want none", g.resolved)
	}
}

// Scenario: A thread without an answer (spec step-result).
func TestAThreadWithoutAnAnswer(t *testing.T) {
	g, j, _ := answering(t, []answer{{5058081101, "fixed", "Done."}}, []fakeThread{oneThread, other}, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if len(g.replies[5058081102]) != 0 || strings.Join(g.resolved, ",") != "T1" {
		t.Errorf("replies %v, resolved %v; want the second thread left alone", g.replies, g.resolved)
	}
	if w := j.warnings(); len(w) != 1 || !strings.Contains(w[0], other.url()) {
		t.Errorf("warnings %q, want one that links %s", w, other.url())
	}
}

// Scenario: An answer that tries to act (spec step-result), and one that is too long.
func TestAnAnswerThatTriesToAct(t *testing.T) {
	words := "```\nCloses #1\n```\ncc @octocat ![x](https://example.com/x.png)"
	g, j, _ := answering(t, []answer{{5058081101, "fixed", words}}, []fakeThread{oneThread}, nil)
	if j.code != 0 || len(g.replies[5058081101]) != 1 {
		t.Fatalf("exit code %d, replies %v:\n%s", j.code, g.replies, j.log)
	}
	body := g.replies[5058081101][0]
	// The fence is longer than any run of backticks in the words, so nothing in them closes it.
	_, rest, _ := strings.Cut(body, "Its words:\n\n")
	if want := "````\n" + words + "\n````"; rest != want {
		t.Errorf("the words are %q, want %q", rest, want)
	}
}

func TestAnAnswerOver16KiBIsCut(t *testing.T) {
	words := strings.Repeat("é", 9000) + "THE END"
	g, j, _ := answering(t, []answer{{5058081101, "fixed", words}}, []fakeThread{oneThread}, nil)
	if j.code != 0 || len(g.replies[5058081101]) != 1 {
		t.Fatalf("exit code %d, replies %v:\n%s", j.code, g.replies, j.log)
	}
	body := g.replies[5058081101][0]
	if strings.Contains(body, "THE END") || len(body) > 16<<10+600 || !strings.Contains(body, "cut after 16 KiB") {
		t.Errorf("the answer is %d bytes and holds the end or lacks the note", len(body))
	}
	if strings.Contains(body, "\uFFFD") {
		t.Error("the cut splits a character")
	}
}

// Scenario: Nothing is pushed (spec step-result): the pull request has moved, or is closed. A patch that is rejected or
// changes nothing fails the first run, before there is a second.
func TestNothingPushedNothingAnswered(t *testing.T) {
	for name, change := range map[string]func(g *gitHub, start string){
		"moved": func(g *gitHub, start string) { g.containing = []map[string]any{pull("open", strings.Repeat("b", 40))} },
		"closed": func(g *gitHub, start string) {
			g.containing = nil
			g.closed = []map[string]any{pull("closed", start)}
		},
	} {
		t.Run(name, func(t *testing.T) {
			g, j, _ := answering(t, []answer{{5058081101, "fixed", "Done."}}, []fakeThread{oneThread}, change)
			if j.code == 0 {
				t.Errorf("exit code 0, want a failure:\n%s", j.log)
			}
			if len(g.replies) != 0 || len(g.resolved) != 0 {
				t.Errorf("replies %v, resolved %v; want none", g.replies, g.resolved)
			}
		})
	}
}

func TestARejectedPatchLeavesTheThreadsAlone(t *testing.T) {
	kms := envelopetest.CloudKMS(t, "", 3)
	seal := func(content string) string {
		sealed, err := envelope.Seal(context.Background(), kms, []byte(content))
		if err != nil {
			t.Fatal(err)
		}
		return string(sealed)
	}
	artifact, loom, temp := t.TempDir(), t.TempDir(), t.TempDir()
	write(t, artifact, map[string]string{"patch.sealed": seal(""), "answers.sealed": seal("[]")})
	write(t, loom, map[string]string{"config/sandbox/fix.yaml": fixDefinition})
	env := map[string]string{"STEP": "fix", "COMMIT_DIR": checkout(t), "ARTIFACT_DIR": artifact, "RUNNER_TEMP": temp,
		"GITHUB_OUTPUT": filepath.Join(t.TempDir(), "outputs"), "ARTIFACT_KEY": kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL}
	var log bytes.Buffer
	if code := finalize.Main(loom, func(name string) string { return env[name] }, &log); code == 0 || !strings.Contains(log.String(), "the patch changes nothing") {
		t.Errorf("exit code %d, want a failure that says that the patch changes nothing:\n%s", code, &log)
	}
}

// Scenario: A thread that a person wrote in (spec step-result), also when they wrote while the agent worked: the threads
// are read when the commit is pushed, not before the agent started.
func TestAThreadThatAPersonWroteIn(t *testing.T) {
	for name, th := range map[string]fakeThread{
		"a reply":  {id: "T1", first: 5058081101, starter: bot, then: []string{bot, "wren"}},
		"an edit":  {id: "T1", first: 5058081101, starter: bot, editor: "wren"},
		"by a bot": {id: "T1", first: 5058081101, starter: bot, then: []string{"dependabot[bot]"}},
	} {
		t.Run(name, func(t *testing.T) {
			g, j, _ := answering(t, []answer{{5058081101, "fixed", "Done."}}, []fakeThread{th}, nil)
			if j.code != 0 || len(g.replies[5058081101]) != 1 || len(g.resolved) != 0 {
				t.Errorf("exit code %d, replies %v, resolved %v; want an answer and no resolving:\n%s", j.code, g.replies, g.resolved, j.log)
			}
		})
	}
	t.Run("only the App", func(t *testing.T) {
		g, _, _ := answering(t, []answer{{5058081101, "fixed", "Done."}}, []fakeThread{{id: "T1", first: 5058081101, starter: bot, then: []string{bot}}}, nil)
		if strings.Join(g.resolved, ",") != "T1" {
			t.Errorf("resolved %v, want T1", g.resolved)
		}
	})
}

// Scenario: Not a thread of the reviewers (spec step-result), for each of the three.
func TestNotAThreadOfTheReviewers(t *testing.T) {
	threads := []fakeThread{
		{id: "P", first: 201, starter: "wren"},
		{id: "R", first: 202, starter: bot, resolved: true},
	}
	for name, id := range map[string]int64{"a person's": 201, "a resolved one": 202, "none": 999} {
		t.Run(name, func(t *testing.T) {
			g, j, _ := answering(t, []answer{{id, "fixed", "Done."}}, threads, nil)
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			if len(g.replies) != 0 || len(g.resolved) != 0 {
				t.Errorf("replies %v, resolved %v; want none", g.replies, g.resolved)
			}
			if w := j.warnings(); len(w) != 1 || !strings.Contains(w[0], fmt.Sprint(id)) {
				t.Errorf("warnings %q, want one that names %d", w, id)
			}
		})
	}
}

// Scenario: GitHub refuses an answer (spec step-result).
func TestGitHubRefusesAnAnswer(t *testing.T) {
	g, j, _ := answering(t, []answer{{5058081101, "fixed", "A."}, {5058081102, "fixed", "B."}}, []fakeThread{oneThread, other}, func(g *gitHub, _ string) {
		g.replyRefusal[5058081101] = "Pull request review thread is locked"
	})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if strings.Join(g.resolved, ",") != "T2" || len(g.replies[5058081101]) != 0 || len(g.replies[5058081102]) != 1 {
		t.Errorf("replies %v, resolved %v; want the second answered and resolved alone", g.replies, g.resolved)
	}
	if w := j.warnings(); len(w) != 1 || !strings.Contains(w[0], "Pull request review thread is locked") {
		t.Errorf("warnings %q, want one with GitHub's message", w)
	}
}

// Scenario: GitHub refuses an answer (spec step-result), case: it refuses to resolve the thread.
func TestGitHubRefusesToResolve(t *testing.T) {
	g, j, _ := answering(t, []answer{{5058081101, "fixed", "A."}}, []fakeThread{oneThread}, func(g *gitHub, _ string) {
		g.resolveRefusal["T1"] = "Resource not accessible by integration"
	})
	if j.code != 0 || len(g.replies[5058081101]) != 1 || len(g.resolved) != 0 {
		t.Errorf("exit code %d, replies %v, resolved %v; want the answer, not resolved, and success:\n%s", j.code, g.replies, g.resolved, j.log)
	}
	if w := j.warnings(); len(w) != 1 || !strings.Contains(w[0], "Resource not accessible by integration") {
		t.Errorf("warnings %q, want one with GitHub's message", w)
	}
}
