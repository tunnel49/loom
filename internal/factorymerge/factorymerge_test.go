package factorymerge_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/loom/internal/factorymerge"
	"github.com/tunnel49/loom/internal/finalize"
)

const (
	jobToken, appToken = "the-job's-token", "the-app's-token"
	repo               = "tunnel49/loom-e2e"
	pushed, mainNow    = "c0ffee", "ba5e" // finalize's commit, and the latest on main that it sits on
	loomCommit         = "10033"          // the commit of loom that the sandbox run ran
)

type object = map[string]any

// gitHub is a stand-in for GitHub. As newGitHub makes it, sandbox run 123 opened pull request 8 for issue 7
// in repo, and every condition for merging it holds. A test changes the one thing it is about.
type gitHub struct {
	url       string
	run       object // sandbox run 123
	onMain    bool   // whether loomCommit is on loom's main
	handedOn  *finalize.HandedOn
	pull      object
	commit    object
	files     []object
	mainNow   string
	ci        []object // the runs of ci.yaml on the commit, the newest first
	beforePut func()
	refusal   string   // why GitHub refuses the merge; empty: it merges
	merged    []object // what was asked for in each merge

	queue       bool     // whether main has a merge queue
	rulesError  string   // when set, GitHub doesn't say which rules hold
	onMainList  []string // the commits on main other than the latest, which the queue accepts as parents
	queued      []object // what was asked for in each request to the queue
	answers     []object // what GitHub says to the request, then to each ask after it; the last one repeats
	asked       int      // how many times GitHub was asked after the request
	refuseAsync string   // why GitHub refuses the request to the queue
}

