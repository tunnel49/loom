package build_test

import (
	"archive/zip"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// fakeSub is a sub-issue of the Story.
type fakeSub struct {
	id     int64
	number int
	body   string
	repo   string // loom if empty
}

// filedIssue is an issue that the flow filed.
type filedIssue struct {
	id            int64
	number        int
	title, body   string
	typeName      string
	hasLabels     bool
	blockedBy     []int64
	subOf         int
	linkedByStory bool
}

// fakeStory is GitHub as the flow split sees it: the Story 471 of loom, the sandbox runs of the step split, and the issues that the
// flow files. A Story is open, has the label loom:active and no sub-issue, unless a test says otherwise.
type fakeStory struct {
	state    string   // open if empty
	labels   []string // loom:active if nil
	typeName string   // Story if empty
	subs     []fakeSub

	handed     string // tasks.json; two empty lists if empty
	conclusion string // how the run ends; success if empty

	// refusals: "issue", "link" or "block", with the n-th time it is asked, from 1, mapped to GitHub's message
	refuse map[string]map[int]string
	// commentRefuse refuses the comment with this message
	commentRefuse string

	mu       sync.Mutex
	starts   []map[string]string
	issues   []*filedIssue
	asked    map[string]int
	comments []string
	other    []string // requests that write something else than what the flow may
}

const storyNumber = 471

func (f *fakeStory) issue(number int) *filedIssue {
	for _, i := range f.issues {
		if i.number == number {
			return i
		}
	}
	return nil
}

func (f *fakeStory) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer a-token" {
		answer(w, 401, map[string]any{"message": "Bad credentials"})
		return
	}
	body, _ := io.ReadAll(r.Body)
	path := r.URL.Path
	const repo = "/repos/tunnel49/loom/"
	const sandbox = repo + "actions/"
	if f.asked == nil {
		f.asked = map[string]int{}
	}
	refused := func(kind string) bool {
		f.asked[kind]++
		if message, ok := f.refuse[kind][f.asked[kind]]; ok {
			answer(w, 403, map[string]any{"message": message})
			return true
		}
		return false
	}
	switch {
	case r.Method == "POST" && strings.HasSuffix(path, "/dispatches"):
		var dispatch struct{ Inputs map[string]string }
		_ = json.Unmarshal(body, &dispatch)
		f.starts = append(f.starts, dispatch.Inputs)
		answer(w, 200, map[string]any{"workflow_run_id": 100 + len(f.starts)})
	case r.Method == "GET" && path == sandbox+"runs/101":
		answer(w, 200, map[string]any{"id": 101, "display_title": "split loom#471", "status": "completed",
			"conclusion": cmp.Or(f.conclusion, "success"), "html_url": runURL(101), "created_at": time.Now().UTC().Format(time.RFC3339)})
	case r.Method == "GET" && path == sandbox+"runs/101/jobs":
		answer(w, 200, map[string]any{"jobs": []any{map[string]any{"id": 8, "name": "act", "conclusion": "failure"}}})
	case r.Method == "GET" && path == repo+"check-runs/8/annotations":
		answer(w, 200, []any{map[string]any{"annotation_level": "failure", "message": "the agent gave up"}})
	case r.Method == "GET" && path == sandbox+"runs/101/artifacts":
		list := []any{}
		if r.URL.Query().Get("name") == "tasks" {
			list = append(list, map[string]any{"id": 101})
		}
		answer(w, 200, map[string]any{"artifacts": list})
	case r.Method == "GET" && path == sandbox+"artifacts/101/zip":
		z := zip.NewWriter(w)
		file, _ := z.Create("tasks.json")
		_, _ = file.Write([]byte(cmp.Or(f.handed, `{"cases":["A case."],"turned_down":"","tasks":[],"unclear":[]}`)))
		_ = z.Close()
	case r.Method == "GET" && path == fmt.Sprintf("%sissues/%d", repo, storyNumber):
		labels := []any{}
		names := f.labels
		if names == nil {
			names = []string{"loom:active"}
		}
		for _, l := range names {
			labels = append(labels, map[string]any{"name": l})
		}
		issue := map[string]any{"state": cmp.Or(f.state, "open"), "labels": labels}
		if name := cmp.Or(f.typeName, "Story"); name != "none" {
			issue["type"] = map[string]any{"name": name}
		}
		answer(w, 200, issue)
	case r.Method == "GET" && path == fmt.Sprintf("%sissues/%d/sub_issues", repo, storyNumber):
		subs := []any{}
		for _, s := range f.subs {
			subs = append(subs, map[string]any{"id": s.id, "number": s.number, "body": s.body, "state": "open",
				"repository_url": "https://api.github.com/repos/tunnel49/" + cmp.Or(s.repo, "loom")})
		}
		answer(w, 200, subs)
	case r.Method == "POST" && path == repo+"issues":
		if refused("issue") {
			return
		}
		var in struct {
			Title, Body, Type string
			Labels            []string
		}
		_ = json.Unmarshal(body, &in)
		n := 481 + len(f.issues)
		made := &filedIssue{id: int64(9000 + n), number: n, title: in.Title, body: in.Body, typeName: in.Type, hasLabels: len(in.Labels) > 0}
		f.issues = append(f.issues, made)
		answer(w, 201, map[string]any{"id": made.id, "number": n, "html_url": fmt.Sprintf("https://github.com/tunnel49/loom/issues/%d", n)})
	case r.Method == "POST" && path == fmt.Sprintf("%sissues/%d/sub_issues", repo, storyNumber):
		if refused("link") {
			return
		}
		var in struct {
			ID int64 `json:"sub_issue_id"`
		}
		_ = json.Unmarshal(body, &in)
		for _, i := range f.issues {
			if i.id == in.ID {
				i.subOf = storyNumber
			}
		}
		answer(w, 201, map[string]any{"number": storyNumber})
	case r.Method == "POST" && strings.HasSuffix(path, "/dependencies/blocked_by"):
		if refused("block") {
			return
		}
		var in struct {
			ID int64 `json:"issue_id"`
		}
		_ = json.Unmarshal(body, &in)
		var n int
		_, _ = fmt.Sscanf(strings.TrimPrefix(path, repo+"issues/"), "%d", &n)
		if i := f.issue(n); i != nil {
			i.blockedBy = append(i.blockedBy, in.ID)
		}
		answer(w, 201, map[string]any{})
	case r.Method == "POST" && path == fmt.Sprintf("%sissues/%d/comments", repo, storyNumber):
		if f.commentRefuse != "" {
			answer(w, 403, map[string]any{"message": f.commentRefuse})
			return
		}
		var in struct{ Body string }
		_ = json.Unmarshal(body, &in)
		f.comments = append(f.comments, in.Body)
		answer(w, 201, map[string]any{"id": 6000 + len(f.comments), "html_url": fmt.Sprintf("https://github.com/tunnel49/loom/issues/%d#issuecomment-%d", storyNumber, 6000+len(f.comments))})
	default:
		f.other = append(f.other, r.Method+" "+path)
		answer(w, 404, map[string]any{"message": "Not Found"})
	}
}

