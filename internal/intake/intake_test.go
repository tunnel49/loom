package intake_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/intake"
)

type object = map[string]any

type item struct {
	id       string
	archived bool
	status   string
}

// gitHub is a stand-in for GitHub's API, with a project that has both Status options.
type gitHub struct {
	topicRepos []string
	pulls      map[string][]object // by repository
	items      map[string]*item    // on the project, by node_id
	options    []object
	closed     bool
	noProject  bool
	refuseAdd  map[string]string // node_id to message
	refuseSet  map[string]string // item id to message
	refuseList map[string]string // repository to message
	adds       map[string]int    // how often each node_id was added
	set        []string          // "item=status" for each Status set
	listed     []string
	nodeOfItem map[string]string
}

func newGitHub() *gitHub {
	return &gitHub{
		pulls:      map[string][]object{},
		items:      map[string]*item{},
		refuseAdd:  map[string]string{},
		refuseSet:  map[string]string{},
		refuseList: map[string]string{},
		adds:       map[string]int{},
		nodeOfItem: map[string]string{},
		options:    []object{{"id": "o1", "name": "Todo"}, {"id": "o2", "name": "In progress"}, {"id": "o3", "name": "In review"}},
	}
}

func (g *gitHub) pull(repo string, number int, draft bool) string {
	node := fmt.Sprintf("PR_%s_%d", repo, number)
	g.pulls[repo] = append(g.pulls[repo], object{"number": number, "node_id": node, "draft": draft})
	return node
}

func (g *gitHub) refuse(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(object{"message": msg})
}

