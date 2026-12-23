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
	for name, text := range map[string]string{"factory-repositories.yaml": list, "sandbox/implement.yaml": definition} {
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