// asTask is a Task as the step hands it back, with the title "Task of <change>".
func asTask(change string, after ...string) string {
	return asTaskWith(change, "Gives of "+change+".", `["Holds of `+change+`."]`, `["Done of `+change+`."]`, after...)
}

func asTaskWith(change, gives, mustHold, doneWhen string, after ...string) string {
	return asTaskAssuming(change, gives, `[]`, mustHold, doneWhen, after...)
}

func asTaskAssuming(change, gives, assumes, mustHold, doneWhen string, after ...string) string {
	if after == nil {
		after = []string{}
	}
	list, _ := json.Marshal(after)
	giving, _ := json.Marshal(gives)
	return fmt.Sprintf(`{"title":"Task of %s","gives":%s,"assumes":%s,"must_hold":%s,"done_when":%s,"change":%q,"after":%s}`, change, giving, assumes, mustHold, doneWhen, change, list)
}

const oneCase = "On 2 May a writer sent a text that was too long, and it came back. If the Story had been done, they would have seen the length first."

func handing(tasks []string, unclear ...string) string {
	return handingCases([]string{oneCase}, tasks, unclear...)
}

// handingCases is what the step hands back with these cases.
func handingCases(cases, tasks []string, unclear ...string) string {
	list, _ := json.Marshal(cases)
	return `{"cases":` + string(list) + `,"turned_down":"","tasks":[` + strings.Join(tasks, ",") + `],"unclear":[` + strings.Join(unclear, ",") + `]}`
}

