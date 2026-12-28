package build_test

import (
	"archive/zip"
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// fakeComment is a comment on the issue. A bot's login is as GraphQL gives it, without [bot].
type fakeComment struct {
	id        int64
	body      string
	by        string
	bot       bool
	editedBy  string // who changed it last, if anyone did
	editedBot bool
}

// fakeDiscussion is GitHub as a round of the flow discuss sees it: the issue, its comments, the roles, the reactions and the
// sandbox runs of the step discuss. What it doesn't know is left to a fakeGitHub, when it has one. The issue is a Task that is
// open and has the label loom:active, unless a test says otherwise. The comments are the same for every issue.
type fakeDiscussion struct {
	*fakeGitHub
	state      string              // of the issue; open if empty
	labels     []string            // loom:active if nil
	typeName   string              // Task if empty; "none" for none
	isPull     bool                // the issue is a pull request
	body       string              // the issue's text, as the flow task reads it
	changes    []string            // the folders in openspec/changes on main; none for a folder that isn't there
	archive    []string            // the folders in openspec/changes/archive on main
	taskRefuse string              // refuses to start build.yaml, with this message
	taskStarts []map[string]string // the inputs of each start of build.yaml
	roles      map[string]string   // by login, as REST knows it; none for one that isn't there
	comments   []*fakeComment

	// the step's runs
	firstRun   int            // the ID of the first; 101 if 0
	endsAfter  int            // how many reads find a run still going
	holds      map[string]int // issues whose runs don't end, until the issue's entry is deleted
	conclusion string         // failure, or success if empty
	failedJob  string         // act if empty
	jobMessage string
	noArtifact bool
	parts      map[string]any // the step's answer, without needed and read_to; the one of the spec if nil
	readTos    map[int]string // read_to of the n-th run, instead of the newest comment
	rawAnswer  string         // answer.json as it is, instead of all above
	onRead     func(run, n int)
	onStart    func(run int)

	// GitHub's faults
	issueRefuse    string // refuses to give the issue, with this message
	commentsRefuse string // refuses to give the comments
	refusals       int    // how often it refuses them; always if 0
	roleRefuse     string // refuses to give a role
	writeRefuse    string // refuses to write a comment
	lostReplies    int    // how many comments are written and then answered with 502
	eyesRefuse     string // refuses 👀
	onWrite        func() // called when a comment is about to be written

	mu       sync.Mutex
	nextID   int64
	runs     []*discussionRun
	events   []string // "eyes 4711", "start 1", "comment 5000" in the order they happened
	requests []string
	graphql  int
	roleAsks []string
}

type discussionRun struct {
	id, issue, reads int
	status           string
	cancelled        bool
	conclusion       string
	inputs           map[string]string
}

func commentURL(issue int, id int64) string {
	return fmt.Sprintf("https://github.com/tunnel49/loom/issues/%d#issuecomment-%d", issue, id)
}

// newDiscussion is a Task whose one comment is by alice, who has Write, and mentions nobody.
func newDiscussion() *fakeDiscussion {
	return &fakeDiscussion{
		roles:    map[string]string{"alice": "write", "bob": "write", "carol": "read", "mallory": "none"},
		comments: []*fakeComment{{id: 4710, body: "Does it count empty lines?", by: "alice"}},
		nextID:   5000,
	}
}

// person adds a comment by a person with Write.
func (d *fakeDiscussion) person(id int64, body string) *fakeComment {
	c := &fakeComment{id: id, body: body, by: "alice"}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.comments = append(d.comments, c)
	return c
}

func (d *fakeDiscussion) addComment(c *fakeComment) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.comments = append(d.comments, c)
}

func (d *fakeDiscussion) answers() []*fakeComment {
	d.mu.Lock()
	defer d.mu.Unlock()
	var found []*fakeComment
	for _, c := range d.comments {
		if c.bot && c.by == "github-actions" && c.id >= 5000 {
			found = append(found, c)
		}
	}
	return found
}

// asks says how many GitHub requests there were.
func (d *fakeDiscussion) asks() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.requests)
}

func (d *fakeDiscussion) startsOfDiscuss() []map[string]string {
	d.mu.Lock()
	defer d.mu.Unlock()
	var all []map[string]string
	for _, r := range d.runs {
		all = append(all, r.inputs)
	}
	return all
}

