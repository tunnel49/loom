package build_test

import (
	"archive/zip"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/converter"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// fakeGitHub answers the GitHub Actions calls a build makes. What it does depends on how often it was
// asked, not on the time, which Temporal's test environment skips.
type fakeGitHub struct {
	app            *appFake // the App that signs in; none when nil
	refuse         string   // refuses to start a run, with this message
	loseAnswer     bool     // starts the first run, then answers 502
	listedAfter    int      // how many times the list of runs lacks the new run
	endsAfter      int      // how many reads find a run still going
	neverEnds      bool     // unless it is cancelled
	conclusion     string   // how the run ends; success if empty
	failedReads    int      // how many reads are answered with 502 first
	unknownFor     int      // how many reads are answered with 404 first, as for a moment after a run was started
	failedJob      string   // the job that fails when the run fails; finalize if empty
	jobMessage     string   // its message; "the patch changes nothing" if empty
	noMessage      bool     // the job has only the annotation that GitHub adds to every failed job
	noJobs         bool     // GitHub refuses to list the run's jobs
	endedFirst     bool     // refuses to cancel the run, since it has succeeded
	noArtifact     bool     // implement's run has no artifact
	noChange       string   // the no-change.json of the step propose's artifact no-change; none if empty
	noChangeRefuse string   // refuses to give that artifact with 403, with this message
	review         *fakeReview
	reviews        map[string]*fakeReview // by step, for a reviewer that isn't named review
	definitions    string                 // the directory of definitions the Activities read; oneReviewer if empty
	clock          *virtualClock          // what the Activities that wait see as time; a new one if nil
	onStart        func()                 // called while a run is being started
	onRead         func()                 // called when a run is read
	hold           <-chan struct{}        // no run ends until it is closed; none if nil
	onReadRun      func(id int)           // called with the run that is read
	pulls          []map[string]any       // the open pull requests of all repositories, newest first
	pullsRefuse    string                 // refuses to list them, with this message
	failRuns       map[int]string         // runs, by ID, that end as failure, with the message of their job
	grafana        *fakeGrafana           // where the flow sends its runs; nowhere if nil
	recording      string                 // the recording.json of the step propose's artifact; none if empty
	starling       []map[string]any       // the runs of tunnel49/starling started by a dispatch, newest first
	onStarling     func()                 // called when they are listed
	starlingReads  int                    // how many times they were listed
	starlingRefuse string                 // refuses to list them, with this message
	themes         []fakeTheme            // the open Themes, each in the repository of its page
	themesRefuse   string                 // refuses to list them with 403, with this message
	themesHang     bool                   // never answers when they are asked for
	parentsRefuse  string                 // refuses to give the issue above with 403, with this message
	parents        map[string]string      // the issue above each issue, as "tunnel49/loom#41"
	fields         map[string]string      // the field Pillar of each issue, as "tunnel49/loom#41"; empty for those not in it
	fieldsRefuse   string                 // refuses to give the field with 403, with this message
	fieldsRefuseAt string                 // ... only for this issue, as "tunnel49/loom#41"; for all if empty
	fieldsHang     bool                   // never answers when it is asked for
	fieldAsks      []string               // the issues whose field was asked for
	themeAsks      int                    // how often GitHub was asked about Themes or parents
	comments       []string               // the bodies of the comments on the issue of the Task in loom, oldest first
	commentRefuse  string                 // refuses to make a comment, with this message
	commentFails   int                    // how many times it answers 502 before a comment is made
	title          string                 // the title of the issue of loom-e2e#41; "Tally counts words too" if empty
	titleRefuse    string                 // refuses to give it with 403, with this message
	titleHangs     bool                   // never answers when it is asked for
	titleAsks      int                    // how often GitHub was asked for it
	author         string                 // who filed the Tasks in loom; github-actions[bot] if empty
	filed          string                 // when it was filed, RFC 3339; 2026-12-30T00:00:00Z if empty
	authorRefuse   string                 // refuses to give the Task with 403, with this message
	noAuthor       bool                   // GitHub names no user of the Task
	sandboxBody    string                 // the text of the Task's issue outside loom, which says its sandbox; none if empty
	sandboxRefuse  string                 // refuses to give the Task's issue outside loom for its sandbox with 403, with this message
	inFlow         bool                   // a flow runs against the fake, not an Activity alone
	sandboxRead    bool                   // the issue of loom-e2e#41 was given once for its sandbox, which the later asks for its title follow
	writes         []string               // every request that wasn't a GET to an issue's comments, as "METHOD path"
	sessionFake

	mu      sync.Mutex
	runs    []map[string]any // newest first, as GitHub lists them
	starts  []map[string]string
	cancels int

	cancelRefused string // the step whose run GitHub refuses to cancel, with 403

	together bool // a run was started while another was going
	state    map[int]*fakeRun
	ended    []int // the runs that ended, in that order
	reserved int   // the number left for the run of review, when review-two was started first
}

// fakeRun is how one run goes, which it takes from the fake's settings when it is started, so that runs can go on side by side.
type fakeRun struct {
	inputs     map[string]string
	neverEnds  bool
	own        bool // neverEnds comes from the run's own fakeReview, not from the fake's setting, which a test may clear later
	conclusion string
	endsAfter  int
	after      string // it ends only once the run of this step has ended
}

// runOf gives the state of the run with an ID, for the runs the fake knows.
func (f *fakeGitHub) runOf(id int) *fakeRun { return f.state[id] }

// waitsForOther says whether a run of one of two reviewers must go on, since the other hasn't been started yet: the
// reviewers are started some moments apart, and a run that ended before the other began would not show that they ran together.
func (f *fakeGitHub) waitsForOther(st *fakeRun) bool {
	other := map[string]string{"review": "review-two", "review-two": "review"}[st.inputs["step"]]
	if _, err := os.Stat(filepath.Join(f.definitions, other+".yaml")); err != nil { // the other isn't a reviewer here
		return false
	}
	rv := f.reviews[other]
	if other == "review" {
		rv = f.review
	}
	if rv != nil && rv.refuse != "" { // it will not start
		return false
	}
	return len(f.startsOf(other)) == 0
}

// waitsFor says whether a run must go on because the run of a step hasn't ended yet, which makes the order of their ends
// certain, whatever the order of their reads.
func (f *fakeGitHub) waitsFor(step string) bool {
	if step == "" {
		return false
	}
	for id, st := range f.state {
		if st.inputs["step"] == step && f.run(id)["status"] == "completed" {
			return false
		}
	}
	return true
}

// runPath gives the ID in a path that starts with prefix, and the rest of the path after it.
func runPath(path, prefix string) (int, string, bool) {
	rest, ok := strings.CutPrefix(path, prefix)
	if !ok {
		return 0, "", false
	}
	num, tail, _ := strings.Cut(rest, "/")
	id, err := strconv.Atoi(num)
	return id, tail, err == nil
}

// fakeReview is how the review's run goes: as a success that found nothing, if nil.
type fakeReview struct {
	refuse     string // refuses to start it, with this message
	conclusion string // how it ends; success if empty
	neverEnds  bool   // unless it is cancelled
	counts     string // its review.json
	endsAfter  int    // how many reads find it still going
	after      string // it ends only once the run of this step has ended, whatever the number of reads
}

const runs = "/repos/tunnel49/loom/actions/runs/"

func (f *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.app != nil && f.app.serve(f, w, r) {
		return
	}
	if r.Header.Get("Authorization") != "Bearer a-token" {
		answer(w, 401, map[string]any{"message": "Bad credentials"})
		return
	}
	if f.serveSessions(w, r) {
		return
	}
	switch path := r.URL.Path; {
	case r.Method == "POST" && path == "/repos/tunnel49/loom/actions/workflows/sandbox.yaml/dispatches":
		var body struct {
			Ref    string
			Inputs map[string]string
			Return bool `json:"return_run_details"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if f.refuse != "" || body.Ref != "main" || !body.Return {
			answer(w, 422, map[string]any{"message": f.refuse})
			return
		}
		rv := f.reviews[body.Inputs["step"]]
		if body.Inputs["step"] == "review" && f.review != nil {
			rv = f.review
		}
		if rv != nil {
			if rv.refuse != "" {
				answer(w, 422, map[string]any{"message": rv.refuse})
				return
			}
			f.neverEnds, f.conclusion = rv.neverEnds, rv.conclusion
		}
		for _, r := range f.runs {
			if r["status"] != "completed" {
				f.together = true
			}
		}
		f.starts = append(f.starts, body.Inputs)
		id := 100 + len(f.starts)
		// Reviewers that start together may be started in either order. The run of review-two that comes first leaves
		// the number before its own to review, so that the tests can name each run.
		free := func(id int) int { // the number a run has not got yet, and that is not left for review
			for f.state[id] != nil || (id == f.reserved && id != 0) {
				id++
			}
			return id
		}
		switch {
		case body.Inputs["step"] == "review" && f.reserved != 0:
			id, f.reserved = f.reserved, 0
		case body.Inputs["step"] == "review-two" && len(f.startsOf("review")) == 0:
			id = free(id)
			f.reserved, id = id, free(id+1)
		default:
			id = free(id)
		}
		if f.state == nil {
			f.state = map[int]*fakeRun{}
		}
		f.state[id] = &fakeRun{inputs: body.Inputs, neverEnds: f.neverEnds, own: rv != nil && rv.neverEnds, conclusion: f.conclusion, endsAfter: f.endsAfter}
		if rv != nil && rv.endsAfter > 0 {
			f.state[id].endsAfter = rv.endsAfter
		}
		if rv != nil {
			f.state[id].after = rv.after
		}
		f.add(id, fmt.Sprintf("%s %s#%s", body.Inputs["step"], body.Inputs["repository"], body.Inputs["issue"]), time.Now())
		if f.onStart != nil {
			f.onStart()
		}
		if f.loseAnswer {
			f.loseAnswer = false
			answer(w, 502, map[string]any{"message": "Server Error"})
			return
		}
		answer(w, 200, map[string]any{"workflow_run_id": id})
	case r.Method == "GET" && strings.HasPrefix(path, "/repos/tunnel49/") && strings.HasSuffix(path, "/pulls"):
		if f.pullsRefuse != "" {
			answer(w, 403, map[string]any{"message": f.pullsRefuse})
			return
		}
		if q := r.URL.Query(); q.Get("state") != "open" || q.Get("per_page") != "100" {
			answer(w, 422, map[string]any{"message": "unexpected query"})
			return
		}
		// Like GitHub, it lists the pull requests that are in the repository, wherever their head is.
		listed := []map[string]any{}
		for _, p := range f.pulls {
			in := p["base"].(map[string]any)["repo"].(map[string]any)["full_name"].(string)
			if path == "/repos/"+in+"/pulls" {
				listed = append(listed, p)
			}
		}
		answer(w, 200, listed)
	case r.Method == "GET" && path == "/repos/tunnel49/loom/actions/workflows/sandbox.yaml/runs":
		list := f.runs
		if f.listedAfter != 0 {
			f.listedAfter--
			list = slices.DeleteFunc(slices.Clone(list), func(r map[string]any) bool { return r["id"].(int) > 100 })
		}
		answer(w, 200, map[string]any{"workflow_runs": list})
	case r.Method == "GET" && f.knows(path, ""):
		id, _, _ := runPath(path, runs)
		st, run := f.runOf(id), f.run(id)
		if f.onRead != nil {
			f.onRead()
		}
		if f.onReadRun != nil {
			f.onReadRun(id)
		}
		if f.unknownFor > 0 {
			f.unknownFor--
			answer(w, 404, map[string]any{"message": "Not Found"})
			return
		}
		if f.failedReads > 0 {
			f.failedReads--
			answer(w, 502, map[string]any{"message": "Server Error"})
			return
		}
		if st.endsAfter > 0 {
			st.endsAfter--
			if f.endsAfter > 0 {
				f.endsAfter--
			}
		} else if !(st.neverEnds && (st.own || f.neverEnds)) && !f.held() && !f.waitsForOther(st) && !f.waitsFor(st.after) && run["status"] != "completed" {
			run["status"], run["conclusion"] = "completed", "success"
			f.ended = append(f.ended, id)
			if st.conclusion != "" {
				run["conclusion"] = st.conclusion
			}
			if _, fails := f.failRuns[id]; fails {
				run["conclusion"] = "failure"
			}
		}
		answer(w, 200, run)
	case r.Method == "GET" && f.knows(path, "jobs"):
		if f.noJobs {
			answer(w, 403, map[string]any{"message": "Resource not accessible by integration"})
			return
		}
		id, _, _ := runPath(path, runs)
		name := cmp.Or(f.failedJob, "finalize")
		if _, fails := f.failRuns[id]; fails && f.failedJob == "" {
			name = "act"
		}
		answer(w, 200, map[string]any{"jobs": []any{
			map[string]any{"id": 7, "name": "prepare", "conclusion": "success"},
			map[string]any{"id": id*10 + 8, "name": name, "conclusion": "failure"},
		}})
	case r.Method == "GET" && strings.HasPrefix(path, "/repos/tunnel49/loom/check-runs/") && strings.HasSuffix(path, "/annotations"):
		job, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(path, "/repos/tunnel49/loom/check-runs/"), "/annotations"))
		notes := []any{map[string]any{"annotation_level": "failure", "message": "Process completed with exit code 1."}}
		if !f.noMessage {
			notes = append(notes,
				map[string]any{"annotation_level": "notice", "message": "a notice"},
				map[string]any{"annotation_level": "failure", "message": cmp.Or(f.failRuns[job/10], f.jobMessage, "the patch changes nothing")})
		}
		answer(w, 200, notes)
	case r.Method == "GET" && f.knows(path, "artifacts") && r.URL.Query().Get("name") == "no-change":
		if f.noChangeRefuse != "" {
			answer(w, 403, map[string]any{"message": f.noChangeRefuse})
			return
		}
		list := []any{}
		if f.noChange != "" {
			id, _, _ := runPath(path, runs)
			list = append(list, map[string]any{"id": id + 1000}) // the artifact's ID is the run's and 1000
		}
		answer(w, 200, map[string]any{"artifacts": list})
	case r.Method == "GET" && len(f.runs) > 0 && path == fmt.Sprintf("/repos/tunnel49/loom/actions/artifacts/%d/zip", f.runs[0]["id"].(int)+1000):
		z := zip.NewWriter(w)
		file, _ := z.Create("no-change.json")
		_, _ = file.Write([]byte(f.noChange))
		_ = z.Close()
	case r.Method == "GET" && f.knows(path, "artifacts"):
		// The artifact's ID is the run's.
		id, _, _ := runPath(path, runs)
		list := []any{map[string]any{"id": id}}
		wanted := "review"
		if step := f.runOf(id).inputs["step"]; step == "implement" || step == "propose" || step == "record" || step == "fix" {
			wanted = "pull-request"
		}
		if r.URL.Query().Get("name") != wanted || f.noArtifact {
			list = []any{}
		}
		answer(w, 200, map[string]any{"artifacts": list})
	case r.Method == "GET" && strings.HasPrefix(path, "/repos/tunnel49/loom/actions/artifacts/") && strings.HasSuffix(path, "/zip"):
		http.Redirect(w, r, "/stored/"+strings.TrimSuffix(strings.TrimPrefix(path, "/repos/tunnel49/loom/actions/artifacts/"), "/zip"), http.StatusFound)
	case r.Method == "GET" && strings.HasPrefix(path, "/stored/"):
		id, _ := strconv.Atoi(strings.TrimPrefix(path, "/stored/"))
		last := f.runOf(id).inputs
		name, content := "pull-request.json", fmt.Sprintf(`{"repository":"tunnel49/%s","number":8,"commit":"c0ff33","step":"implement","issue":41}`, last["repository"])
		if last["step"] == "fix" {
			content = fmt.Sprintf(`{"repository":"tunnel49/%s","number":8,"commit":"beef42","step":"fix","issue":7}`, last["repository"])
		}
		if last["step"] != "implement" && last["step"] != "propose" && last["step"] != "record" && last["step"] != "fix" {
			name, content = "review.json", `{"commit":"c0ff33","block":0,"soon":0,"note":0}`
			rv := f.reviews[last["step"]]
			if last["step"] == "review" && f.review != nil {
				rv = f.review
			}
			if rv != nil && rv.counts != "" {
				content = rv.counts
			}
		}
		z := zip.NewWriter(w)
		file, _ := z.Create(name)
		_, _ = file.Write([]byte(content))
		if last["step"] == "propose" && f.recording != "" {
			file, _ = z.Create("recording.json")
			_, _ = file.Write([]byte(f.recording))
		}
		_ = z.Close()
	case r.Method == "POST" && f.knows(path, "cancel"):
		id, _, _ := runPath(path, runs)
		st := f.runOf(id)
		if f.cancelRefused != "" && st.inputs["step"] == f.cancelRefused {
			answer(w, 403, map[string]any{"message": "no cancelling"})
			return
		}
		f.cancels++
		st.neverEnds, st.endsAfter, st.conclusion = false, 1, "cancelled" // it takes a moment
		f.neverEnds = false
		if f.endedFirst {
			st.conclusion = "" // as a run that nobody stopped
			answer(w, 409, map[string]any{"message": "Cannot cancel a workflow run that is completed."})
			return
		}
		answer(w, 202, map[string]any{})
	case r.Method == "GET" && path == "/repos/tunnel49/starling/actions/runs":
		if r.URL.Query().Get("event") != "repository_dispatch" {
			answer(w, 422, map[string]any{"message": "unexpected query"})
			return
		}
		f.starlingReads++
		if f.onStarling != nil {
			f.onStarling()
		}
		if f.starlingRefuse != "" {
			answer(w, 403, map[string]any{"message": f.starlingRefuse})
			return
		}
		answer(w, 200, map[string]any{"workflow_runs": f.starling})
	case r.Method == "GET" && strings.HasPrefix(path, "/repos/tunnel49/") && strings.HasSuffix(path, "/issues"):
		f.themeAsks++
		if q := r.URL.Query(); q.Get("type") != "Theme" || q.Get("state") != "open" {
			answer(w, 422, map[string]any{"message": "unexpected query"})
			return
		}
		if f.themesRefuse != "" {
			answer(w, 403, map[string]any{"message": f.themesRefuse})
			return
		}
		if f.themesHang {
			io.Copy(io.Discard, r.Body) // else the server doesn't notice that the client has gone
			<-r.Context().Done()
			return
		}
		list := []any{}
		for _, th := range f.themes {
			if strings.HasPrefix(th.url, "https://github.com"+strings.TrimPrefix(path, "/repos")+"/") {
				list = append(list, map[string]any{"html_url": th.url, "title": th.title, "body": th.body})
			}
		}
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		size, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
		if page < 1 || size < 1 || size > 100 {
			answer(w, 422, map[string]any{"message": "unexpected query"})
			return
		}
		answer(w, 200, list[min((page-1)*size, len(list)):min(page*size, len(list))])
	case r.Method == "GET" && strings.HasPrefix(path, "/repos/tunnel49/") && strings.HasSuffix(path, "/issue-field-values"):
		parts := strings.Split(path, "/") // "", repos, owner, repo, issues, number, issue-field-values
		issue := parts[2] + "/" + parts[3] + "#" + parts[5]
		f.fieldAsks = append(f.fieldAsks, issue)
		if f.fieldsHang {
			io.Copy(io.Discard, r.Body)
			<-r.Context().Done()
			return
		}
		if f.fieldsRefuse != "" && (f.fieldsRefuseAt == "" || f.fieldsRefuseAt == issue) {
			answer(w, 403, map[string]any{"message": f.fieldsRefuse})
			return
		}
		values := []map[string]any{}
		if v, ok := f.fields[issue]; ok {
			values = append(values, map[string]any{"issue_field_name": "Pillar", "data_type": "single_select",
				"single_select_option": map[string]any{"name": v}})
		}
		answer(w, 200, values)
	case r.Method == "GET" && strings.HasPrefix(path, "/repos/tunnel49/") && strings.HasSuffix(path, "/parent"):
		f.themeAsks++
		if f.parentsRefuse != "" {
			answer(w, 403, map[string]any{"message": f.parentsRefuse})
			return
		}
		parts := strings.Split(path, "/") // "", repos, owner, repo, issues, number, parent
		parent, ok := f.parents[parts[2]+"/"+parts[3]+"#"+parts[5]]
		if !ok {
			answer(w, 404, map[string]any{"message": "Not Found"})
			return
		}
		repo, number, _ := strings.Cut(parent, "#")
		answer(w, 200, map[string]any{"html_url": "https://github.com/" + repo + "/issues/" + number})
	case strings.HasPrefix(path, "/repos/tunnel49/loom/issues/") && strings.HasSuffix(path, "/comments") && r.Method == "GET":
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		if r.URL.Query().Get("per_page") != "100" || page < 1 {
			answer(w, 422, map[string]any{"message": "unexpected query"})
			return
		}
		list := []map[string]any{}
		for _, body := range f.comments[min((page-1)*100, len(f.comments)):min(page*100, len(f.comments))] {
			list = append(list, map[string]any{"body": body})
		}
		answer(w, 200, list)
	case strings.HasPrefix(path, "/repos/tunnel49/loom/issues/") && strings.HasSuffix(path, "/comments") && r.Method == "POST":
		f.writes = append(f.writes, r.Method+" "+path)
		if f.commentFails > 0 {
			f.commentFails--
			answer(w, 502, map[string]any{"message": "Bad Gateway"})
			return
		}
		if f.commentRefuse != "" {
			answer(w, 403, map[string]any{"message": f.commentRefuse, "documentation_url": "https://docs.github.com/rest"})
			return
		}
		var body struct{ Body string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		f.comments = append(f.comments, body.Body)
		answer(w, 201, map[string]any{"id": 1})
	case r.Method == "GET" && strings.HasPrefix(path, "/repos/tunnel49/loom/issues/") && strings.Count(path, "/") == 5:
		if f.authorRefuse != "" {
			answer(w, 403, map[string]any{"message": f.authorRefuse})
			return
		}
		issue := map[string]any{"number": 41, "state": "open", "type": map[string]any{"name": "Task"},
			"labels": []any{map[string]any{"name": "loom:active"}}, "body": cmp.Or(f.sandboxBody, "## Change\n\n`count-words`\n"),
			"created_at": cmp.Or(f.filed, "2026-12-30T00:00:00Z")}
		if !f.noAuthor {
			issue["user"] = map[string]any{"login": cmp.Or(f.author, "github-actions[bot]")}
		}
		answer(w, 200, issue)
	case r.Method == "GET" && strings.HasPrefix(path, "/repos/tunnel49/") && strings.Count(path, "/") == 5 && strings.Contains(path, "/issues/") &&
		(!strings.HasPrefix(path, "/repos/tunnel49/loom-e2e/") || (f.inFlow && !f.sandboxRead)):
		// The first ask for the issue of a Task outside loom is the flow's, for its sandbox; the title is asked for later.
		if f.sandboxRefuse != "" {
			answer(w, 403, map[string]any{"message": f.sandboxRefuse})
			return
		}
		f.sandboxRead = true
		answer(w, 200, map[string]any{"number": 41, "title": cmp.Or(f.title, "Tally counts words too"), "body": f.sandboxBody})
	case r.Method == "GET" && strings.HasPrefix(path, "/repos/tunnel49/loom-e2e/issues/") && strings.Count(path, "/") == 5:
		f.titleAsks++
		if f.titleRefuse != "" {
			answer(w, 403, map[string]any{"message": f.titleRefuse})
			return
		}
		if f.titleHangs {
			io.Copy(io.Discard, r.Body) // else the server doesn't notice that the client has gone
			<-r.Context().Done()
			return
		}
		answer(w, 200, map[string]any{"number": 41, "title": cmp.Or(f.title, "Tally counts words too")})
	default:
		if r.Method != "GET" {
			f.writes = append(f.writes, r.Method+" "+path)
		}
		answer(w, 404, map[string]any{"message": "Not Found"})
	}
}

// fakeTheme is an open Theme: its page, its title and its text.
type fakeTheme struct{ url, title, body string }

// recordingRun is a run of tunnel49/starling that was created at the time, with the status and conclusion given.
func recordingRun(id int, title string, created time.Time, status, conclusion string) map[string]any {
	return map[string]any{"id": id, "display_title": title, "status": status, "conclusion": conclusion,
		"created_at": created.UTC().Format(time.RFC3339), "html_url": fmt.Sprintf("https://github.com/tunnel49/starling/actions/runs/%d", id)}
}

const recordingURL = "https://github.com/tunnel49/starling/actions/runs/9"
const recordingPage = "https://tunnel49.github.io/starling/loom-e2e-7.html"

// knows says whether the path is the run's own (tail empty) or a page of it, for a run that was started.
func (f *fakeGitHub) knows(path, tail string) bool {
	id, rest, ok := runPath(path, runs)
	return ok && rest == tail && f.state[id] != nil
}

// run gives the run with an ID, as GitHub lists it.
func (f *fakeGitHub) run(id int) map[string]any {
	for _, r := range f.runs {
		if r["id"] == id {
			return r
		}
	}
	return nil
}

func (f *fakeGitHub) add(id int, title string, created time.Time) {
	f.runs = append([]map[string]any{{"id": id, "display_title": title, "status": "in_progress",
		"created_at": created.UTC().Format(time.RFC3339), "html_url": runURL(id)}}, f.runs...)
}

func runURL(id int) string {
	return fmt.Sprintf("https://github.com/tunnel49/loom/actions/runs/%d", id)
}

func answer(w http.ResponseWriter, status int, body any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// virtualClock is time that passes only when something waits, so that a wait of minutes takes no time. Temporal's
// test environment ends an Activity at its timeout by the real clock, so that an Activity which waits for longer than
// its StartToCloseTimeout is ended here, as Temporal ends it, but without being tried again.
type virtualClock struct {
	mu     sync.Mutex
	t      time.Time
	begins map[string]time.Time // when each try of an Activity first waited
}

func (c *virtualClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *virtualClock) sleep(ctx context.Context, d time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	info := activity.GetInfo(ctx)
	key := fmt.Sprint(info.ActivityID, "/", info.Attempt)
	if c.begins == nil {
		c.begins = map[string]time.Time{}
	}
	if _, ok := c.begins[key]; !ok {
		c.begins[key] = c.t
	}
	c.t = c.t.Add(d)
	if c.t.Sub(c.begins[key]) >= info.StartToCloseTimeout {
		return temporal.NewNonRetryableApplicationError("timed out", "StartToCloseTimeout", nil)
	}
	return ctx.Err()
}

func activities(server *httptest.Server) *build.Activities {
	return activitiesOn(server, new(virtualClock))
}

func activitiesOn(server *httptest.Server, c *virtualClock) *build.Activities {
	return &build.Activities{
		GitHub:      build.GitHub{URL: server.URL, Repository: "tunnel49/loom", Ref: "main", Token: "a-token"},
		Clock:       build.Clock{Now: c.now, Sleep: c.sleep},
		Definitions: oneReviewer,
	}
}

// beat is a heartbeat that reached Temporal: from which Activity, and when.
type beat struct {
	activity string
	at       time.Time
}

// timeline records the Activities that a workflow runs, by their type, which Temporal's page shows as the name of
// each bar, and with which attempt each started.
type timeline struct {
	mu       sync.Mutex
	started  []string
	attempts []int32
	beats    []beat
}

// seen records the timeline of the build that env runs. now says what time the Activities see.
func (l *timeline) seen(env *testsuite.TestWorkflowEnvironment, c *virtualClock) {
	env.SetOnActivityStartedListener(func(info *activity.Info, _ context.Context, _ converter.EncodedValues) {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.started = append(l.started, info.ActivityType.Name)
		l.attempts = append(l.attempts, info.Attempt)
	})
	env.SetOnActivityHeartbeatListener(func(info *activity.Info, _ converter.EncodedValues) {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.beats = append(l.beats, beat{info.ActivityID, c.now()})
	})
}

// run builds issue 41 of loom-e2e in Temporal's test environment and gives the build's result.
func run(t *testing.T, f *fakeGitHub, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	return runIn(t, "loom-e2e", f, prepare...)
}

// runIn is run for another repository.
func runIn(t *testing.T, repository string, f *fakeGitHub, prepare ...func(*testsuite.TestWorkflowEnvironment)) (build.Built, error) {
	t.Helper()
	f.inFlow = true
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activitiesOn(server, cmp.Or(f.clock, new(virtualClock)))
	a.Definitions = cmp.Or(f.definitions, oneReviewer)
	a.Grafana = f.grafana.settings()
	a.Warn, a.Answer = f.warn, f.patience
	if f.app != nil {
		a.IDTokenURL, a.IDTokenRequest = server.URL+"/oidc?x=1", requestSecret
		if !f.app.noClientID {
			a.SessionsClientID = sessionsClient
		}
	}
	f.wrapSave(a, env)
	for _, p := range prepare {
		p(env)
	}
	env.ExecuteWorkflow(build.BuildChange, build.Change{Repository: repository, Issue: 41})
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

// duringReads calls do at the n-th read of a run of the step, from within the Activity that waits for the run, and
// gives the build a moment to take it in. Temporal's test environment moves its clock on only while no Activity runs,
// so that a build can't be told to be cancelled at a time while one waits.
func (f *fakeGitHub) duringReads(step string, n int, do func()) {
	reads := 0
	f.onRead = func() {
		if len(f.startsOf(step)) == 0 {
			return
		}
		if reads++; reads == n {
			do()
			time.Sleep(100 * time.Millisecond)
		}
	}
}

// startedOnce checks that the step implement was started once, and before any other.
func startedOnce(t *testing.T, f *fakeGitHub) {
	t.Helper()
	want := map[string]string{"step": "implement", "repository": "loom-e2e", "issue": "41"}
	if len(f.starts) == 0 || !maps.Equal(f.starts[0], want) || len(f.startsOf("implement")) != 1 {
		t.Errorf("started %v, want once %v", f.starts, want)
	}
}

// startsOf gives what each run of a step was started with.
func (f *fakeGitHub) startsOf(step string) []map[string]string {
	return slices.DeleteFunc(slices.Clone(f.starts), func(s map[string]string) bool { return s["step"] != step })
}

func succeeds(t *testing.T, f *fakeGitHub) {
	t.Helper()
	built, err := run(t, f)
	if err != nil || built.Run != runURL(101) || built.NoReview != "" || missing(built) {
		t.Errorf("got %+v, %v; want a link to run 101", built, err)
	}
}

func failsWith(t *testing.T, err error, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if err == nil || !strings.Contains(build.Reason(err), p) {
			t.Errorf("got %v, want it to say %q", err, p)
		}
	}
}

// Scenario: The step succeeds (spec change-build).
func TestTheStepSucceeds(t *testing.T) {
	f := &fakeGitHub{endsAfter: 3}
	succeeds(t, f)
	startedOnce(t, f)
}

// Scenario: The step doesn't succeed (spec change-build).
func TestTheStepDoesntSucceed(t *testing.T) {
	_, err := run(t, &fakeGitHub{endsAfter: 1, conclusion: "failure"})
	failsWith(t, err, "ended as failure", runURL(101), "finalize", "the patch changes nothing")
	if strings.Contains(build.Reason(err), "exit code") {
		t.Errorf("got %v, which has GitHub's own exit code as the reason", err)
	}
	// Cancelled in GitHub: no job gives a reason.
	f := &fakeGitHub{endsAfter: 1, conclusion: "cancelled", noJobs: true}
	_, err = run(t, f)
	failsWith(t, err, "ended as cancelled", runURL(101))
	if strings.Contains(build.Reason(err), "reason") {
		t.Errorf("got %v, want no reason for a cancelled run", err)
	}
}

// Scenario: The reason can't be read (spec change-build).
func TestTheReasonCantBeRead(t *testing.T) {
	_, err := run(t, &fakeGitHub{conclusion: "failure", noJobs: true})
	failsWith(t, err, "ended as failure", runURL(101), "the reason couldn't be read", "Resource not accessible by integration")
	_, err = run(t, &fakeGitHub{conclusion: "failure", noMessage: true})
	failsWith(t, err, "ended as failure", runURL(101), "the reason couldn't be read", "no message")
}

// Scenario: GitHub refuses to start the step (spec change-build).
func TestGitHubRefusesToStartTheStep(t *testing.T) {
	f := &fakeGitHub{refuse: "Unexpected inputs provided"}
	_, err := run(t, f)
	failsWith(t, err, "Unexpected inputs provided")
	if len(f.starts) != 0 || strings.Contains(build.Reason(err), "may have been started") {
		t.Errorf("started %v, and says %v", f.starts, err)
	}
}

// Case: a read that GitHub fails to answer is tried again
func TestAFailedReadIsTriedAgain(t *testing.T) {
	succeeds(t, &fakeGitHub{failedReads: 2})
}

// Case: GitHub doesn't know a run yet right after it was started, which is no error
func TestARunThatGitHubDoesntKnowYet(t *testing.T) {
	succeeds(t, &fakeGitHub{unknownFor: 2})
}

// Scenario: GitHub's answer is lost (spec change-build).
func TestAnswerLost(t *testing.T) {
	f := &fakeGitHub{loseAnswer: true}
	succeeds(t, f)
	startedOnce(t, f)
}

// Scenario: GitHub's answer is lost and the run is listed late (spec change-build).
func TestAnswerLostAndRunListedLate(t *testing.T) {
	f := &fakeGitHub{loseAnswer: true, listedAfter: 10}
	succeeds(t, f)
	startedOnce(t, f)
}

// Scenario: The run never shows up (spec change-build).
func TestTheRunNeverShowsUp(t *testing.T) {
	f := &fakeGitHub{loseAnswer: true, listedAfter: -1}
	_, err := run(t, f)
	failsWith(t, err, "Server Error", "may have been started")
	startedOnce(t, f)
}

// Scenario: An earlier run of the same issue (spec change-build).
func TestAnEarlierRunOfTheSameIssue(t *testing.T) {
	f := &fakeGitHub{loseAnswer: true, listedAfter: 3}
	f.add(99, "implement loom-e2e#41", time.Now().Add(-time.Minute))
	f.add(98, "implement loom-e2e#42", time.Now().Add(time.Second))
	succeeds(t, f)
	startedOnce(t, f)
}

// Scenario: The step takes too long (spec change-build).
func TestTheStepTakesTooLong(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	_, err := run(t, f)
	failsWith(t, err, "took longer than 2h")
	stopped(t, f)
}

// Scenario: The build is cancelled (spec change-build).
func TestTheBuildIsCancelled(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		f.duringReads("implement", 20, env.CancelWorkflow)
	})
	if !temporal.IsCanceledError(err) || build.Reason(err) != "the build was cancelled" {
		t.Errorf("got %v, want cancelled", err)
	}
	stopped(t, f)
}

// Scenario: The build is cancelled while its step is being started (spec change-build).
func TestTheBuildIsCancelledWhileItsStepIsBeingStarted(t *testing.T) {
	f := &fakeGitHub{neverEnds: true}
	_, err := run(t, f, func(env *testsuite.TestWorkflowEnvironment) {
		f.onStart = func() { env.CancelWorkflow(); time.Sleep(100 * time.Millisecond) }
	})
	if !temporal.IsCanceledError(err) {
		t.Errorf("got %v, want cancelled", err)
	}
	stopped(t, f)
}

// Scenario: The step ends just before it is stopped (spec change-build).
func TestTheStepEndsJustBeforeItIsStopped(t *testing.T) {
	f := &fakeGitHub{neverEnds: true, endedFirst: true}
	got, err := run(t, f)
	if err != nil || got.Run != runURL(101) || len(f.startsOf("implement")) != 1 {
		t.Errorf("got %+v, %v; want the run that succeeded", got, err)
	}
}

// stopped checks that the build stopped its step's run and waited for it to end.
func stopped(t *testing.T, f *fakeGitHub) {
	t.Helper()
	if f.cancels != 1 || f.runs[0]["status"] != "completed" {
		t.Errorf("the run was cancelled %d times and is %s", f.cancels, f.runs[0]["status"])
	}
}

// missing says whether a reviewer of the build has no result.
func missing(b build.Built) bool {
	return slices.ContainsFunc(b.Reviews, func(r build.Review) bool { return r.Missing != "" })
}

// oneReviewer holds the definitions that a test has unless it says otherwise: `implement` and one reviewer, `review`.
// They aren't loom's own, so that a new reviewer there changes no test here.
const oneReviewer = "testdata/one-reviewer"

// reviewersOf writes definitions into a new directory and gives it: each name is a step, and those in findings have
// findings as their result.
func reviewersOf(t *testing.T, findings []string, others ...string) string {
	t.Helper()
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.WriteFile(filepath.Join(dir, name+".yaml"), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range findings {
		write(name, "instructions: Review it.\nresult: findings\n")
	}
	for _, name := range others {
		write(name, "instructions: Build it.\n")
	}
	return dir
}

// held says whether a test still keeps the runs from ending, so that it needn't act within the time between two reads.
func (f *fakeGitHub) held() bool {
	if f.hold == nil {
		return false
	}
	select {
	case <-f.hold:
		return false
	default:
		return true
	}
}