func asUnclear(n int) string {
	return fmt.Sprintf(`{"question":"Question %d?","suggestion":"Suggestion %d."}`, n, n)
}

// runSplit has the flow split run for Story 471 of loom in Temporal's test environment.
func runSplit(t *testing.T, f *fakeStory, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Register(env)
	for _, p := range prepare {
		p(env)
	}
	env.ExecuteWorkflow(build.SplitStory, build.Change{Repository: "loom", Issue: storyNumber})
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

var splitStarted = map[string]string{"step": "split", "repository": "loom", "issue": "471"}

// nothingWritten checks that nothing was filed and no comment written.
func nothingWritten(t *testing.T, f *fakeStory) {
	t.Helper()
	if len(f.issues) > 0 || len(f.comments) > 0 {
		t.Errorf("filed %d issues and wrote %d comments, want none", len(f.issues), len(f.comments))
	}
}

// Scenario: A Story that says enough (spec story-split).
func TestAStoryThatSaysEnough(t *testing.T) {
	f := &fakeStory{handed: handing([]string{asTask("count-words"), asTask("count-folder", "count-words")})}
	got, err := runSplit(t, f)
	if err != nil || got.Run != runURL(101) {
		t.Fatalf("got %+v, %v", got, err)
	}
	if len(f.starts) != 1 || !maps.Equal(f.starts[0], splitStarted) {
		t.Errorf("started %v, want once %v", f.starts, splitStarted)
	}
	if len(f.issues) != 2 {
		t.Fatalf("filed %d issues, want 2", len(f.issues))
	}
	for _, i := range f.issues {
		if i.typeName != "Task" || i.hasLabels || i.subOf != storyNumber {
			t.Errorf("issue %+v: want a Task without a label that is a sub-issue of the Story", i)
		}
	}
	if len(f.issues[0].blockedBy) != 0 || !slices.Equal(f.issues[1].blockedBy, []int64{f.issues[0].id}) {
		t.Errorf("blocked by %v and %v, want nothing and the first", f.issues[0].blockedBy, f.issues[1].blockedBy)
	}
	if len(f.other) > 0 {
		t.Errorf("GitHub was also asked %v", f.other)
	}
	if want := []string{"https://github.com/tunnel49/loom/issues/481", "https://github.com/tunnel49/loom/issues/482"}; !slices.Equal(got.Tasks, want) {
		t.Errorf("Tasks = %v, want %v", got.Tasks, want)
	}
}

// Scenario: A Story that says enough (spec story-split), when the form starts the flow by its name.
func TestASplitIsStartedByItsName(t *testing.T) {
	f := &fakeStory{handed: handing([]string{asTask("count-words")})}
	server := temporalServer(t)
	gh := httptest.NewServer(f)
	t.Cleanup(gh.Close)
	code, out := jobFor(t.Context(), "split", "loom", server.FrontendHostPort(), gh.URL, "471")
	ends(t, code, 0, out, "::notice::Built: https://github.com/tunnel49/loom/issues/471#issuecomment-6001", runURL(101))
	if len(f.starts) != 1 || !maps.Equal(f.starts[0], splitStarted) || len(f.issues) != 1 {
		t.Errorf("started %v and filed %d issues, want once %v and one", f.starts, len(f.issues), splitStarted)
	}
}

// Scenario: After a Task that is there already (spec story-split).
func TestAfterATaskThatIsThereAlready(t *testing.T) {
	f := &fakeStory{handed: handing([]string{asTask("count-folder", "count-words")}),
		subs: []fakeSub{{id: 7001, number: 12, body: "A Task.\n\n## Change\ncount-words\n"}, {id: 7002, number: 13, body: "Nothing."}}}
	_, err := runSplit(t, f)
	if err != nil || len(f.issues) != 1 || !slices.Equal(f.issues[0].blockedBy, []int64{7001}) {
		t.Fatalf("got %v with %+v, want the Task blocked by the sub-issue", err, f.issues)
	}
	if !strings.Contains(f.issues[0].body, "## Before it\n- #12\n") {
		t.Errorf("the Task says %q", f.issues[0].body)
	}
}

// Scenario: Any other issue (spec story-split), for each of the three.
func TestAnyOtherIssue(t *testing.T) {
	for name, c := range map[string]struct {
		f   *fakeStory
		say string
	}{
		"closed":        {&fakeStory{state: "closed"}, "closed"},
		"without label": {&fakeStory{labels: []string{"bug"}}, "loom:active"},
		"a Task":        {&fakeStory{typeName: "Task"}, "Stories only"},
		"with no type":  {&fakeStory{typeName: "none"}, "Stories only"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := runSplit(t, c.f)
			if err != nil || !strings.Contains(got.Nothing, c.say) {
				t.Errorf("got %+v, %v; want it to say %q", got, err, c.say)
			}
			if len(c.f.starts) != 0 {
				t.Errorf("started %v, want no run", c.f.starts)
			}
			nothingWritten(t, c.f)
		})
	}
}