func (d *fakeDiscussion) eventsNow() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.events)
}

func (d *fakeDiscussion) release(issue string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.holds, issue)
}

func (d *fakeDiscussion) hold(issue string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.holds == nil {
		d.holds = map[string]int{}
	}
	d.holds[issue] = 1
}

// answerFile is the file answer.json of the artifact answer that the run n hands on.
func (d *fakeDiscussion) answerFile(n int) []byte {
	if d.rawAnswer != "" {
		return []byte(d.rawAnswer)
	}
	parts := d.parts
	if parts == nil {
		parts = map[string]any{
			"replies":    []any{map[string]any{"asked": "Does it count empty lines?", "reply": "Yes, as wc does."}},
			"understood": []any{"Only words count, not characters."},
			"questions":  []any{map[string]any{"question": "What about a missing file?", "suggestion": "Fail and name it, as the other commands do."}},
			"open":       []any{"Whether it reads standard input."},
		}
	}
	all := map[string]any{"replies": []any{}, "understood": []any{}, "questions": []any{}, "open": []any{}}
	needed := false
	for k, v := range parts {
		all[k] = v
		needed = needed || len(v.([]any)) > 0
	}
	all["needed"] = needed
	var newest int64
	for _, c := range d.comments { // the agent is told what people and the factory's answers wrote
		if !c.bot || strings.HasPrefix(c.body, "<!-- loom:answer") {
			newest = max(newest, c.id)
		}
	}
	issue, _ := strconv.Atoi(d.runs[n-1].inputs["issue"])
	all["read_to"] = cmp.Or(d.readTos[n], commentURL(issue, newest))
	data, _ := json.Marshal(all)
	return data
}

func (d *fakeDiscussion) runOf(id int) *discussionRun {
	for _, r := range d.runs {
		if r.id == id {
			return r
		}
	}
	return nil
}

func user(login string, bot bool) map[string]any {
	kind := "User"
	if bot {
		kind = "Bot"
	}
	return map[string]any{"__typename": kind, "login": login}
}

