package build_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

const authorsSpec = "active-tasks"

// settings writes a config directory with the given task-authors.yaml; no file when text is empty and missing is set.
func settings(t *testing.T, text string) string {
	t.Helper()
	dir := t.TempDir()
	workflows, err := os.ReadFile(filepath.Join("..", "config", "build-workflows.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "build-workflows.yaml"), workflows, 0o644); err != nil {
		t.Fatal(err)
	}
	if text != "" {
		if err := os.WriteFile(filepath.Join(dir, "task-authors.yaml"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const defaultSetting = "authors: []\nsince: 2026-12-29T00:00:00Z\n"

var threeFlows = map[string]build.Flow{"task": build.WorkOnTask, "propose": build.ProposeChange, "build": build.BuildChange}

// runAuthored runs flow for issue 41 of repository, with the config directory dir.
func runAuthored(t *testing.T, flow build.Flow, repository string, f *fakeGitHub, dir string) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Config = dir
	a.Grafana = f.grafana.settings()
	a.Register(env)
	env.ExecuteWorkflow(flow, build.Change{Repository: repository, Issue: 41})
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

// refused checks that the flow ended with an error that has all of parts, and started no step.
func refused(t *testing.T, name string, f *fakeGitHub, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Errorf("%s: the flow didn't fail", name)
		return
	}
	for _, p := range parts {
		if !strings.Contains(build.Reason(err), p) {
			t.Errorf("%s: the error %q lacks %q", name, build.Reason(err), p)
		}
	}
	if len(f.starts) != 0 {
		t.Errorf("%s: started %v, want nothing", name, f.starts)
	}
}

// wentOn checks that the flow wasn't stopped by the rule: it started a step.
func wentOn(t *testing.T, name string, f *fakeGitHub, err error) {
	t.Helper()
	if err != nil || len(f.starts) == 0 {
		t.Errorf("%s: err %v, started %v; want the flow to go on", name, err, f.starts)
	}
}

// Scenario: A Task that the factory made from a Story (spec active-tasks).
func TestATaskThatTheFactoryMadeFromAStory(t *testing.T) {
	for name, flow := range threeFlows {
		f := &fakeGitHub{author: "github-actions[bot]", filed: "2027-01-05T00:00:00Z"}
		_, err := runAuthored(t, flow, "loom", f, settings(t, defaultSetting))
		wentOn(t, name, f, err)
	}
}

// Scenario: A Task that a session filed (spec active-tasks).
func TestATaskThatASessionFiled(t *testing.T) {
	for name, flow := range threeFlows {
		f := &fakeGitHub{author: "a-user", filed: "2026-12-30T10:00:00Z"}
		_, err := runAuthored(t, flow, "loom", f, settings(t, defaultSetting))
		refused(t, name, f, err, "loom#41", "`a-user`", "Story")
	}
}

// Scenario: A Task from before (spec active-tasks).
func TestATaskFromBefore(t *testing.T) {
	for _, c := range []struct {
		filed string
		goes  bool
	}{{"2026-12-28T23:59:59Z", true}, {"2026-12-29T00:00:00Z", false}, {"2026-12-29T00:59:59+01:00", true}} {
		f := &fakeGitHub{author: "a-user", filed: c.filed}
		_, err := runAuthored(t, build.WorkOnTask, "loom", f, settings(t, defaultSetting))
		if c.goes {
			wentOn(t, c.filed, f, err)
		} else {
			refused(t, c.filed, f, err, "`a-user`")
		}
	}
}

// Scenario: Somebody on the list (spec active-tasks).
func TestSomebodyOnTheList(t *testing.T) {
	for _, login := range []string{"a-user", "A-User", "a-USER"} {
		f := &fakeGitHub{author: login, filed: "2026-12-30T00:00:00Z"}
		_, err := runAuthored(t, build.WorkOnTask, "loom", f, settings(t, "authors: [a-user]\nsince: 2026-12-29T00:00:00Z\n"))
		wentOn(t, login, f, err)
	}
	f := &fakeGitHub{author: "b-user", filed: "2026-12-30T00:00:00Z"}
	_, err := runAuthored(t, build.WorkOnTask, "loom", f, settings(t, "authors: [a-user]\nsince: 2026-12-29T00:00:00Z\n"))
	refused(t, "another", f, err, "`b-user`")
}

// Scenario: A Task in another repository (spec active-tasks).
func TestATaskInAnotherRepository(t *testing.T) {
	f := &fakeTask{fakeGitHub: &fakeGitHub{author: "a-user", filed: "2026-12-30T00:00:00Z"}}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Config = settings(t, "") // not even read for another repository
	a.Register(env)
	env.ExecuteWorkflow(build.WorkOnTask, build.Change{Repository: "loom-e2e", Issue: 7})
	if err := env.GetWorkflowError(); err != nil || len(f.starts) != 1 {
		t.Errorf("err %v, started %v; want the flow to go on", err, f.starts)
	}
}

// Scenario: The setting can't be read (spec active-tasks).
func TestTheSettingCantBeRead(t *testing.T) {
	cases := map[string]string{
		"missing":      "",
		"no time":      "authors: []\n",
		"no authors":   "since: 2026-12-29T00:00:00Z\n",
		"unknown key":  defaultSetting + "extra: 1\n",
		"authors text": "authors: a-user\nsince: 2026-12-29T00:00:00Z\n",
		"login number": "authors: [12]\nsince: 2026-12-29T00:00:00Z\n",
		"time text":    "authors: []\nsince: yesterday\n",
		"time number":  "authors: []\nsince: 5\n",
		"not a map":    "- a\n",
	}
	for what, text := range cases {
		for name, flow := range threeFlows {
			f := &fakeGitHub{author: "github-actions[bot]"}
			_, err := runAuthored(t, flow, "loom", f, settings(t, text))
			refused(t, what+" "+name, f, err, "config/task-authors.yaml")
		}
	}
}

// Scenario: The setting can't be read (spec active-tasks), for the file of this repository.
func TestTheSettingOfLoomIsRight(t *testing.T) {
	data, err := os.ReadFile("../config/task-authors.yaml")
	if err != nil {
		t.Fatal(err)
	}
	want := "# Whose Tasks in loom the factory starts, beside those it made from a Story itself (docs/decisions/0040-only-tasks-from-a-story-start).\n" +
		"# GitHub logins. Empty: nobody's.\nauthors: []\n# A Task filed before this time starts whoever filed it.\nsince: 2026-12-29T00:00:00Z\n"
	if string(data) != want {
		t.Errorf("the file is\n%s\nwant\n%s", data, want)
	}
	f := &fakeGitHub{author: "a-user", filed: "2026-12-28T00:00:00Z"}
	_, err = runAuthored(t, build.WorkOnTask, "loom", f, "../config")
	wentOn(t, "a Task from before", f, err)
	f = &fakeGitHub{author: "a-user", filed: "2026-12-29T00:00:00Z"}
	_, err = runAuthored(t, build.WorkOnTask, "loom", f, "../config")
	refused(t, "a Task at the time", f, err, "`a-user`")
}

// Scenario: A Task that a session filed (spec active-tasks), when GitHub doesn't say who filed it.
func TestGitHubDoesntSayWhoFiledTheTask(t *testing.T) {
	for name, flow := range threeFlows {
		f := &fakeGitHub{authorRefuse: "Resource not accessible"}
		_, err := runAuthored(t, flow, "loom", f, settings(t, defaultSetting))
		refused(t, name, f, err, "Resource not accessible")

		f = &fakeGitHub{noAuthor: true}
		_, err = runAuthored(t, flow, "loom", f, settings(t, defaultSetting))
		refused(t, name+" no user", f, err, "doesn't say who filed")
	}
}

// Scenario: When nothing is due, nothing is started (spec active-tasks), for a Task that a session filed.
func TestNothingDueEndsWithSuccessWhoeverFiledTheTask(t *testing.T) {
	for name, d := range map[string]*fakeDiscussion{
		"no label": {fakeGitHub: &fakeGitHub{author: "a-user", filed: "2026-12-30T00:00:00Z"}, labels: []string{"bug"}},
		"closed":   {fakeGitHub: &fakeGitHub{author: "a-user", filed: "2026-12-30T00:00:00Z"}, state: "closed"},
	} {
		server := httptest.NewServer(d)
		t.Cleanup(server.Close)
		env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
		a := activities(server)
		a.Config = settings(t, defaultSetting)
		a.Register(env)
		env.ExecuteWorkflow(build.WorkOnTask, build.Change{Repository: "loom", Issue: 41})
		if err := env.GetWorkflowError(); err != nil {
			t.Errorf("%s: the flow failed: %v", name, err)
			continue
		}
		var built build.Built
		if err := env.GetWorkflowResult(&built); err != nil {
			t.Fatal(err)
		}
		if built.Nothing == "" || strings.Contains(built.Nothing, "a-user") {
			t.Errorf("%s: the flow says %q, want the reason that nothing is due", name, built.Nothing)
		}
	}
}

// Scenario: A Task that a session filed (spec active-tasks), when the repository is written with other letters.
func TestTheRepositoryIsComparedWithoutRegardToCase(t *testing.T) {
	for name, flow := range threeFlows {
		f := &fakeGitHub{author: "a-user", filed: "2026-12-30T10:00:00Z"}
		// GitHub answers for a repository whatever the case of its name.
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.URL.Path = strings.Replace(r.URL.Path, "/tunnel49/Loom/", "/tunnel49/loom/", 1)
			f.ServeHTTP(w, r)
		}))
		t.Cleanup(server.Close)
		env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
		a := activities(server)
		a.Config = settings(t, defaultSetting)
		a.Grafana = f.grafana.settings()
		a.Register(env)
		env.ExecuteWorkflow(flow, build.Change{Repository: "Loom", Issue: 41})
		refused(t, name, f, env.GetWorkflowError(), "`a-user`", "Story")
	}
}