// Scenario: Tasks and something unclear (spec story-split).
func TestTasksAndSomethingUnclear(t *testing.T) {
	f := &fakeStory{handed: handingCases([]string{"First case.", "Second\ncase."}, []string{asTask("count-words"), asTask("count-folder", "count-words")}, asUnclear(1))}
	got, err := runSplit(t, f)
	want := "**What this Story would have changed**\n- First case.\n- Second case.\n\n**The factory's agent split this Story into Tasks.** ([run](" + runURL(101) + "))\n\n**Tasks**\n- #481\n- #482\n\n" +
		"**What is unclear**\n1. Question 1?\n   I suggest: Suggestion 1.\n"
	if err != nil || len(f.comments) != 1 || f.comments[0] != want {
		t.Fatalf("got %v, comments %q; want one, %q", err, f.comments, want)
	}
	if !strings.HasSuffix(got.Comment, "#issuecomment-6001") || got.Run != runURL(101) {
		t.Errorf("got %+v, want links to the comment and the run", got)
	}
	if len(f.other) > 0 {
		t.Errorf("GitHub was also asked %v: the Story must stay as it is", f.other)
	}
}

// Scenario: A Story that is too unclear (spec story-split).
func TestAStoryThatIsTooUnclear(t *testing.T) {
	f := &fakeStory{handed: handing(nil, asUnclear(1), asUnclear(2))}
	_, err := runSplit(t, f)
	if err != nil || len(f.issues) != 0 || len(f.comments) != 1 {
		t.Fatalf("got %v, %d issues, comments %q", err, len(f.issues), f.comments)
	}
	for _, want := range []string{"**What this Story would have changed**\n- " + oneCase + "\n", "No Task was filed.", "1. Question 1?\n   I suggest: Suggestion 1.", "2. Question 2?\n   I suggest: Suggestion 2."} {
		if !strings.Contains(f.comments[0], want) {
			t.Errorf("the comment lacks %q:\n%s", want, f.comments[0])
		}
	}
}

// Scenario: Nothing left to file (spec story-split).
func TestNothingLeftToFile(t *testing.T) {
	f := &fakeStory{subs: []fakeSub{{id: 7001, number: 12, body: "## Change\ncount-words\n"}}}
	got, err := runSplit(t, f)
	if err != nil || !got.NothingToFile || got.Run != runURL(101) || got.Comment != "" {
		t.Errorf("got %+v, %v; want nothing to file and a link to the run", got, err)
	}
	nothingWritten(t, f)
}

// Scenario: Nothing left to file (spec story-split), as the job says it.
func TestTheJobSaysThereWasNothingToFile(t *testing.T) {
	f := &fakeStory{}
	temporal := temporalServer(t)
	gh := httptest.NewServer(f)
	t.Cleanup(gh.Close)
	code, out := jobFor(t.Context(), "split", "loom", temporal.FrontendHostPort(), gh.URL, "471")
	ends(t, code, 0, out, "nothing to file", runURL(101))
}