func (d *fakeDiscussion) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Authorization") != "Bearer a-token" {
		answer(w, 401, map[string]any{"message": "Bad credentials"})
		return
	}
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	path := r.URL.Path
	const repo = "/repos/tunnel49/loom/"
	const sandbox = repo + "actions/"
	d.mu.Lock()
	runID := func(prefix, suffix string) (*discussionRun, bool) {
		rest, ok := strings.CutPrefix(path, prefix)
		if !ok {
			return nil, false
		}
		rest, ok = strings.CutSuffix(rest, suffix)
		n, err := strconv.Atoi(rest)
		if !ok || err != nil {
			return nil, false
		}
		run := d.runOf(n)
		return run, run != nil
	}
	switch {
	case r.Method == "POST" && path == repo+"actions/workflows/build.yaml/dispatches":
		var dispatch struct {
			Ref    string
			Inputs map[string]string
		}
		_ = json.Unmarshal(body, &dispatch)
		d.requests = append(d.requests, "dispatch build")
		if d.taskRefuse != "" {
			answer(w, 403, map[string]any{"message": d.taskRefuse})
		} else {
			d.taskStarts = append(d.taskStarts, dispatch.Inputs)
			d.events = append(d.events, "start task")
			answer(w, 200, map[string]any{"workflow_run_id": 900 + len(d.taskStarts)})
		}
		d.mu.Unlock()
		return
	case r.Method == "GET" && (path == repo+"contents/openspec/changes" || path == repo+"contents/openspec/changes/archive"):
		names := d.changes
		if strings.HasSuffix(path, "archive") {
			names = d.archive
		}
		if names == nil {
			answer(w, 404, map[string]any{"message": "Not Found"})
		} else {
			list := []any{}
			for _, n := range names {
				list = append(list, map[string]any{"name": n, "type": "dir"})
			}
			answer(w, 200, list)
		}
		d.mu.Unlock()
		return
	case r.Method == "GET" && strings.HasSuffix(path, "/dependencies/blocked_by"):
		answer(w, 200, []any{})
		d.mu.Unlock()
		return
	case r.Method == "POST" && strings.HasSuffix(path, "/dispatches") && strings.Contains(string(body), `"step":"discuss"`):
		var dispatch struct {
			Ref    string
			Inputs map[string]string
		}
		_ = json.Unmarshal(body, &dispatch)
		d.requests = append(d.requests, "dispatch")
		id := cmp.Or(d.firstRun, 101) + len(d.runs)
		run := &discussionRun{id: id, status: "in_progress", inputs: dispatch.Inputs}
		d.runs = append(d.runs, run)
		d.events = append(d.events, fmt.Sprint("start ", len(d.runs)))
		start := d.onStart
		n := len(d.runs)
		d.mu.Unlock()
		if start != nil {
			start(n)
		}
		answer(w, 200, map[string]any{"workflow_run_id": id})
		return
	case r.Method == "GET" && strings.HasPrefix(path, sandbox+"runs/") && strings.HasSuffix(path, "/artifacts"):
		if run, ok := runID(sandbox+"runs/", "/artifacts"); ok {
			list := []any{map[string]any{"id": run.id}}
			if r.URL.Query().Get("name") != "answer" || d.noArtifact {
				list = []any{}
			}
			answer(w, 200, map[string]any{"artifacts": list})
			d.mu.Unlock()
			return
		}
	case r.Method == "GET" && strings.HasPrefix(path, sandbox+"artifacts/") && strings.HasSuffix(path, "/zip"):
		if run, ok := runID(sandbox+"artifacts/", "/zip"); ok {
			n := slices.Index(d.runs, run) + 1
			z := zip.NewWriter(w)
			file, _ := z.Create("answer.json")
			_, _ = file.Write(d.answerFile(n))
			_ = z.Close()
			d.mu.Unlock()
			return
		}
	case r.Method == "GET" && strings.HasPrefix(path, sandbox+"runs/") && strings.HasSuffix(path, "/jobs"):
		if _, ok := runID(sandbox+"runs/", "/jobs"); ok {
			answer(w, 200, map[string]any{"jobs": []any{
				map[string]any{"id": 7, "name": "prepare", "conclusion": "success"},
				map[string]any{"id": 8, "name": cmp.Or(d.failedJob, "act"), "conclusion": "failure"},
			}})
			d.mu.Unlock()
			return
		}
	case r.Method == "GET" && path == repo+"check-runs/8/annotations":
		answer(w, 200, []any{map[string]any{"annotation_level": "failure", "message": cmp.Or(d.jobMessage, "the agent gave up")}})
		d.mu.Unlock()
		return
	case r.Method == "GET" && strings.HasPrefix(path, sandbox+"runs/") && !strings.Contains(strings.TrimPrefix(path, sandbox+"runs/"), "/"):
		if run, ok := runID(sandbox+"runs/", ""); ok {
			run.reads++
			n, hook, index := run.reads, d.onRead, slices.Index(d.runs, run)+1
			d.mu.Unlock()
			if hook != nil {
				hook(index, n)
			}
			d.mu.Lock()
			if run.status != "completed" && (run.cancelled || run.reads > d.endsAfter && d.holds[run.inputs["issue"]] == 0) {
				run.status = "completed"
				if !run.cancelled {
					run.conclusion = cmp.Or(d.conclusion, "success")
				}
			}
			answer(w, 200, map[string]any{"id": run.id, "display_title": "discuss loom#" + run.inputs["issue"], "status": run.status,
				"conclusion": run.conclusion, "html_url": runURL(run.id), "created_at": time.Now().UTC().Format(time.RFC3339)})
			d.mu.Unlock()
			return
		}
	case r.Method == "POST" && strings.HasPrefix(path, sandbox+"runs/") && strings.HasSuffix(path, "/cancel"):
		if run, ok := runID(sandbox+"runs/", "/cancel"); ok {
			if run.status == "completed" {
				answer(w, 409, map[string]any{"message": "Cannot cancel a workflow run that is completed."})
			} else {
				run.cancelled, run.conclusion = true, "cancelled"
				answer(w, 202, map[string]any{})
			}
			d.mu.Unlock()
			return
		}
	case path == "/graphql":
		d.requests = append(d.requests, "graphql")
		d.graphql++
		d.serveGraphQL(w, body)
		d.mu.Unlock()
		return
	case strings.HasPrefix(path, repo+"issues/") && !strings.Contains(strings.TrimPrefix(path, repo+"issues/"), "/"):
		d.requests = append(d.requests, "issue")
		if d.issueRefuse != "" {
			answer(w, 403, map[string]any{"message": d.issueRefuse})
		} else {
			labels := []any{}
			names := d.labels
			if names == nil {
				names = []string{"loom:active"}
			}
			for _, l := range names {
				labels = append(labels, map[string]any{"name": l})
			}
			issue := map[string]any{"state": cmp.Or(d.state, "open"), "labels": labels, "body": d.body}
			// GitHub names who filed the issue and when; a build beside the discussion needs it.
			author, filed := "github-actions[bot]", "2026-12-30T00:00:00Z"
			if d.fakeGitHub != nil {
				author, filed = cmp.Or(d.author, author), cmp.Or(d.filed, filed)
			}
			issue["user"] = map[string]any{"login": author}
			issue["created_at"] = filed
			if name := cmp.Or(d.typeName, "Task"); name != "none" {
				issue["type"] = map[string]any{"name": name}
			}
			if d.isPull {
				issue["pull_request"] = map[string]any{"url": "x"}
			}
			answer(w, 200, issue)
		}
		d.mu.Unlock()
		return
	case r.Method == "GET" && strings.HasPrefix(path, repo+"collaborators/") && strings.HasSuffix(path, "/permission"):
		login := strings.TrimSuffix(strings.TrimPrefix(path, repo+"collaborators/"), "/permission")
		d.requests = append(d.requests, "role "+login)
		d.roleAsks = append(d.roleAsks, login)
		if d.roleRefuse != "" {
			answer(w, 403, map[string]any{"message": d.roleRefuse})
		} else if role, ok := d.roles[login]; ok {
			answer(w, 200, map[string]any{"role_name": role})
		} else {
			answer(w, 404, map[string]any{"message": "Not Found"})
		}
		d.mu.Unlock()
		return
	case r.Method == "POST" && strings.HasPrefix(path, repo+"issues/comments/") && strings.HasSuffix(path, "/reactions"):
		d.requests = append(d.requests, "reaction")
		var reaction struct{ Content string }
		_ = json.Unmarshal(body, &reaction)
		id := strings.TrimSuffix(strings.TrimPrefix(path, repo+"issues/comments/"), "/reactions")
		switch {
		case d.eyesRefuse != "":
			answer(w, 403, map[string]any{"message": d.eyesRefuse})
		case reaction.Content != "eyes":
			answer(w, 422, map[string]any{"message": "unexpected content"})
		default:
			if !slices.Contains(d.events, "eyes "+id) {
				d.events = append(d.events, "eyes "+id)
			}
			answer(w, 201, map[string]any{"content": "eyes"})
		}
		d.mu.Unlock()
		return
	case r.Method == "POST" && strings.HasPrefix(path, repo+"issues/") && strings.HasSuffix(path, "/comments"):
		if hook := d.onWrite; hook != nil {
			d.mu.Unlock()
			hook()
			d.mu.Lock()
		}
		d.requests = append(d.requests, "write")
		issue := strings.TrimSuffix(strings.TrimPrefix(path, repo+"issues/"), "/comments")
		var posted struct{ Body string }
		_ = json.Unmarshal(body, &posted)
		switch {
		case d.writeRefuse != "":
			answer(w, 403, map[string]any{"message": d.writeRefuse, "documentation_url": "https://docs.github.com/rest"})
		default:
			c := &fakeComment{id: d.nextID, body: posted.Body, by: "github-actions", bot: true}
			d.nextID++
			d.comments = append(d.comments, c)
			d.events = append(d.events, fmt.Sprint("comment ", c.id))
			if d.lostReplies > 0 {
				d.lostReplies--
				answer(w, 502, map[string]any{"message": "Bad Gateway"})
			} else {
				n, _ := strconv.Atoi(issue)
				answer(w, 201, map[string]any{"id": c.id, "html_url": commentURL(n, c.id)})
			}
		}
		d.mu.Unlock()
		return
	}
	d.mu.Unlock()
	if d.fakeGitHub != nil {
		d.fakeGitHub.ServeHTTP(w, r)
		return
	}
	answer(w, 404, map[string]any{"message": "Not Found"})
}

