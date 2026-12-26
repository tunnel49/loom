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
	kind     string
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

	issues       []*issue // open or closed, on the project
	refuseIssues string   // message for listing the issues

	noKind      bool                // the project has no field PR kind
	kindOptions []string            // the options of the field
	files       map[string][]string // "repo#number" to the names of its files
	refuseFiles map[string]string   // "repo#number" to message
	setKinds    []string            // "node=kind" for each PR kind set
}

// issue is an issue on the project; closers is how many open pull requests close it.
type issue struct {
	node     string
	repo     string
	number   int
	closed   bool
	archived bool
	closers  int
}

func newGitHub() *gitHub {
	return &gitHub{
		pulls:       map[string][]object{},
		items:       map[string]*item{},
		refuseAdd:   map[string]string{},
		refuseSet:   map[string]string{},
		refuseList:  map[string]string{},
		adds:        map[string]int{},
		nodeOfItem:  map[string]string{},
		files:       map[string][]string{},
		refuseFiles: map[string]string{},
		kindOptions: []string{"Decision", "Design", "Code", "Other", "Recipe", "Rest"},
		options:     []object{{"id": "o1", "name": "Todo"}, {"id": "o2", "name": "In progress"}, {"id": "o3", "name": "In review"}, {"id": "o4", "name": "Backlog"}},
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
		if parts := strings.Split(r.URL.Path, "/"); len(parts) == 7 && parts[4] == "pulls" && parts[6] == "files" {
			key := repo + "#" + parts[5]
			if msg := g.refuseFiles[key]; msg != "" {
				g.refuse(w, 403, msg)
				return
			}
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			all := g.files[key]
			from, to := min((page-1)*100, len(all)), min(page*100, len(all))
			out := []object{}
			for _, f := range all[from:to] {
				out = append(out, object{"filename": f})
			}
			json.NewEncoder(w).Encode(out)
			return
		}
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
		case strings.Contains(req.Query, "items(first"):
			if g.refuseIssues != "" {
				fail(g.refuseIssues)
				return
			}
			// like GitHub: only open issues, not archived, 100 at a time
			var open []*issue
			for _, is := range g.issues {
				if !is.closed && !is.archived {
					open = append(open, is)
				}
			}
			from := 0
			if a, ok := v["after"].(string); ok {
				from, _ = strconv.Atoi(a)
			}
			to := min(from+100, len(open))
			nodes := []object{}
			for _, is := range open[from:to] {
				it := g.items[is.node]
				var status any
				if it.status != "" {
					status = object{"name": it.status}
				}
				nodes = append(nodes, object{"id": it.id, "fieldValueByName": status, "content": object{
					"number": is.number, "state": "OPEN", "repository": object{"name": is.repo},
					"closedByPullRequestsReferences": object{"totalCount": is.closers}}})
			}
			answer(object{"organization": object{"projectV2": object{"items": object{
				"pageInfo": object{"hasNextPage": to < len(open), "endCursor": strconv.Itoa(to)}, "nodes": nodes}}}})
		case strings.HasPrefix(req.Query, "query"):
			var p any
			if !g.noProject {
				p = object{"id": "P1", "closed": g.closed, "field": object{"id": "F1", "options": g.options}}
			}
			if p != nil && !g.noKind {
				var opts []object
				for _, n := range g.kindOptions {
					opts = append(opts, object{"id": "k_" + n, "name": n})
				}
				p.(object)["kind"] = object{"id": "F2", "options": opts}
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
			var kind any
			if it.kind != "" {
				kind = object{"name": it.kind}
			}
			answer(object{"addProjectV2ItemById": object{"item": object{"id": it.id, "isArchived": it.archived, "fieldValueByName": status, "kind": kind}}})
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
			if v["f"] == "F2" {
				name := strings.TrimPrefix(v["o"].(string), "k_")
				it.kind = name
				g.setKinds = append(g.setKinds, g.nodeOfItem[id]+"="+name)
				answer(object{"updateProjectV2ItemFieldValue": object{"projectV2Item": object{"id": id}}})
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

// loomKinds is the list of kinds of loom's own config/planning.json.
func loomKinds(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "config", "planning.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		PRKinds json.RawMessage `json:"pr_kinds"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil || len(cfg.PRKinds) == 0 {
		t.Fatalf("pr_kinds of config/planning.json: %v", err)
	}
	return string(cfg.PRKinds)
}

func loomWith(t *testing.T, kinds string) string {
	t.Helper()
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "config"), 0o755)
	cfg := `{"project": {"number": 2, "repositories_topic": "loom", "repositories": ["listed", "both"]}, "pr_kinds": ` + kinds + `}`
	if err := os.WriteFile(filepath.Join(dir, "config", "planning.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func run(t *testing.T, g *gitHub) (int, string) {
	t.Helper()
	return runKinds(t, g, loomKinds(t))
}

func runKinds(t *testing.T, g *gitHub, kinds string) (int, string) {
	t.Helper()
	getenv := g.serve(t)
	var out bytes.Buffer
	code := intake.Main(loomWith(t, kinds), getenv, &out)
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

func (g *gitHub) kind(repo string, number int) string {
	if it := g.items[fmt.Sprintf("PR_%s_%d", repo, number)]; it != nil {
		return it.kind
	}
	return "(not on the project)"
}

// pullWith adds an open pull request of "listed" that changes files.
func (g *gitHub) pullWith(number int, files ...string) {
	g.pull("listed", number, false)
	g.files[fmt.Sprintf("listed#%d", number)] = files
}

// Scenario: Another list of kinds (spec project-intake).
func TestAnotherListOfKinds(t *testing.T) {
	g := newGitHub()
	g.pullWith(1, "recipes/soup.yaml", "notes.txt")
	g.pullWith(2, "recipes/soup.txt")
	kinds := `[{"name": "Recipe", "files": ["/recipes/"], "except": ["*.txt"]}, {"name": "Rest"}]`
	if code, log := runKinds(t, g, kinds); code != 0 {
		t.Fatalf("code %d: %s", code, log)
	}
	if k1, k2 := g.kind("listed", 1), g.kind("listed", 2); k1 != "Recipe" || k2 != "Rest" {
		t.Errorf("kinds %q and %q", k1, k2)
	}
}

// Scenario: No kind for the rest (spec project-intake), for each of the two.
func TestNoKindForTheRest(t *testing.T) {
	for name, tc := range map[string]struct{ kinds, said string }{
		"the last has patterns": {`[{"name": "A", "files": ["/a/"]}, {"name": "B", "files": ["*"]}]`, "the last kind, B, has patterns"},
		"one before has none":   {`[{"name": "A"}, {"name": "B"}]`, "the kind A has no files"},
	} {
		t.Run(name, func(t *testing.T) {
			g := newGitHub()
			g.pullWith(1, "a/x.go")
			code, log := runKinds(t, g, tc.kinds)
			if code == 0 || !strings.Contains(log, tc.said) {
				t.Errorf("code %d: %s", code, log)
			}
			if len(g.items) != 0 || len(g.listed) != 0 {
				t.Errorf("%d items on the project, %d listings", len(g.items), len(g.listed))
			}
		})
	}
}

// Scenario: More files than GitHub gives at once (spec project-intake).
func TestMoreFilesThanOnePage(t *testing.T) {
	g := newGitHub()
	var files []string
	for i := 1; i <= 100; i++ {
		files = append(files, fmt.Sprintf("docs/%d.md", i))
	}
	g.pullWith(1, append(files, "main.go")...)
	if code, log := run(t, g); code != 0 {
		t.Fatalf("code %d: %s", code, log)
	}
	if k := g.kind("listed", 1); k != "Code" {
		t.Errorf("kind %q", k)
	}
}

// Scenario: A pull request that has changed its kind (spec project-intake).
func TestChangedItsKind(t *testing.T) {
	g := newGitHub()
	node := g.pull("listed", 1, false)
	g.files["listed#1"] = []string{"openspec/changes/x/proposal.md", "docs/decisions/README.md"}
	g.items[node] = &item{id: "I_" + node, status: "In review", kind: "Design"}
	g.nodeOfItem["I_"+node] = node
	code, log := run(t, g)
	if code != 0 || g.kind("listed", 1) != "Decision" || !strings.Contains(log, "listed#1 has the PR kind Decision") {
		t.Errorf("code %d, kind %q: %s", code, g.kind("listed", 1), log)
	}
}

// Scenario: A kind that is right already (spec project-intake).
func TestKindRight(t *testing.T) {
	g := newGitHub()
	node := g.pull("listed", 1, false)
	g.files["listed#1"] = []string{"main.go"}
	g.items[node] = &item{id: "I_" + node, status: "In review", kind: "Code"}
	g.nodeOfItem["I_"+node] = node
	if code, log := run(t, g); code != 0 || len(g.setKinds) != 0 {
		t.Errorf("code %d, set %v: %s", code, g.setKinds, log)
	}
}

// Scenario: The kind of an archived pull request (spec project-intake).
func TestKindOfArchived(t *testing.T) {
	g := newGitHub()
	node := g.pull("listed", 1, false)
	g.files["listed#1"] = []string{"main.go"}
	g.items[node] = &item{id: "I_" + node, archived: true, kind: "Design"}
	g.nodeOfItem["I_"+node] = node
	if code, log := run(t, g); code != 0 || len(g.setKinds) != 0 {
		t.Errorf("code %d, set %v: %s", code, g.setKinds, log)
	}
}

// The scenarios of "Our kinds are Decision, Design, Code and Other", with loom's own config/planning.json.
func TestLoomKinds(t *testing.T) {
	tests := []struct {
		scenario, want string
		files          []string
	}{
		{"A decision record", "Decision", []string{"docs/decisions/0040-count-words/adr.md", "openspec/changes/count-words/proposal.md"}},
		{"A proposed change", "Design", []string{"openspec/changes/count-words/proposal.md", "config/openspec/package.json"}},
		{"A spec changes without a change", "Design", []string{"openspec/specs/tally/spec.md", "internal/tally/tally.go"}},
		{"Code", "Code", []string{"internal/tally/tally.go", "docs/design.md", "openspec/changes/count-words/tasks.md"}},
		{"A change is archived", "Code", []string{
			"openspec/changes/archive/2026-12-24-count-words/proposal.md",
			"openspec/changes/archive/2026-12-24-count-words/tasks.md",
			"openspec/specs/tally/spec.md"}},
		{"Only documentation", "Other", []string{"README.md", "docs/design.md"}},
	}
	for _, tc := range tests {
		// Scenario: <tc.scenario> (spec project-intake).
		t.Run(tc.scenario, func(t *testing.T) {
			g := newGitHub()
			g.pullWith(1, tc.files...)
			if code, log := run(t, g); code != 0 {
				t.Fatalf("code %d: %s", code, log)
			}
			if k := g.kind("listed", 1); k != tc.want {
				t.Errorf("kind %q, want %s", k, tc.want)
			}
		})
	}
}

// Scenario: The project has no field for the kind (spec project-intake), without the field and without one option.
func TestNoFieldForTheKind(t *testing.T) {
	for name, tc := range map[string]struct {
		set  func(*gitHub)
		said string
	}{
		"no field":      {func(g *gitHub) { g.noKind = true }, "no field PR kind"},
		"no one option": {func(g *gitHub) { g.kindOptions = []string{"Decision", "Design", "Code"} }, "no option Other"},
	} {
		t.Run(name, func(t *testing.T) {
			g := newGitHub()
			tc.set(g)
			g.pullWith(1, "main.go")
			g.pull("listed", 2, true)
			code, log := run(t, g)
			if code == 0 || !strings.Contains(log, tc.said) {
				t.Errorf("code %d: %s", code, log)
			}
			if g.status("listed", 1) != "In review" || g.status("listed", 2) != "In progress" {
				t.Errorf("Status %q and %q", g.status("listed", 1), g.status("listed", 2))
			}
		})
	}
}

// Scenario: GitHub refuses the files of one pull request (spec project-intake).
func TestRefusedFiles(t *testing.T) {
	g := newGitHub()
	g.pullWith(1, "main.go")
	g.pullWith(2, "main.go")
	g.refuseFiles["listed#1"] = "no files for you"
	code, log := run(t, g)
	if code == 0 || !strings.Contains(log, "no files for you") || !strings.Contains(log, "listed#1") {
		t.Errorf("code %d: %s", code, log)
	}
	if g.status("listed", 1) != "In review" || g.status("listed", 2) != "In review" {
		t.Errorf("Status %q and %q", g.status("listed", 1), g.status("listed", 2))
	}
	if g.kind("listed", 2) != "Code" {
		t.Errorf("the other has kind %q", g.kind("listed", 2))
	}
}

// addIssue puts an issue on the project with a Status ("" for none), closed by closers open pull requests.
func (g *gitHub) addIssue(repo string, number int, status string, closers int) *issue {
	node := fmt.Sprintf("ISSUE_%s_%d", repo, number)
	is := &issue{node: node, repo: repo, number: number, closers: closers}
	g.items[node] = &item{id: "I_" + node, status: status}
	g.nodeOfItem["I_"+node] = node
	g.issues = append(g.issues, is)
	return is
}

func (g *gitHub) issueStatus(repo string, number int) string {
	return g.items[fmt.Sprintf("ISSUE_%s_%d", repo, number)].status
}

func (g *gitHub) wasSet(repo string, number int) bool {
	id := fmt.Sprintf("I_ISSUE_%s_%d", repo, number)
	for _, s := range g.set {
		if s == id {
			return true
		}
	}
	return false
}

// Scenario: A pull request that closes an issue (spec project-intake).
func TestPullRequestClosesIssues(t *testing.T) {
	g := newGitHub()
	g.pull("listed", 1, true)
	g.addIssue("listed", 10, "Backlog", 1)
	g.addIssue("listed", 11, "Todo", 1)
	code, log := run(t, g)
	if code != 0 {
		t.Fatalf("code %d: %s", code, log)
	}
	for _, n := range []int{10, 11} {
		if s := g.issueStatus("listed", n); s != "In progress" {
			t.Errorf("issue %d: %q", n, s)
		}
		if !strings.Contains(log, fmt.Sprintf("listed#%d has the Status In progress", n)) {
			t.Errorf("log lacks issue %d: %s", n, log)
		}
	}
}

// Scenario: A pull request that is ready (spec project-intake).
func TestReadyPullRequestKeepsIssueInProgress(t *testing.T) {
	g := newGitHub()
	g.pull("listed", 1, false)
	g.addIssue("listed", 10, "In review", 1)
	if code, log := run(t, g); code != 0 {
		t.Fatalf("code %d: %s", code, log)
	}
	if s := g.issueStatus("listed", 10); s != "In progress" {
		t.Errorf("issue: %q", s)
	}
	if s := g.status("listed", 1); s != "In review" {
		t.Errorf("pull request: %q", s)
	}
}

// Scenario: A pull request in another repository (spec project-intake).
func TestPullRequestInAnotherRepository(t *testing.T) {
	g := newGitHub()
	g.pull("both", 1, true)
	g.addIssue("listed", 10, "Backlog", 1)
	if code, log := run(t, g); code != 0 || g.issueStatus("listed", 10) != "In progress" {
		t.Errorf("code %d, status %q: %s", code, g.issueStatus("listed", 10), log)
	}
}

// Scenario: A pull request that only mentions an issue (spec project-intake).
func TestPullRequestOnlyMentions(t *testing.T) {
	g := newGitHub()
	g.pull("listed", 1, true)
	g.addIssue("listed", 10, "Backlog", 0)
	if code, log := run(t, g); code != 0 || g.wasSet("listed", 10) || g.issueStatus("listed", 10) != "Backlog" {
		t.Errorf("code %d: %s", code, log)
	}
}

// Scenario: An issue that is In progress already (spec project-intake).
func TestIssueInProgressAlready(t *testing.T) {
	g := newGitHub()
	g.pull("listed", 1, true)
	g.addIssue("listed", 10, "In progress", 1)
	if code, log := run(t, g); code != 0 || g.wasSet("listed", 10) {
		t.Errorf("code %d: %s", code, log)
	}
}

// Scenario: More issues than GitHub gives at once (spec project-intake).
func TestMoreIssuesThanOnePage(t *testing.T) {
	g := newGitHub()
	g.pull("listed", 1, true)
	for i := 1; i <= 100; i++ {
		g.addIssue("listed", i, "Backlog", 0)
	}
	g.addIssue("listed", 101, "Backlog", 1)
	if code, log := run(t, g); code != 0 || g.issueStatus("listed", 101) != "In progress" {
		t.Errorf("code %d, status %q: %s", code, g.issueStatus("listed", 101), log)
	}
}

// Scenario: The pull request was closed without a merge (spec project-intake).
func TestPullRequestClosedWithoutMerge(t *testing.T) {
	g := newGitHub()
	g.addIssue("listed", 10, "In progress", 0)
	code, log := run(t, g)
	if code != 0 || g.issueStatus("listed", 10) != "Backlog" || !strings.Contains(log, "listed#10 has the Status Backlog") {
		t.Errorf("code %d, status %q: %s", code, g.issueStatus("listed", 10), log)
	}
}

// Scenario: One of two pull requests was closed (spec project-intake).
func TestOneOfTwoPullRequestsClosed(t *testing.T) {
	g := newGitHub()
	g.pull("listed", 1, true)
	g.addIssue("listed", 10, "In progress", 1)
	if code, log := run(t, g); code != 0 || g.wasSet("listed", 10) {
		t.Errorf("code %d: %s", code, log)
	}
}

// Scenario: In review without a pull request (spec project-intake).
func TestInReviewWithoutPullRequest(t *testing.T) {
	g := newGitHub()
	g.addIssue("listed", 10, "In review", 0)
	if code, log := run(t, g); code != 0 || g.issueStatus("listed", 10) != "Backlog" {
		t.Errorf("code %d, status %q: %s", code, g.issueStatus("listed", 10), log)
	}
}

// Scenario: The pull request was merged (spec project-intake). The issue is closed, so the project doesn't list it.
func TestPullRequestMerged(t *testing.T) {
	g := newGitHub()
	g.addIssue("listed", 10, "In progress", 0).closed = true
	g.addIssue("listed", 11, "In progress", 0).archived = true
	if code, log := run(t, g); code != 0 || len(g.set) != 0 {
		t.Errorf("code %d, set %v: %s", code, g.set, log)
	}
}

// Scenario: A Status that is already set (spec project-intake), for Todo and for none, with no pull request.
func TestTodoAndNoStatusStay(t *testing.T) {
	g := newGitHub()
	g.addIssue("listed", 10, "Todo", 0)
	g.addIssue("listed", 11, "", 0)
	if code, log := run(t, g); code != 0 || len(g.set) != 0 {
		t.Errorf("code %d, set %v: %s", code, g.set, log)
	}
}

// Scenario: GitHub refuses one issue (spec project-intake).
func TestRefusedIssue(t *testing.T) {
	g := newGitHub()
	g.pull("listed", 1, true)
	g.addIssue("listed", 10, "Backlog", 1)
	g.addIssue("listed", 11, "Backlog", 1)
	g.refuseSet["I_ISSUE_listed_10"] = "no way"
	code, log := run(t, g)
	if code == 0 || !strings.Contains(log, "no way") || !strings.Contains(log, "listed#10") {
		t.Errorf("code %d: %s", code, log)
	}
	if s := g.issueStatus("listed", 11); s != "In progress" {
		t.Errorf("the other: %q", s)
	}
}

// Scenario: GitHub refuses the project's issues (spec project-intake).
func TestRefusedIssueList(t *testing.T) {
	g := newGitHub()
	g.pull("listed", 1, true)
	g.pull("both", 2, false)
	g.refuseIssues = "no issues"
	code, log := run(t, g)
	if code == 0 || !strings.Contains(log, "no issues") {
		t.Errorf("code %d: %s", code, log)
	}
	if g.status("listed", 1) != "In progress" || g.status("both", 2) != "In review" {
		t.Errorf("statuses %q %q", g.status("listed", 1), g.status("both", 2))
	}
}

// Scenario: A Status option is missing (spec project-intake), for Backlog.
func TestBacklogMissing(t *testing.T) {
	g := newGitHub()
	g.options = g.options[:3]
	g.pull("listed", 1, true)
	g.addIssue("listed", 10, "In review", 0)
	code, log := run(t, g)
	if code == 0 || !strings.Contains(log, "Backlog") || len(g.set) != 0 || len(g.adds) != 0 || len(g.listed) != 0 {
		t.Errorf("code %d: %s", code, log)
	}
}