// Scenario: A Task's text (spec story-split).
func TestATasksText(t *testing.T) {
	f := &fakeStory{handed: handing([]string{asTask("count-words"), asTaskWith("count-folder", "Writers count a folder.", `["Empty lines don't count."]`,
		`["Counting a file of three words prints 3."]`, "count-words")})}
	if _, err := runSplit(t, f); err != nil || len(f.issues) != 2 {
		t.Fatalf("got %v, %d issues", err, len(f.issues))
	}
	want := "**What it gives the Story:** Writers count a folder.\n\n## Change\ncount-folder\n\n## What must hold\n- Empty lines don't count.\n\n" +
		"## Before it\n- #481\n\n## Done when\n- [ ] Counting a file of three words prints 3.\n\n" +
		"_Part of #471. The factory's agent wrote this from the Story ([run](" + runURL(101) + "))._\n"
	if f.issues[1].body != want {
		t.Errorf("the Task says %q, want %q", f.issues[1].body, want)
	}
	if strings.Contains(f.issues[0].body, "Before it") || f.issues[1].title != "Task of count-folder" {
		t.Errorf("the first Task says %q, the second's title is %q", f.issues[0].body, f.issues[1].title)
	}
}

// Scenario: A Task's text (spec story-split), for a Task that assumes two things and comes after the one filed as 481.
func TestATaskThatAssumes(t *testing.T) {
	f := &fakeStory{handed: handing([]string{asTaskAssuming("count-words", "Writers count a folder.", `["First, since a.","Second\nline, since b."]`,
		`["Empty lines don't count."]`, `["Counting a file of three words prints 3."]`)})}
	if _, err := runSplit(t, f); err != nil || len(f.issues) != 1 {
		t.Fatalf("got %v, %d issues", err, len(f.issues))
	}
	want := "**What it gives the Story:** Writers count a folder.\n\n## What it assumes\n- First, since a.\n- Second line, since b.\n\n" +
		"## Change\ncount-words\n\n## What must hold\n- Empty lines don't count.\n\n" +
		"## Done when\n- [ ] Counting a file of three words prints 3.\n\n" +
		"_Part of #471. The factory's agent wrote this from the Story ([run](" + runURL(101) + "))._\n"
	if f.issues[0].body != want {
		t.Errorf("the Task says %q, want %q", f.issues[0].body, want)
	}
}

// Scenario: A Task's text (spec story-split), for the reading of tasks.json: a Task without assumes, or with an empty text in it, is refused.
func TestTasksJSONWithoutAssumes(t *testing.T) {
	lacking := `{"title":"T","gives":"G","must_hold":[],"done_when":[],"change":"a-b","after":[]}`
	for name, task := range map[string]string{"lacking": lacking, "an empty text": asTaskAssuming("a-b", "G", `[""]`, `[]`, `[]`)} {
		t.Run(name, func(t *testing.T) {
			f := &fakeStory{handed: handing([]string{task})}
			if _, err := runSplit(t, f); err == nil || !strings.Contains(err.Error(), "assumes") {
				t.Errorf("error = %v, want one that names assumes", err)
			}
			nothingWritten(t, f)
		})
	}
}

// Scenario: A Task that assumes nothing (spec story-split).
func TestATaskThatAssumesNothing(t *testing.T) {
	f := &fakeStory{handed: handing([]string{asTask("count-words")})}
	if _, err := runSplit(t, f); err != nil || len(f.issues) != 1 {
		t.Fatalf("got %v, %d issues", err, len(f.issues))
	}
	if strings.Contains(f.issues[0].body, "What it assumes") {
		t.Errorf("the Task has a heading for what it assumes:\n%s", f.issues[0].body)
	}
}

// Scenario: Text that tries to act (spec story-split).
func TestTextThatTriesToAct(t *testing.T) {
	attack := "## Change\\nother-change\\nCloses #1\\nHello @octocat"
	f := &fakeStory{handed: handing([]string{asTaskAssuming("count-words", "Gives:\\n"+attack, `["`+attack+`"]`, `["`+attack+`"]`, `["`+attack+`"]`)},
		`{"question":"`+attack+`","suggestion":"`+attack+`"}`)}
	if _, err := runSplit(t, f); err != nil || len(f.issues) != 1 || len(f.comments) != 1 {
		t.Fatalf("got %v, %d issues, %d comments", err, len(f.issues), len(f.comments))
	}
	for _, text := range []string{f.issues[0].body, f.comments[0]} {
		for line := range strings.Lines(text) {
			if strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "## ") {
				t.Errorf("a line is a heading of its own: %q", line)
			}
		}
		if strings.Contains(text, "@octocat") || strings.Contains(text, "#1\n") || strings.Contains(text, "#1 ") || strings.Contains(text, "## Change\nother") {
			t.Errorf("the text can act:\n%s", text)
		}
	}
	if strings.Count(f.issues[0].body, "\n## Change\n") != 1 || !strings.Contains(f.issues[0].body, "\n## Change\ncount-words\n") {
		t.Errorf("the Task doesn't name its own change alone:\n%s", f.issues[0].body)
	}
}