// serveGraphQL gives a page of the comments, 100 at most. The cursor is the number of comments before it. d.mu is held.
func (d *fakeDiscussion) serveGraphQL(w http.ResponseWriter, body []byte) {
	var q struct {
		Variables struct {
			Owner, Name string
			Number      int
			First       int
			After       *string
		}
	}
	_ = json.Unmarshal(body, &q)
	if d.commentsRefuse != "" {
		answer(w, 403, map[string]any{"message": d.commentsRefuse})
		if d.refusals > 0 {
			if d.refusals--; d.refusals == 0 {
				d.commentsRefuse = ""
			}
		}
		return
	}
	if q.Variables.Owner != "tunnel49" || q.Variables.Name != "loom" || q.Variables.First != 100 {
		answer(w, 422, map[string]any{"message": "unexpected query"})
		return
	}
	from := 0
	if q.Variables.After != nil {
		from, _ = strconv.Atoi(*q.Variables.After)
	}
	to := min(from+100, len(d.comments))
	var nodes []any
	for _, c := range d.comments[from:to] {
		created := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC).Add(time.Duration(c.id) * time.Second)
		node := map[string]any{"body": c.body, "url": commentURL(q.Variables.Number, c.id), "createdAt": created.Format(time.RFC3339),
			"author": user(c.by, c.bot), "lastEditedAt": nil, "editor": nil}
		if c.editedBy != "" {
			node["lastEditedAt"] = created.Add(time.Hour).Format(time.RFC3339)
			node["editor"] = user(c.editedBy, c.editedBot)
		}
		nodes = append(nodes, node)
	}
	answer(w, 200, map[string]any{"data": map[string]any{"repository": map[string]any{"issue": map[string]any{"comments": map[string]any{
		"nodes": nodes, "pageInfo": map[string]any{"hasNextPage": to < len(d.comments), "endCursor": strconv.Itoa(to)}}}}}})
}