func newGitHub(t *testing.T) *gitHub {
	t.Helper()
	g := &gitHub{
		run: object{"path": ".github/workflows/sandbox.yaml", "event": "workflow_dispatch", "head_sha": loomCommit,
			"status": "completed", "conclusion": "success", "html_url": "https://github.com/tunnel49/loom/actions/runs/123"},
		onMain:   true,
		handedOn: &finalize.HandedOn{Repository: repo, Number: 8, Commit: pushed, Step: "implement", Issue: "7"},
		pull: object{"state": "open", "merged": false, "changed_files": 2, "html_url": "https://github.com/" + repo + "/pull/8",
			"title": "feat: count words", "body": "Closes " + repo + "#7",
			"user": object{"login": "tunnel49-loom-finalize[bot]"}, "base": object{"ref": "main"}, "head": object{"sha": pushed}},
		commit:  object{"commit": object{"message": "feat: count words"}, "parents": []object{{"sha": mainNow}}},
		files:   []object{{"filename": "cmd/tally/main.go"}, {"filename": "internal/tally/tally.go"}},
		mainNow: mainNow,
		ci:      []object{{"status": "completed", "conclusion": "success", "html_url": "https://github.com/" + repo + "/actions/runs/5"}},
	}
	mux := http.NewServeMux()
	answer := func(pattern string, value func(r *http.Request) any) {
		mux.HandleFunc("GET "+pattern, func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+jobToken {
				t.Errorf("%s was read with another token than the job's", r.URL)
			}
			json.NewEncoder(w).Encode(value(r))
		})
	}
	answer("/repos/tunnel49/loom/actions/runs/123", func(*http.Request) any { return g.run })
	answer("/repos/tunnel49/loom/compare/{range}", func(r *http.Request) any {
		if r.PathValue("range") == loomCommit+"...main" && g.onMain {
			return object{"status": "ahead"}
		}
		return object{"status": "diverged"}
	})
	answer("/repos/tunnel49/loom/actions/runs/123/artifacts", func(r *http.Request) any {
		if r.URL.Query().Get("name") != "pull-request" || g.handedOn == nil {
			return object{"artifacts": []object{}}
		}
		return object{"artifacts": []object{{"id": 77}}}
	})
	mux.HandleFunc("GET /repos/tunnel49/loom/actions/artifacts/77/zip", func(w http.ResponseWriter, _ *http.Request) {
		z := zip.NewWriter(w)
		f, err := z.Create("pull-request.json")
		if err != nil {
			t.Error(err)
		}
		json.NewEncoder(f).Encode(g.handedOn)
		z.Close()
	})
	answer("/repos/"+repo+"/pulls/8", func(*http.Request) any { return g.pull })
	answer("/repos/"+repo+"/git/ref/heads/main", func(*http.Request) any { return object{"object": object{"sha": g.mainNow}} })
	answer("/repos/"+repo+"/commits/"+pushed, func(r *http.Request) any {
		// GitHub gives the files in pages.
		size, _ := strconv.Atoi(r.URL.Query().Get("per_page"))
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		from := min((page-1)*size, len(g.files))
		return object{"commit": g.commit["commit"], "parents": g.commit["parents"], "files": g.files[from:min(from+size, len(g.files))]}
	})
	answer("/repos/"+repo+"/actions/workflows/ci.yaml/runs", func(r *http.Request) any {
		if q := r.URL.Query(); q.Get("head_sha") != pushed || q.Get("event") != "pull_request" {
			return object{"workflow_runs": []object{}}
		}
		return object{"workflow_runs": g.ci}
	})
	mux.HandleFunc("GET /repos/"+repo+"/rules/branches/main", func(w http.ResponseWriter, r *http.Request) {
		if g.rulesError != "" {
			w.WriteHeader(http.StatusForbidden)
			json.NewEncoder(w).Encode(object{"message": g.rulesError})
			return
		}
		rules := []object{{"type": "deletion"}}
		if g.queue {
			rules = append(rules, object{"type": "merge_queue"})
		}
		json.NewEncoder(w).Encode(rules)
	})
	answer("/repos/"+repo+"/compare/{range}", func(r *http.Request) any {
		for _, c := range g.onMainList {
			if r.PathValue("range") == c+"...main" {
				return object{"status": "ahead"}
			}
		}
		return object{"status": "diverged"}
	})
	mux.HandleFunc("PUT /repos/"+repo+"/pulls/8/merge-async", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+appToken {
			t.Error("the queue was asked with another token than the App's")
		}
		var asked object
		if err := json.NewDecoder(r.Body).Decode(&asked); err != nil {
			t.Error(err)
		}
		g.queued = append(g.queued, asked)
		if g.refuseAsync != "" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			json.NewEncoder(w).Encode(object{"message": g.refuseAsync})
			return
		}
		a := g.answers[0]
		if a["status"] == "pending" {
			w.WriteHeader(http.StatusAccepted)
		}
		json.NewEncoder(w).Encode(a)
	})
	mux.HandleFunc("GET /repos/"+repo+"/pulls/8/merge-async/{uuid}", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+appToken || r.PathValue("uuid") != "u-1" {
			t.Errorf("asked for %s with %q", r.URL, r.Header.Get("Authorization"))
		}
		g.asked++
		json.NewEncoder(w).Encode(g.answers[min(g.asked, len(g.answers)-1)])
	})
	mux.HandleFunc("PUT /repos/"+repo+"/pulls/8/merge", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+appToken {
			t.Error("the merge was asked for with another token than the App's")
		}
		if g.beforePut != nil {
			g.beforePut()
		}
		var asked object
		if err := json.NewDecoder(r.Body).Decode(&asked); err != nil {
			t.Error(err)
		}
		if head := g.pull["head"].(object)["sha"]; asked["sha"] != head {
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(object{"message": "Head branch was modified. Review and try the merge again."})
			return
		}
		if g.queue {
			t.Error("merged directly, with a merge queue")
		}
		if g.refusal != "" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			json.NewEncoder(w).Encode(object{"message": g.refusal})
			return
		}
		g.merged = append(g.merged, asked)
		g.pull["state"], g.pull["merged"] = "closed", true
		json.NewEncoder(w).Encode(object{"merged": true})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	g.url = srv.URL
	return g
}

const (
	listed     = "repositories: [tunnel49/loom-e2e]\n"
	definition = "instructions: Build it.\npolicy:\n  allow: [\"/cmd/\", \"/internal/\"]\n"
)

// outcome is what the workflow left behind.
type outcome struct {
	code     int
	signedIn string // the repository the App was signed in to; empty: it wasn't
	log      string
}