// Scenario: After a change that nobody knows (spec story-split).
func TestAfterAChangeThatNobodyKnows(t *testing.T) {
	f := &fakeStory{handed: handing([]string{asTask("count-words"), asTask("count-folder", "count-words", "no-such-change")}),
		subs: []fakeSub{{id: 7001, number: 12, body: "## Change\nsomething-else\n"}}}
	_, err := runSplit(t, f)
	failsWith(t, err, "Task 2", "Task of count-folder", "no-such-change", runURL(101))
	nothingWritten(t, f)
}

// Scenario: The step fails (spec story-split).
func TestTheSplitStepFails(t *testing.T) {
	f := &fakeStory{conclusion: "failure"}
	_, err := runSplit(t, f)
	failsWith(t, err, "no Task was filed", "ended as failure", runURL(101), "act", "the agent gave up")
	nothingWritten(t, f)
}

// Scenario: The step fails (spec story-split), as the job says it.
func TestTheJobSaysWhyTheSplitFailed(t *testing.T) {
	temporal := temporalServer(t)
	f := &fakeStory{conclusion: "failure"}
	gh := httptest.NewServer(f)
	t.Cleanup(gh.Close)
	code, out := jobFor(t.Context(), "split", "loom", temporal.FrontendHostPort(), gh.URL, "471")
	ends(t, code, 1, out, "::error::no Task was filed", runURL(101))
}

// Scenario: GitHub refuses the second Task (spec story-split), and what it refuses of a Task's links, each tried once.
func TestGitHubRefusesATask(t *testing.T) {
	const message = "Resource not accessible by integration"
	three := handing([]string{asTask("one"), asTask("two", "one"), asTask("three")})
	for name, c := range map[string]struct {
		refuse map[string]map[int]string
		filed  int
		asks   map[string]int
	}{
		"the second Task":             {map[string]map[int]string{"issue": {2: message}}, 1, map[string]int{"issue": 2, "link": 1, "block": 0}},
		"the link of the second Task": {map[string]map[int]string{"link": {2: message}}, 2, map[string]int{"issue": 2, "link": 2, "block": 0}},
		"what blocks the second Task": {map[string]map[int]string{"block": {1: message}}, 2, map[string]int{"issue": 2, "link": 2, "block": 1}},
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeStory{handed: three, refuse: c.refuse}
			_, err := runSplit(t, f)
			failsWith(t, err, message, "https://github.com/tunnel49/loom/issues/481")
			if len(f.comments) > 0 || len(f.issues) != c.filed {
				t.Errorf("%d issues and %d comments, want %d issues and no comment", len(f.issues), len(f.comments), c.filed)
			}
			for kind, n := range c.asks {
				if f.asked[kind] != n {
					t.Errorf("GitHub was asked %d times to %s, want %d: %v", f.asked[kind], kind, n, f.asked)
				}
			}
			if c.filed == 2 {
				failsWith(t, err, "https://github.com/tunnel49/loom/issues/482")
			}
		})
	}
}

// The comment is the last write: when GitHub refuses it, the Tasks stay and the flow says where they are.
func TestTheSplitCommentIsRefused(t *testing.T) {
	f := &fakeStory{handed: handing([]string{asTask("one")}), commentRefuse: "Resource not accessible by integration"}
	_, err := runSplit(t, f)
	failsWith(t, err, "the comment on the Story can't be written", "Resource not accessible by integration", "issues/481")
	if len(f.issues) != 1 {
		t.Errorf("filed %d issues, want 1", len(f.issues))
	}
}