func (g *gitHub) serve(t *testing.T) func(string) string {
	mux := http.NewServeMux()
	mux.HandleFunc("/search/repositories", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("q") != "org:acme topic:loom" {
			t.Errorf("search: %q", r.URL.RawQuery)
		}
		items := []object{}
		for _, n := range g.topicRepos {
			items = append(items, object{"name": n})
		}
		json.NewEncoder(w).Encode(object{"items": items})
	})
	mux.HandleFunc("/repos/acme/", func(w http.ResponseWriter, r *http.Request) {
		repo := strings.Split(r.URL.Path, "/")[3]
		g.listed = append(g.listed, repo)
		if msg := g.refuseList[repo]; msg != "" {
			g.refuse(w, 403, msg)
			return
		}
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		all := g.pulls[repo]
		from, to := min((page-1)*100, len(all)), min(page*100, len(all))
		out := append([]object{}, all[from:to]...)
		json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("/graphql", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Query     string
			Variables map[string]any
		}
		json.NewDecoder(r.Body).Decode(&req)
		v := req.Variables
		answer := func(data object) { json.NewEncoder(w).Encode(object{"data": data}) }
		fail := func(msg string) { json.NewEncoder(w).Encode(object{"errors": []object{{"message": msg}}}) }
		switch {
		case strings.HasPrefix(req.Query, "query"):
			var p any
			if !g.noProject {
				p = object{"id": "P1", "closed": g.closed, "field": object{"id": "F1", "options": g.options}}
			}
			answer(object{"organization": object{"projectV2": p}})
		case strings.Contains(req.Query, "addProjectV2ItemById"):
			node := v["c"].(string)
			if msg := g.refuseAdd[node]; msg != "" {
				fail(msg)
				return
			}
			g.adds[node]++
			it := g.items[node]
			if it == nil {
				it = &item{id: "I_" + node}
				g.items[node] = it
				g.nodeOfItem[it.id] = node
			}
			var status any
			if it.status != "" {
				status = object{"name": it.status}
			}
			answer(object{"addProjectV2ItemById": object{"item": object{"id": it.id, "isArchived": it.archived, "fieldValueByName": status}}})
		case strings.Contains(req.Query, "updateProjectV2ItemFieldValue"):
			id := v["i"].(string)
			if msg := g.refuseSet[id]; msg != "" {
				fail(msg)
				return
			}
			it := g.items[g.nodeOfItem[id]]
			if it.archived {
				fail("item is archived")
				return
			}
			for _, o := range g.options {
				if o["id"] == v["o"] {
					it.status = o["name"].(string)
				}

			}
			g.set = append(g.set, id)
			answer(object{"updateProjectV2ItemFieldValue": object{"projectV2Item": object{"id": id}}})
		default:
			t.Errorf("unexpected query %q", req.Query)
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return func(k string) string {
		return map[string]string{"GH_TOKEN": "secret-token", "GITHUB_API_URL": srv.URL, "GITHUB_REPOSITORY_OWNER": "acme"}[k]
	}
}

func loomWith(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "config"), 0o755)
	cfg := `{"project": {"number": 2, "repositories_topic": "loom", "repositories": ["listed", "both"]}}`
	if err := os.WriteFile(filepath.Join(dir, "config", "planning.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func run(t *testing.T, g *gitHub) (int, string) {
	t.Helper()
	getenv := g.serve(t)
	var out bytes.Buffer
	code := intake.Main(loomWith(t), getenv, &out)
	if strings.Contains(out.String(), "secret-token") {
		t.Errorf("the log has the token")
	}
	return code, out.String()
}

func (g *gitHub) status(repo string, number int) string {
	if it := g.items[fmt.Sprintf("PR_%s_%d", repo, number)]; it != nil {
		return it.status
	}
	return "(not on the project)"
}

// Scenario: A pull request that isn't on the project (spec project-intake).
func TestPullRequestsAreAdded(t *testing.T) {
	g := newGitHub()
	g.topicRepos = []string{"topical", "both"}
	g.pull("topical", 4, false)
	g.pull("listed", 5, true)
	g.pull("both", 6, false) // has the topic and is listed
	code, log := run(t, g)
	if code != 0 {
		t.Fatalf("code %d: %s", code, log)
	}
	for node, n := range map[string]int{"PR_topical_4": 1, "PR_listed_5": 1, "PR_both_6": 1} {
		if g.adds[node] != n {
			t.Errorf("%s added %d times", node, g.adds[node])
		}
	}
	for _, want := range []string{"topical#4", "listed#5", "both#6"} {
		if !strings.Contains(log, want) {
			t.Errorf("log lacks %s: %s", want, log)
		}
	}
}

// Scenario: More pull requests than GitHub gives at once (spec project-intake).
func TestMoreThanOnePage(t *testing.T) {
	g := newGitHub()
	for i := 1; i <= 101; i++ {
		g.pull("listed", i, false)
	}
	if code, log := run(t, g); code != 0 {
		t.Fatalf("code %d: %s", code, log)
	}
	if len(g.items) != 101 {
		t.Errorf("%d on the project", len(g.items))
	}
}

// Scenario: A draft (spec project-intake).
func TestDraft(t *testing.T) {
	g := newGitHub()
	g.pull("listed", 1, true)
	run(t, g)
	if s := g.status("listed", 1); s != "In progress" {
		t.Errorf("Status %q", s)
	}
}

// Scenario: A pull request that has become ready (spec project-intake).
func TestBecameReady(t *testing.T) {
	g := newGitHub()
	node := g.pull("listed", 1, false)
	g.items[node] = &item{id: "I_" + node, status: "In progress"}
	g.nodeOfItem["I_"+node] = node
	if code, log := run(t, g); code != 0 {
		t.Fatalf("code %d: %s", code, log)
	}
	if s := g.status("listed", 1); s != "In review" {
		t.Errorf("Status %q", s)
	}
}

// Scenario: A Status that is right already (spec project-intake).
func TestStatusRight(t *testing.T) {
	g := newGitHub()
	node := g.pull("listed", 1, false)
	g.items[node] = &item{id: "I_" + node, status: "In review"}
	g.nodeOfItem["I_"+node] = node
	if code, log := run(t, g); code != 0 || len(g.set) != 0 {
		t.Errorf("code %d, set %v: %s", code, g.set, log)
	}
}

// Scenario: An archived pull request (spec project-intake).
func TestArchived(t *testing.T) {
	g := newGitHub()
	node := g.pull("listed", 1, false)
	g.items[node] = &item{id: "I_" + node, archived: true, status: "In progress"}
	g.nodeOfItem["I_"+node] = node
	if code, log := run(t, g); code != 0 || len(g.set) != 0 {
		t.Errorf("code %d, set %v: %s", code, g.set, log)
	}
}

// Scenario: GitHub refuses one pull request (spec project-intake), when it is added and when its Status is set.
func TestRefusedPullRequest(t *testing.T) {
	for _, when := range []string{"add", "set"} {
		t.Run(when, func(t *testing.T) {
			g := newGitHub()
			bad := g.pull("listed", 1, false)
			g.pull("listed", 2, true)
			if when == "add" {
				g.refuseAdd[bad] = "no way"
			} else {
				g.refuseSet["I_"+bad] = "no way"
			}
			code, log := run(t, g)
			if code == 0 || !strings.Contains(log, "no way") || !strings.Contains(log, "listed#1") {
				t.Errorf("code %d: %s", code, log)
			}
			if s := g.status("listed", 2); s != "In progress" {
				t.Errorf("the other has Status %q", s)
			}
		})
	}
}

// Scenario: GitHub refuses one repository (spec project-intake).
func TestRefusedRepository(t *testing.T) {
	g := newGitHub()
	g.refuseList["listed"] = "no listing"
	g.pull("both", 3, false)
	code, log := run(t, g)
	if code == 0 || !strings.Contains(log, "no listing") || !strings.Contains(log, "listed") {
		t.Errorf("code %d: %s", code, log)
	}
	if s := g.status("both", 3); s != "In review" {
		t.Errorf("the other has Status %q", s)
	}
}

// Scenario: A Status option is missing (spec project-intake), for each of the two.
func TestOptionMissing(t *testing.T) {
	for _, missing := range []string{"In progress", "In review"} {
		t.Run(missing, func(t *testing.T) {
			g := newGitHub()
			g.options = nil
			for _, o := range []object{{"id": "o2", "name": "In progress"}, {"id": "o3", "name": "In review"}} {
				if o["name"] != missing {
					g.options = append(g.options, o)
				}
			}
			g.pull("listed", 1, true)
			g.pull("listed", 2, false)
			code, log := run(t, g)
			if code == 0 || !strings.Contains(log, missing) || len(g.items) != 0 || len(g.listed) != 0 {
				t.Errorf("code %d, items %d: %s", code, len(g.items), log)
			}
		})
	}
}

// Scenario: No open project (spec project-intake), for one that is closed and one that isn't there.
func TestNoOpenProject(t *testing.T) {
	for name, set := range map[string]func(*gitHub){
		"closed":  func(g *gitHub) { g.closed = true },
		"missing": func(g *gitHub) { g.noProject = true },
	} {
		t.Run(name, func(t *testing.T) {
			g := newGitHub()
			set(g)
			g.pull("listed", 1, false)
			code, log := run(t, g)
			if code == 0 || !strings.Contains(log, "2") || len(g.items) != 0 {
				t.Errorf("code %d, items %d: %s", code, len(g.items), log)
			}
		})
	}
}
