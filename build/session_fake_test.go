package build_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.temporal.io/sdk/activity"
	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// sessionFake is what fakeGitHub has for sessions: the log of each run's job act, and the artifacts of the issues.
type sessionFake struct {
	logs       map[int]string // the log of the job act, by run; a run without one has an act job that has no steps
	actJob     string         // "skipped", or "no machine" for a job without steps, for every run
	logAnswers []int          // the answers to the first requests for the log, which have no text; 200 after them
	// answers to the first requests to save an artifact, in order; each saves it or not, as it says; 201 after them
	answers   []artifactAnswer
	filler    int                // how many artifacts of other names each issue has already
	afterPost func(saved int)    // called after an artifact is saved, with how many are
	patience  time.Duration      // how long GitHub may take for one answer; the real limit when zero
	noCancel  bool               // GitHub refuses to cancel a run
	lostAfter int                // the first try of the Activity is lost after this many artifacts are saved
	artifacts []savedArtifact    // all that were saved, in order
	posts     []time.Time        // the time by f.clock at each request to save one
	lists     int                // how many times the issue's artifacts were listed
	warnings  []string           // what the run page says
	wmu       sync.Mutex         //
	logReads  int                //
	cancel    context.CancelFunc //
}

type artifactAnswer struct {
	status     int
	message    string
	retryAfter int           // seconds, for the header Retry-After
	saved      bool          // the artifact is saved all the same
	silent     time.Duration // GitHub says nothing for so long
}

type savedArtifact struct {
	Repository string
	Issue      int
	Name, Body string
}

func (f *fakeGitHub) warn(text string) {
	f.wmu.Lock()
	defer f.wmu.Unlock()
	f.warnings = append(f.warnings, text)
}

func (f *fakeGitHub) warned() []string {
	f.wmu.Lock()
	defer f.wmu.Unlock()
	return append([]string(nil), f.warnings...)
}

// saved gives the names of the artifacts of an issue, and their texts put together in the order of the names.
func (f *fakeGitHub) saved(repository string, issue int) (names []string, text string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, a := range f.artifacts {
		if a.Repository == repository && a.Issue == issue {
			names, text = append(names, a.Name), text+a.Body
		}
	}
	return
}

// wrapSave registers the Activities, with the one that saves a session as a job that is lost when f says so.
func (f *fakeGitHub) wrapSave(a *build.Activities, env interface {
	RegisterActivityWithOptions(any, activity.RegisterOptions)
}) {
	a.Register(wrapping{env, f, a})
}

type wrapping struct {
	env interface {
		RegisterActivityWithOptions(any, activity.RegisterOptions)
	}
	f *fakeGitHub
	a *build.Activities
}

func (w wrapping) RegisterActivityWithOptions(fn any, o activity.RegisterOptions) {
	if o.Name != "Save the session" || w.f.lostAfter == 0 {
		w.env.RegisterActivityWithOptions(fn, o)
		return
	}
	w.env.RegisterActivityWithOptions(func(ctx context.Context, s build.Session) error {
		if activity.GetInfo(ctx).Attempt > 1 {
			return w.a.SaveSession(ctx, s)
		}
		lost, cancel := context.WithCancel(ctx)
		defer cancel()
		w.f.mu.Lock()
		w.f.afterPost = func(n int) {
			if n == w.f.lostAfter {
				cancel()
			}
		}
		w.f.mu.Unlock()
		if err := w.a.SaveSession(lost, s); err != nil {
			return errors.New("the job is lost")
		}
		return nil
	}, o)
}

var _ = testsuite.WorkflowTestSuite{}