// Scenario: The flow split holds the repository's lock like every flow but discuss (specs change-build and runs-in-grafana).
func TestSplitIsALockedFlow(t *testing.T) {
	if build.Flows["split"] == nil {
		t.Fatal("the form can't start the flow split")
	}
}

// turnedDown is what the step hands back when it turns the Story down.
func turnedDown(reason string, cases ...string) string {
	if cases == nil {
		cases = []string{}
	}
	list, _ := json.Marshal(cases)
	text, _ := json.Marshal(reason)
	return `{"cases":` + string(list) + `,"turned_down":` + string(text) + `,"tasks":[],"unclear":[]}`
}

const proposalReason = "This is a Proposal, since it holds more than one Story: counting words, checking the spelling, and sending texts to a printer."

// Scenario: A Story that is turned down (spec story-split).
func TestAStoryThatIsTurnedDown(t *testing.T) {
	f := &fakeStory{handed: turnedDown(proposalReason)}
	got, err := runSplit(t, f)
	want := "**The factory turned this Story down and filed no Task.** ([run](" + runURL(101) + "))\n\n" + proposalReason + "\n"
	if err != nil || len(f.issues) != 0 || len(f.comments) != 1 || f.comments[0] != want {
		t.Fatalf("got %v, %d issues, comments %q; want one, %q", err, len(f.issues), f.comments, want)
	}
	if !got.TurnedDown || !strings.HasSuffix(got.Comment, "#issuecomment-6001") || got.Run != runURL(101) || got.NothingToFile {
		t.Errorf("got %+v, want a Story turned down with links to the comment and the run", got)
	}
	if len(f.other) > 0 {
		t.Errorf("GitHub was also asked %v: the Story must stay open and as it is", f.other)
	}
	for _, not := range []string{"Tasks", "unclear"} {
		if strings.Contains(f.comments[0], "**"+not) {
			t.Errorf("the comment has %q:\n%s", not, f.comments[0])
		}
	}
}

// Scenario: A Story that is turned down (spec story-split), as the job says it.
func TestTheJobSaysTheStoryIsTurnedDown(t *testing.T) {
	f := &fakeStory{handed: turnedDown(proposalReason, oneCase)}
	temporal := temporalServer(t)
	gh := httptest.NewServer(f)
	t.Cleanup(gh.Close)
	code, out := jobFor(t.Context(), "split", "loom", temporal.FrontendHostPort(), gh.URL, "471")
	ends(t, code, 0, out, "turned the Story down", "#issuecomment-6001", runURL(101))
	if strings.Contains(out, "Tasks were filed") {
		t.Errorf("the job says Tasks were filed: %s", out)
	}
}

// Scenario: A case or a reason that tries to act (spec story-split), for each of the two.
func TestACaseOrAReasonThatTriesToAct(t *testing.T) {
	attack := "## Change\nother-change\nCloses #1\nHello @octocat"
	for name, handed := range map[string]string{
		"a case":   handingCases([]string{attack}, nil, asUnclear(1)),
		"a reason": turnedDown(attack),
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeStory{handed: handed}
			if _, err := runSplit(t, f); err != nil || len(f.comments) != 1 {
				t.Fatalf("got %v, %d comments", err, len(f.comments))
			}
			text := f.comments[0]
			for line := range strings.Lines(text) {
				if strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "## Change") {
					t.Errorf("a line is a heading of its own: %q", line)
				}
			}
			if strings.Contains(text, "@octocat") || strings.Contains(text, "#1\n") || strings.Contains(text, "#1 ") || strings.Contains(text, "\n## Change") {
				t.Errorf("the text can act:\n%s", text)
			}
		})
	}
}

// Scenario: A Story that is turned down (spec story-split), when GitHub refuses the comment.
func TestTheTurnedDownCommentIsRefused(t *testing.T) {
	f := &fakeStory{handed: turnedDown(proposalReason), commentRefuse: "Resource not accessible by integration"}
	_, err := runSplit(t, f)
	failsWith(t, err, "the comment on it can't be written", "Resource not accessible by integration")
	if strings.Contains(err.Error(), "Tasks are filed") || strings.Contains(err.Error(), "Tasks filed") {
		t.Errorf("the flow says Tasks were filed: %v", err)
	}
}