// runDiscuss has the flow discuss run for issue 479 of loom in Temporal's test environment.
func runDiscuss(t *testing.T, d *fakeDiscussion, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	return runDiscussOn(t, "loom", 479, d, prepare...)
}

const jobRunURL = "https://github.com/tunnel49/loom/actions/runs/202"

func runDiscussOn(t *testing.T, repository string, issue int, d *fakeDiscussion, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(d)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	if d.fakeGitHub != nil {
		a.Grafana = d.grafana.settings()
	}
	a.Job = jobRunURL
	a.Register(env)
	for _, p := range prepare {
		p(env)
	}
	env.ExecuteWorkflow(build.DiscussIssue, build.Change{Repository: repository, Issue: issue})
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

// discussJob runs the job of build.yaml for a flow on an issue of loom, with what GitHub sets for the job's own run.
func discussJob(ctx context.Context, flow, temporal, github, issue string) (int, string) {
	return jobFor(ctx, flow, "loom", temporal, github, issue)
}

// jobFor is job for any flow on an issue of a repository.
func jobFor(ctx context.Context, flow, repository, temporal, github, issue string) (int, string) {
	env := map[string]string{"DEFINITIONS": oneReviewer,
		"TEMPORAL_ADDRESS": temporal, "TEMPORAL_NAMESPACE": "default",
		"GITHUB_API_URL": github, "GITHUB_REPOSITORY": "tunnel49/loom", "GITHUB_REF_NAME": "main", "GH_TOKEN": "a-token",
		"GITHUB_SERVER_URL": "https://github.com", "GITHUB_RUN_ID": "202",
		"FLOW": flow, "REPOSITORY": repository, "ISSUE": issue,
	}
	var out bytes.Buffer
	code := build.Main(ctx, build.Flows, func(name string) string { return env[name] }, &out)
	return code, out.String()
}

// discussServers starts Temporal's local server and the fake GitHub, and gives their addresses.
func discussServers(t *testing.T, d *fakeDiscussion) (temporal, github string) {
	t.Helper()
	server := temporalServer(t)
	gh := httptest.NewServer(d)
	t.Cleanup(gh.Close)
	return server.FrontendHostPort(), gh.URL
}