// start runs the workflow on sandbox run 123: the check with the job's token, then, for the repository it
// names, the merge with the App's. Loom's main holds the list and the definition of step implement.
func (g *gitHub) start(t *testing.T, list, definition string) outcome {
	t.Helper()
	loom, temp := t.TempDir(), t.TempDir()
	proposeStep, err := os.ReadFile("../../config/sandbox/propose.yaml")
	if err != nil {
		t.Fatal(err)
	}
	recordStep, err := os.ReadFile("../../config/sandbox/record.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"factory-repositories.yaml": list, "sandbox/implement.yaml": definition, "sandbox/propose.yaml": string(proposeStep), "sandbox/record.yaml": string(recordStep)} {
		path := filepath.Join(loom, "config", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{
		"SANDBOX_RUN": "123", "GH_TOKEN": jobToken, "GITHUB_API_URL": g.url, "GITHUB_REPOSITORY": "tunnel49/loom",
		"GITHUB_OUTPUT": filepath.Join(temp, "output"), "MERGE_FILE": filepath.Join(temp, "merge.json"),
	}
	getenv := func(name string) string { return env[name] }
	var log bytes.Buffer
	o := outcome{code: factorymerge.Check(loom, getenv, &log)}
	output, _ := os.ReadFile(env["GITHUB_OUTPUT"]) // none: nothing to merge
	if name, ok := strings.CutPrefix(strings.TrimSpace(string(output)), "repository="); ok {
		o.signedIn = name
		env["GH_TOKEN"] = appToken
		o.code = factorymerge.Merge(getenv, &log)
	}
	o.log = strings.NewReplacer("%25", "%", "%0A", "\n").Replace(log.String())
	return o
}

// Scenario: Every condition holds (spec factory-merge).
func TestEveryConditionHolds(t *testing.T) {
	g := newGitHub(t)
	o := g.start(t, listed, definition)
	if o.code != 0 || len(g.merged) != 1 {
		t.Fatalf("exit code %d, %d merges:\n%s", o.code, len(g.merged), o.log)
	}
	if g.merged[0]["merge_method"] != "squash" || g.merged[0]["sha"] != pushed {
		t.Errorf("asked for the merge %v, want a squash of %s", g.merged[0], pushed)
	}
	if o.signedIn != "loom-e2e" {
		t.Errorf("the App was signed in to %q, want loom-e2e", o.signedIn)
	}
	if !strings.HasPrefix(o.log, "::notice::") || !strings.Contains(o.log, "https://github.com/"+repo+"/pull/8") {
		t.Errorf("run page = %q, want a link to the pull request", o.log)
	}
}

// Scenario: A run of the propose step (spec factory-merge): every other condition holds, in a repository on the
// list and in one that isn't.
func TestProposalWaitsForAPerson(t *testing.T) {
	for name, list := range map[string]string{"a factory repository": listed, "another repository": "repositories: []\n"} {
		t.Run(name, func(t *testing.T) {
			g := newGitHub(t)
			g.handedOn.Step = "propose"
			g.files = []object{{"filename": "openspec/changes/count-words/proposal.md"}}
			g.pull["changed_files"] = 1
			o := g.start(t, list, definition)
			if o.code == 0 || len(g.merged) != 0 || o.signedIn != "" {
				t.Errorf("exit code %d, %d merges, signed in to %q; want a failure and no merge", o.code, len(g.merged), o.signedIn)
			}
			if want := "a person has to approve a proposal"; !strings.HasPrefix(o.log, "::error::Not merged: ") || !strings.Contains(o.log, want) {
				t.Errorf("run page = %q, want it to say %q", o.log, want)
			}
		})
	}
	// The contrast: the same pull request of the step implement is merged.
	g := newGitHub(t)
	g.files = []object{{"filename": "internal/tally/tally.go"}}
	g.pull["changed_files"] = 1
	if o := g.start(t, listed, definition); o.code != 0 || len(g.merged) != 1 {
		t.Errorf("exit code %d, %d merges:\n%s", o.code, len(g.merged), o.log)
	}
}

// Scenario: A run of the record step (spec factory-merge): every other condition holds, in a repository on the list and
// in one that isn't.
func TestDecisionRecordWaitsForAPerson(t *testing.T) {
	for name, list := range map[string]string{"a factory repository": listed, "another repository": "repositories: []\n"} {
		t.Run(name, func(t *testing.T) {
			g := newGitHub(t)
			g.handedOn.Step = "record"
			g.files = []object{{"filename": "docs/decisions/0002-counts/adr.md"}}
			g.pull["changed_files"] = 1
			o := g.start(t, list, definition)
			if o.code == 0 || len(g.merged) != 0 || o.signedIn != "" {
				t.Errorf("exit code %d, %d merges, signed in to %q; want a failure and no merge", o.code, len(g.merged), o.signedIn)
			}
			if want := "a person has to approve a decision"; !strings.HasPrefix(o.log, "::error::Not merged: ") || !strings.Contains(o.log, want) {
				t.Errorf("run page = %q, want it to say %q", o.log, want)
			}
		})
	}
}

// Scenario: An edited description (spec factory-merge), for a commit whose message holds the result of its tests after the title.
func TestTitleIsTheFirstLineOfTheMessage(t *testing.T) {
	g := newGitHub(t)
	g.commit["commit"] = object{"message": "feat: count words\n\nThe Go tests that the factory ran when the agent said that it was done:\nTests-Tree: 0123456789abcdef0123456789abcdef01234567\nTests-Archived: no\nTests-Folder: . passed\n"}
	if o := g.start(t, listed, definition); o.code != 0 {
		t.Fatalf("exit code %d:\n%s", o.code, o.log)
	}
	if got := g.merged[0]["commit_title"]; got != "feat: count words (#8)" {
		t.Errorf("title on main = %q", got)
	}
}

// Scenario: An edited description (spec factory-merge).
func TestEditedDescription(t *testing.T) {
	g := newGitHub(t)
	g.pull["title"], g.pull["body"] = "feat: something else", "Closes "+repo+"#99"
	if o := g.start(t, listed, definition); o.code != 0 {
		t.Fatalf("exit code %d:\n%s", o.code, o.log)
	}
	if got := g.merged[0]["commit_title"]; got != "feat: count words (#8)" {
		t.Errorf("title on main = %q", got)
	}
	want := "An agent made this change: https://github.com/tunnel49/loom/actions/runs/123\n\nCloses tunnel49/loom-e2e#7\n"
	if got := g.merged[0]["commit_message"]; got != want {
		t.Errorf("text on main = %q, want %q", got, want)
	}
}

// Scenario: Started twice for the same run (spec factory-merge).
func TestStartedTwice(t *testing.T) {
	g := newGitHub(t)
	g.start(t, listed, definition)
	g.mainNow = "5ca1e" // the merge moved it
	o := g.start(t, listed, definition)
	if o.code != 0 || o.signedIn != "" || len(g.merged) != 1 || !strings.Contains(o.log, "is merged") {
		t.Errorf("exit code %d, signed in to %q, %d merges; want a pass that merges nothing more:\n%s", o.code, o.signedIn, len(g.merged), o.log)
	}
}

// Scenarios: Someone pushes during the check, GitHub refuses the merge (spec factory-merge).
func TestGitHubRefusesTheMerge(t *testing.T) {
	for name, c := range map[string]struct {
		change func(g *gitHub)
		says   string
	}{
		"someone pushes during the check": {func(g *gitHub) {
			g.beforePut = func() { g.pull["head"] = object{"sha": "f00d"} }
		}, "Head branch was modified"},
		"another required check is red": {func(g *gitHub) {
			g.refusal = `Required status check "pr-title / pr-title" is failing.`
		}, `Required status check "pr-title / pr-title" is failing.`},
	} {
		t.Run(name, func(t *testing.T) {
			g := newGitHub(t)
			c.change(g)
			o := g.start(t, listed, definition)
			if o.code == 0 || len(g.merged) > 0 || !strings.HasPrefix(o.log, "::error::") || !strings.Contains(o.log, c.says) {
				t.Errorf("exit code %d, %d merges; want a failure that says %q:\n%s", o.code, len(g.merged), c.says, o.log)
			}
		})
	}
}

// The scenarios of the spec factory-merge in which one condition doesn't hold, by name, some with more
// than one case. Each also shows "A refused merge": the App isn't signed in to.
func TestOneConditionDoesNotHold(t *testing.T) {
	const ciRun = "https://github.com/" + repo + "/actions/runs/5"
	red := object{"status": "completed", "conclusion": "failure", "html_url": ciRun}
	green := object{"status": "completed", "conclusion": "success", "html_url": "https://github.com/" + repo + "/actions/runs/4"}
	for name, c := range map[string]struct {
		change     func(g *gitHub)
		list       string // when it isn't listed
		definition string // when it isn't definition
		says       []string
	}{
		"A repository that isn't on the list": {list: "repositories: [tunnel49/other]\n", says: []string{repo, "isn't on the list"}},
		"A repository that isn't on the list, which is empty": {list: "repositories: []\n",
			says: []string{repo, "isn't on the list"}},

		"A run of another workflow": {change: func(g *gitHub) { g.run["path"] = ".github/workflows/ci.yaml" },
			says: []string{"isn't a sandbox run on loom's main"}},
		"A run of another workflow: sandbox.yaml of another branch": {change: func(g *gitHub) { g.onMain = false },
			says: []string{"isn't a sandbox run on loom's main"}},
		"A run of another workflow: a run that a push started": {change: func(g *gitHub) { g.run["event"] = "push" },
			says: []string{"wasn't started on request"}},
		"A run that failed or hasn't ended: failed": {change: func(g *gitHub) { g.run["conclusion"] = "failure" },
			says: []string{"runs/123", "failure"}},
		"A run that failed or hasn't ended: still going": {change: func(g *gitHub) { g.run["status"], g.run["conclusion"] = "in_progress", nil },
			says: []string{"runs/123", "in_progress"}},
		"A run that opened no pull request": {change: func(g *gitHub) { g.handedOn = nil }, says: []string{"handed on no pull request"}},

		"Someone pushed to the branch": {change: func(g *gitHub) { g.pull["head"] = object{"sha": "f00d"} }, says: []string{"f00d", pushed}},
		"Opened by someone else": {change: func(g *gitHub) { g.pull["user"] = object{"login": "t49-wren"} },
			says: []string{"opened by t49-wren"}},
		"Another branch than main": {change: func(g *gitHub) { g.pull["base"] = object{"ref": "backup/old"} }, says: []string{"backup/old"}},
		"A closed pull request":    {change: func(g *gitHub) { g.pull["state"] = "closed" }, says: []string{"is closed"}},

		"Main has moved": {change: func(g *gitHub) { g.mainNow = "5ca1e" }, says: []string{"main has moved", mainNow, "5ca1e"}},
		"A commit on top of one that isn't on main": {change: func(g *gitHub) { g.commit["parents"] = []object{{"sha": "bad"}} },
			says: []string{"sits on bad", mainNow}},
		"A commit with two parents": {change: func(g *gitHub) { g.commit["parents"] = []object{{"sha": mainNow}, {"sha": "bad"}} },
			says: []string{"2 parents"}},

		"A file outside the step's policy": {change: func(g *gitHub) { g.files[1] = object{"filename": "go.mod"} },
			says: []string{`"go.mod"`, "step implement"}},
		"A file outside the step's policy: renamed from there": {change: func(g *gitHub) {
			g.files[1] = object{"filename": "internal/go.mod", "previous_filename": "go.mod"}
		}, says: []string{`"go.mod"`}},
		"A file outside the step's policy: far down the list": {change: func(g *gitHub) {
			for len(g.files) < 249 {
				g.files = append(g.files, object{"filename": "internal/x" + strconv.Itoa(len(g.files))})
			}
			g.files = append(g.files, object{"filename": "go.mod"})
			g.pull["changed_files"] = 250
		}, says: []string{`"go.mod"`}},
		"A file under .github": {change: func(g *gitHub) { g.files[1] = object{"filename": ".github/CODEOWNERS"} },
			definition: "instructions: Build it.\npolicy:\n  allow: [\"/cmd/\", \"/.github/\"]\n",
			says:       []string{`".github/CODEOWNERS"`, "a person has to approve"}},
		"More files than GitHub lists": {change: func(g *gitHub) { g.pull["changed_files"] = 3001 },
			says: []string{"2 of the 3001 files", "too large to check"}},

		"A red ci":                    {change: func(g *gitHub) { g.ci = []object{red} }, says: []string{"failure", ciRun}},
		"A red ci: after a green one": {change: func(g *gitHub) { g.ci = []object{red, green} }, says: []string{"failure", ciRun}},
		"ci hasn't ended": {change: func(g *gitHub) {
			g.ci = []object{{"status": "in_progress", "conclusion": nil, "html_url": ciRun}}
		}, says: []string{"in_progress", ciRun}},
		// Another workflow's check named ci is no run of ci.yaml, so it isn't here at all.
		"ci hasn't ended: it never ran": {change: func(g *gitHub) { g.ci = nil }, says: []string{"ci.yaml hasn't run"}},
	} {
		t.Run(name, func(t *testing.T) {
			g := newGitHub(t)
			if c.change != nil {
				c.change(g)
			}
			list, def := listed, definition
			if c.list != "" {
				list = c.list
			}
			if c.definition != "" {
				def = c.definition
			}
			o := g.start(t, list, def)
			if o.code == 0 || o.signedIn != "" || len(g.merged) > 0 {
				t.Fatalf("exit code %d, App signed in to %q, %d merges; want a refusal:\n%s", o.code, o.signedIn, len(g.merged), o.log)
			}
			for _, says := range c.says {
				if !strings.HasPrefix(o.log, "::error::Not merged: ") || !strings.Contains(o.log, says) {
					t.Errorf("the run page doesn't say %q:\n%s", says, o.log)
				}
			}
		})
	}
}

func pending() object { return object{"status": "pending", "details": object{"uuid": "u-1"}} }
func status(s string) object {
	return object{"status": s, "details": object{"uuid": "u-1"}}
}

func withQueue(t *testing.T) *gitHub {
	t.Helper()
	g := newGitHub(t)
	g.queue = true
	g.onMainList = []string{mainNow}
	t.Cleanup(factorymerge.SetWaits(time.Millisecond, 50*time.Millisecond))
	return g
}

// noMerge checks that the run neither merged directly nor ran into the queue's request.
func (g *gitHub) noMerge(t *testing.T, o outcome, says ...string) {
	t.Helper()
	if o.code == 0 || o.signedIn != "" || len(g.merged) > 0 || len(g.queued) > 0 {
		t.Fatalf("exit code %d, signed in to %q, %d merges, %d queue requests; want a refusal:\n%s", o.code, o.signedIn, len(g.merged), len(g.queued), o.log)
	}
	for _, s := range says {
		if !strings.HasPrefix(o.log, "::error::Not merged: ") || !strings.Contains(o.log, s) {
			t.Errorf("the run page doesn't say %q:\n%s", s, o.log)
		}
	}
}

// Scenario: Put in the queue (spec factory-merge): the request names the commit, the queue and the skipped
// approval, with no title or text; the pending answer is asked for until GitHub says enqueued.
func TestPutInTheQueue(t *testing.T) {
	g := withQueue(t)
	g.answers = []object{pending(), pending(), status("enqueued")}
	g.pull["title"], g.pull["body"] = "feat: something else", "Closes "+repo+"#99"
	o := g.start(t, listed, definition)
	if o.code != 0 || len(g.queued) != 1 || len(g.merged) != 0 {
		t.Fatalf("exit code %d, %d queue requests, %d direct merges:\n%s", o.code, len(g.queued), len(g.merged), o.log)
	}
	want := object{"sha": pushed, "merge_action": "merge_queue", "bypass_rules": true}
	if len(g.queued[0]) != len(want) || g.queued[0]["sha"] != pushed || g.queued[0]["merge_action"] != "merge_queue" || g.queued[0]["bypass_rules"] != true {
		t.Errorf("asked for %v, want %v", g.queued[0], want)
	}
	if o.signedIn != "loom-e2e" || g.asked != 2 {
		t.Errorf("signed in to %q, asked %d times after the request", o.signedIn, g.asked)
	}
	if !strings.HasPrefix(o.log, "::notice::") || !strings.Contains(o.log, "https://github.com/"+repo+"/pull/8") ||
		!strings.Contains(o.log, "In the merge queue") || strings.Contains(o.log, "Merged:") {
		t.Errorf("run page = %q, want a link and that it is in the queue, not merged", o.log)
	}
}

// Scenario: Already in the queue (spec factory-merge): GitHub answers 200 at once, and when it merged already.
func TestAlreadyInTheQueue(t *testing.T) {
	for s, says := range map[string]string{"enqueued": "In the merge queue, not merged yet: ", "merged": "Merged: "} {
		t.Run(s, func(t *testing.T) {
			g := withQueue(t)
			g.answers = []object{status(s)}
			o := g.start(t, listed, definition)
			if o.code != 0 || len(g.merged) != 0 || g.asked != 0 || !strings.HasPrefix(o.log, "::notice::"+says) {
				t.Errorf("exit code %d, %d direct merges, asked %d times:\n%s", o.code, len(g.merged), g.asked, o.log)
			}
		})
	}
}

// Scenario: GitHub doesn't take it into the queue (spec factory-merge): it refuses, or takes it and fails.
func TestGitHubDoesNotQueue(t *testing.T) {
	for name, c := range map[string]struct {
		change func(g *gitHub)
		says   string
	}{
		"refuses": {func(g *gitHub) { g.refuseAsync = "Pull request is not mergeable" }, "Pull request is not mergeable"},
		"fails after taking it": {func(g *gitHub) {
			g.answers = []object{pending(), {"status": "failed", "details": object{"uuid": "u-1", "message": "Required status check is failing."}}}
		}, "Required status check is failing."},
	} {
		t.Run(name, func(t *testing.T) {
			g := withQueue(t)
			c.change(g)
			o := g.start(t, listed, definition)
			if o.code == 0 || len(g.merged) != 0 || !strings.HasPrefix(o.log, "::error::") || !strings.Contains(o.log, c.says) {
				t.Errorf("exit code %d; want a failure that says %q:\n%s", o.code, c.says, o.log)
			}
		})
	}
}

// Scenario: No answer (spec factory-merge): the waits are shortened, so that the test doesn't take 5 minutes.
func TestNoAnswerFromTheQueue(t *testing.T) {
	g := withQueue(t)
	g.answers = []object{pending()}
	o := g.start(t, listed, definition)
	if o.code == 0 || g.asked == 0 || !strings.HasPrefix(o.log, "::error::") || !strings.Contains(o.log, "may still get in the queue") {
		t.Errorf("exit code %d, asked %d times; want a failure that says it may still get in:\n%s", o.code, g.asked, o.log)
	}
}

// Scenario: The rules can't be read (spec factory-merge)
func TestRulesCannotBeRead(t *testing.T) {
	g := withQueue(t)
	g.answers = []object{status("enqueued")}
	g.rulesError = "Resource not accessible by integration"
	g.noMerge(t, g.start(t, listed, definition), "Resource not accessible by integration")
}

// Scenario: Main has moved, and has a queue (spec factory-merge)
func TestMainHasMovedWithAQueue(t *testing.T) {
	g := withQueue(t)
	g.answers = []object{status("enqueued")}
	g.mainNow = "5ca1e" // the commit still sits on a commit of main
	o := g.start(t, listed, definition)
	if o.code != 0 || len(g.queued) != 1 {
		t.Errorf("exit code %d, %d queue requests; want it in the queue:\n%s", o.code, len(g.queued), o.log)
	}
}

// Scenario: A commit on top of one that isn't on main (spec factory-merge), with a queue.
func TestCommitNotOnMainWithAQueue(t *testing.T) {
	g := withQueue(t)
	g.answers = []object{status("enqueued")}
	g.commit["parents"] = []object{{"sha": "bad"}}
	g.noMerge(t, g.start(t, listed, definition), "sits on bad", "isn't on main")
}

// Scenario: A commit with two parents (spec factory-merge), with a queue too.
func TestTwoParentsWithAQueue(t *testing.T) {
	g := withQueue(t)
	g.answers = []object{status("enqueued")}
	g.commit["parents"] = []object{{"sha": mainNow}, {"sha": "bad"}}
	g.noMerge(t, g.start(t, listed, definition), "2 parents")
}