// serveSessions answers what concerns sessions, and says whether it did. The caller holds f.mu.
func (f *fakeGitHub) serveSessions(w http.ResponseWriter, r *http.Request) bool {
	path := r.URL.Path
	parts := strings.Split(path, "/") // "", repos, owner, repo, ...
	switch {
	case r.Method == "GET" && (f.logs != nil || f.actJob != "") && strings.HasPrefix(path, runs) && strings.HasSuffix(path, "/jobs"):
		id, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(path, runs), "/jobs"))
		act := map[string]any{"id": id*10 + 8, "name": "act", "conclusion": "success"}
		if _, fails := f.failRuns[id]; fails {
			act["conclusion"] = "failure"
		}
		_, has := f.logs[id]
		switch {
		case f.actJob == "skipped":
			act["conclusion"] = "skipped"
		case has:
			act["steps"] = []any{map[string]any{"name": "Set up job"}}
		}
		answer(w, 200, map[string]any{"jobs": []any{map[string]any{"id": 7, "name": "prepare", "conclusion": "success"}, act}})
		return true
	case r.Method == "GET" && strings.HasPrefix(path, "/repos/tunnel49/loom/actions/jobs/") && strings.HasSuffix(path, "/logs"):
		job, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(path, "/repos/tunnel49/loom/actions/jobs/"), "/logs"))
		f.logReads++
		if len(f.logAnswers) > 0 {
			status := f.logAnswers[0]
			f.logAnswers = f.logAnswers[1:]
			if status != 200 {
				answer(w, status, map[string]any{"message": "Not Found"})
				return true
			}
		}
		http.Redirect(w, r, fmt.Sprintf("/stored-log/%d", job/10), http.StatusFound)
		return true
	case r.Method == "POST" && f.noCancel && strings.HasSuffix(path, "/cancel"):
		answer(w, 403, map[string]any{"message": "Resource not accessible by integration"})
		return true
	case r.Method == "GET" && strings.HasPrefix(path, "/stored-log/"):
		id, _ := strconv.Atoi(strings.TrimPrefix(path, "/stored-log/"))
		_, _ = io.WriteString(w, f.logs[id])
		return true
	case len(parts) == 7 && parts[4] == "issues" && parts[6] == "artifacts":
		issue, _ := strconv.Atoi(parts[5])
		f.artifactsOf(w, r, parts[3], issue)
		return true
	}
	return false
}

func (f *fakeGitHub) artifactsOf(w http.ResponseWriter, r *http.Request, repository string, issue int) {
	if r.Method == "GET" {
		f.lists++
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		size, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
		if page < 1 || size < 1 || size > 100 {
			answer(w, 422, map[string]any{"message": "unexpected query"})
			return
		}
		var all []map[string]any
		for i := range f.filler {
			all = append(all, map[string]any{"name": fmt.Sprint("other ", i), "body": "x"})
		}
		for _, a := range f.artifacts {
			if a.Repository == repository && a.Issue == issue {
				all = append(all, map[string]any{"name": a.Name, "body": a.Body})
			}
		}
		list := all[min((page-1)*size, len(all)):min(page*size, len(all))]
		if list == nil {
			list = []map[string]any{}
		}
		answer(w, 200, list)
		return
	}
	var body struct{ Name, Type, Body string }
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Type != "generic" || body.Name == "" {
		answer(w, 422, map[string]any{"message": "unexpected body"})
		return
	}
	if f.clock != nil {
		f.posts = append(f.posts, f.clock.now())
	}
	save := func() {
		f.artifacts = append(f.artifacts, savedArtifact{repository, issue, body.Name, body.Body})
	}
	if len(f.answers) > 0 {
		a := f.answers[0]
		f.answers = f.answers[1:]
		if a.saved {
			save()
		}
		if a.silent > 0 {
			f.mu.Unlock()
			time.Sleep(a.silent)
			f.mu.Lock()
		}
		if a.retryAfter > 0 {
			w.Header().Set("Retry-After", strconv.Itoa(a.retryAfter))
		}
		answer(w, a.status, map[string]any{"message": a.message})
		return
	}
	save()
	if f.afterPost != nil {
		f.afterPost(len(f.artifacts))
	}
	answer(w, 201, map[string]any{"name": body.Name})
}

func sleepFor(d time.Duration) { time.Sleep(d) }
