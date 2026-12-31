package pillars //nolint:testpackage // it tests what the package keeps to itself

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// This file is a stand-in for GitHub: the REST and GraphQL answers that the command reads, as the proposal of the change
// describes them. No query like these has been tried on the real GitHub.

const token = "a-token"

type testCommit struct {
	author  string // as REST has it; empty: GitHub doesn't know the account
	parents int
}

type testReview struct{ login, state string }

type testPull struct {
	repo            string
	number          int
	merged, open    bool
	closed, updated time.Time
	author, branch  string
	files           []string
	commits         []testCommit
	reviews         []testReview
	lines           []string // the lines of the text, below some text of no concern
}

type testIssue struct {
	typ    string // empty: it has no type
	parent string // as loom#1; empty: none
}

type world struct {
	pulls  []*testPull
	issues map[string]*testIssue
	fresh  int
	// refuseAfter, when it is 0 or more, is how many requests GitHub answers before it refuses each with 403 and refusal.
	refuseAfter int
	refusal     string
	// graphQLError: every GraphQL request is answered with status 200 and this error.
	graphQLError string
	missing      map[string]bool // repositories that GitHub doesn't know
	grafana      *grafanaStub
	asked        atomic.Int64
	lists        atomic.Int64      // how many lists of pull requests were asked for
	others       map[string]string // the texts of config/sandbox/implement-<name>.yaml of the checkout
	definition   *string           // the text of config/sandbox/implement.yaml of the checkout; nil: the usual one, "-": none
}

func newWorld() *world {
	return &world{issues: map[string]*testIssue{}, fresh: 100000, refuseAfter: -1, missing: map[string]bool{}, grafana: newGrafana()}
}

func splitKey(key string) (repo string, number int) {
	repo, n, _ := strings.Cut(key, "#")
	number, _ = strconv.Atoi(n)
	return repo, number
}

func mustTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

// pull gives the pull request with the key, such as loom#1.
func (w *world) pull(key string) *testPull {
	repo, number := splitKey(key)
	for _, p := range w.pulls {
		if p.repo == repo && p.number == number {
			return p
		}
	}
	return nil
}

// add makes a pull request as the sentences describe it before any other says otherwise.
func (w *world) add(key string, merged bool, at string) *testPull {
	repo, number := splitKey(key)
	t := mustTime(at)
	p := &testPull{repo: repo, number: number, merged: merged, closed: t, updated: t, author: "ada", branch: "fix-typo",
		files: []string{"README.md"}, commits: []testCommit{{"ada", 1}}}
	w.pulls = append(w.pulls, p)
	return p
}

var lineIssue = regexp.MustCompile(`(?:([A-Za-z0-9_.-]+)/([A-Za-z0-9_.-]+)(?:#|/issues/))?(\d+)\s*$`)

// more adds n pull requests like the one with the key, each with a number of its own, and with an issue of its own for each
// issue that its text names, of the same type and under the same issue.
func (w *world) more(n int, like *testPull) {
	for range n {
		w.fresh++
		c := *like
		c.number = w.fresh
		c.files = slices.Clone(like.files)
		c.commits = slices.Clone(like.commits)
		c.reviews = slices.Clone(like.reviews)
		c.lines = slices.Clone(like.lines)
		for i, line := range c.lines {
			m := lineIssue.FindStringSubmatch(line)
			if m == nil {
				continue
			}
			repo := like.repo
			if m[2] != "" {
				repo = m[2]
			}
			old, ok := w.issues[repo+"#"+m[3]]
			if !ok {
				continue
			}
			w.fresh++
			w.issues[fmt.Sprintf("%s#%d", repo, w.fresh)] = &testIssue{old.typ, old.parent}
			at := strings.LastIndex(line, m[3])
			c.lines[i] = line[:at] + strconv.Itoa(w.fresh) + line[at+len(m[3]):]
		}
		w.pulls = append(w.pulls, &c)
	}
}

func userJSON(login string) any {
	switch {
	case login == "":
		return nil
	case strings.HasSuffix(login, "[bot]"):
		return map[string]string{"__typename": "Bot", "login": strings.TrimSuffix(login, "[bot]")}
	}
	return map[string]string{"__typename": "User", "login": login}
}

func (w *world) body(p *testPull) string {
	return "## What\n\nA change.\n\n" + strings.Join(p.lines, "\n") + "\n"
}

// page gives items[from:from+100] as a GraphQL list with the page info.
func page[T any](items []T, cursor any) (nodes []T, info map[string]any) {
	from := 0
	if s, ok := cursor.(string); ok {
		from, _ = strconv.Atoi(s)
	}
	end := min(from+100, len(items))
	return items[from:end], map[string]any{"hasNextPage": end < len(items), "endCursor": strconv.Itoa(end)}
}

func (w *world) fileList(p *testPull, cursor any) map[string]any {
	nodes, info := page(p.files, cursor)
	out := []map[string]string{}
	for _, f := range nodes {
		out = append(out, map[string]string{"path": f})
	}
	return map[string]any{"nodes": out, "pageInfo": info}
}

func (w *world) reviewList(p *testPull, cursor any) map[string]any {
	nodes, info := page(p.reviews, cursor)
	out := []map[string]any{}
	for _, r := range nodes {
		out = append(out, map[string]any{"state": r.state, "author": userJSON(r.login)})
	}
	return map[string]any{"nodes": out, "pageInfo": info}
}

func (w *world) pullJSON(p *testPull) map[string]any {
	n := map[string]any{"number": p.number, "mergedAt": nil, "closedAt": p.closed.Format(time.RFC3339),
		"updatedAt": p.updated.Format(time.RFC3339), "headRefName": p.branch, "body": w.body(p), "author": userJSON(p.author),
		"files": w.fileList(p, nil), "reviews": w.reviewList(p, nil)}
	if p.merged {
		n["mergedAt"] = n["closedAt"]
	}
	return n
}

var aliasQuery = regexp.MustCompile(`a(\d+): repository\(owner: ("[^"]*"), name: ("[^"]*")\) \{ issueOrPullRequest\(number: (\d+)\)`)

func (w *world) graphQL(rw http.ResponseWriter, req struct {
	Query     string
	Variables map[string]any
}) {
	reply := func(v any) { json.NewEncoder(rw).Encode(v) }
	if w.graphQLError != "" {
		reply(map[string]any{"errors": []map[string]string{{"message": w.graphQLError}}})
		return
	}
	str := func(name string) string { s, _ := req.Variables[name].(string); return s }
	num := func(name string) int { f, _ := req.Variables[name].(float64); return int(f) }
	switch {
	case strings.Contains(req.Query, "pullRequests("):
		w.lists.Add(1)
		repo := str("name")
		if w.missing[repo] {
			reply(map[string]any{"data": map[string]any{"repository": nil}, "errors": []map[string]any{
				{"type": "NOT_FOUND", "path": []string{"repository"}, "message": "Could not resolve to a Repository with the name 'tunnel49/" + repo + "'."}}})
			return
		}
		var list []*testPull
		for _, p := range w.pulls {
			if p.repo == repo && !p.open {
				list = append(list, p)
			}
		}
		slices.SortStableFunc(list, func(a, b *testPull) int {
			if c := b.updated.Compare(a.updated); c != 0 {
				return c
			}
			return b.number - a.number
		})
		from, _ := strconv.Atoi(str("after"))
		first := num("first")
		end := min(from+first, len(list))
		nodes := []map[string]any{}
		for _, p := range list[from:end] {
			nodes = append(nodes, w.pullJSON(p))
		}
		reply(map[string]any{"data": map[string]any{"repository": map[string]any{"pullRequests": map[string]any{
			"nodes": nodes, "pageInfo": map[string]any{"hasNextPage": end < len(list), "endCursor": strconv.Itoa(end)}}}}})
	case strings.Contains(req.Query, "pullRequest(number"):
		p := w.pull(str("name") + "#" + strconv.Itoa(num("number")))
		pr := map[string]any{}
		if strings.Contains(req.Query, "files(first: 100, after") {
			pr["files"] = w.fileList(p, req.Variables["after"])
		} else {
			pr["reviews"] = w.reviewList(p, req.Variables["after"])
		}
		reply(map[string]any{"data": map[string]any{"repository": map[string]any{"pullRequest": pr}}})
	case aliasQuery.MatchString(req.Query):
		data, errs := map[string]any{}, []map[string]any{}
		for _, m := range aliasQuery.FindAllStringSubmatch(req.Query, -1) {
			var owner, name string
			json.Unmarshal([]byte(m[2]), &owner)
			json.Unmarshal([]byte(m[3]), &name)
			alias, number := "a"+m[1], func() int { n, _ := strconv.Atoi(m[4]); return n }()
			known := owner == "tunnel49" && slices.Contains(repositories, name) && !w.missing[name]
			issue, isIssue := w.issues[fmt.Sprintf("%s#%d", name, number)]
			switch {
			case !known:
				data[alias] = nil
				errs = append(errs, map[string]any{"type": "NOT_FOUND", "path": []string{alias}, "message": "Could not resolve to a Repository with the name '" + owner + "/" + name + "'."})
			case isIssue:
				node := map[string]any{"__typename": "Issue", "issueType": nil, "parent": nil}
				if issue.typ != "" {
					node["issueType"] = map[string]string{"name": issue.typ}
				}
				if issue.parent != "" {
					repo, n := splitKey(issue.parent)
					node["parent"] = map[string]any{"number": n, "repository": map[string]string{"nameWithOwner": "tunnel49/" + repo}}
				}
				data[alias] = map[string]any{"issueOrPullRequest": node}
			case w.pull(fmt.Sprintf("%s#%d", name, number)) != nil:
				data[alias] = map[string]any{"issueOrPullRequest": map[string]any{"__typename": "PullRequest"}}
			default:
				data[alias] = map[string]any{"issueOrPullRequest": nil}
				errs = append(errs, map[string]any{"type": "NOT_FOUND", "path": []string{alias, "issueOrPullRequest"}, "message": "Could not resolve to an issue or pull request with the number of " + m[4] + "."})
			}
		}
		out := map[string]any{"data": data}
		if len(errs) > 0 {
			out["errors"] = errs
		}
		reply(out)
	default:
		http.Error(rw, "the stand-in doesn't know this query: "+req.Query, http.StatusBadRequest)
	}
}

var commitsPath = regexp.MustCompile(`^/repos/tunnel49/([^/]+)/pulls/(\d+)/commits$`)

// serve starts the stand-in and gives its address.
func (w *world) serve(t *testing.T) string {
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		n := w.asked.Add(1)
		if r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(rw, `{"message":"Bad credentials"}`, http.StatusUnauthorized)
			return
		}
		if w.refuseAfter >= 0 && n > int64(w.refuseAfter) {
			rw.WriteHeader(http.StatusForbidden)
			json.NewEncoder(rw).Encode(map[string]string{"message": w.refusal})
			return
		}
		switch m := commitsPath.FindStringSubmatch(r.URL.Path); {
		case r.Method == http.MethodGet && m != nil:
			number, _ := strconv.Atoi(m[2])
			p := w.pull(m[1] + "#" + strconv.Itoa(number))
			if p == nil {
				http.Error(rw, `{"message":"Not Found"}`, http.StatusNotFound)
				return
			}
			pageNo, _ := strconv.Atoi(r.URL.Query().Get("page"))
			if r.URL.Query().Get("per_page") != "100" || pageNo < 1 {
				http.Error(rw, `{"message":"the stand-in expects per_page=100 and a page"}`, http.StatusBadRequest)
				return
			}
			out := []map[string]any{}
			for i, c := range p.commits {
				if i/100+1 != pageNo {
					continue
				}
				commit := map[string]any{"sha": fmt.Sprintf("%040d", i), "author": nil, "parents": slices.Repeat([]map[string]string{{"sha": "p"}}, c.parents)}
				if c.author != "" {
					typ := "User"
					if strings.HasSuffix(c.author, "[bot]") {
						typ = "Bot"
					}
					commit["author"] = map[string]string{"login": c.author, "type": typ}
				}
				out = append(out, commit)
			}
			json.NewEncoder(rw).Encode(out)
		case r.Method == http.MethodPost && r.URL.Path == "/graphql":
			var req struct {
				Query     string
				Variables map[string]any
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(rw, err.Error(), http.StatusBadRequest)
				return
			}
			w.graphQL(rw, req)
		default:
			http.Error(rw, `{"message":"the stand-in has no such request: `+r.Method+" "+r.URL.Path+`"}`, http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

// outcome is what a run of the command gave.
type outcome struct {
	code           int
	stdout, stderr string
}

// run runs the command in-process against the stand-in, with the arguments.
func (w *world) run(t *testing.T, now string, args ...string) outcome {
	if w.definition != nil {
		inCheckout(t, *w.definition)
	} else {
		inCheckout(t, usualDefinition)
	}
	for name, text := range w.others {
		path := filepath.Join("config", "sandbox", "implement-"+name+".yaml")
		if text == "-" { // a folder in the place of the file, which can't be read
			if err := os.Mkdir(path, 0o755); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.WriteFile(filepath.Join("config", "sandbox", "implement-"+name+".yaml"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return runEnv(t, w.serve(t), w.grafana.env(t), now, args...)
}

func runAt(t *testing.T, url, now string, args ...string) outcome {
	inCheckout(t, usualDefinition)
	return runEnv(t, url, nil, now, args...)
}

// usualDefinition is the factory's list in a checkout that a test hasn't given another.
const usualDefinition = "policy:\n  allow: [\"/cmd/\", \"/internal/\", \"/docs/\"]\n"

// inCheckout starts the command in a new folder that is a checkout's root with the text as config/sandbox/implement.yaml, or
// without the file when the text is "-".
func inCheckout(t *testing.T, text string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "config", "sandbox"), 0o755); err != nil {
		t.Fatal(err)
	}
	if text != "-" {
		if err := os.WriteFile(filepath.Join(dir, "config", "sandbox", "implement.yaml"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
}

func runEnv(t *testing.T, url string, grafana map[string]string, now string, args ...string) outcome {
	env := map[string]string{"GITHUB_API_URL": url, "GH_TOKEN": token}
	for k, v := range grafana {
		env[k] = v
	}
	var out, errs bytes.Buffer
	code := Main(args, func(k string) string { return env[k] }, func() time.Time { return mustTime(now) }, &out, &errs)
	return outcome{code, out.String(), errs.String()}
}

// rows are the rows of the tables of the output, as their cells.
func (o outcome) rows() [][]string {
	var rows [][]string
	for line := range strings.Lines(o.stdout) {
		if line = strings.TrimSpace(line); strings.HasPrefix(line, "| ") {
			var cells []string
			for _, c := range strings.Split(strings.Trim(line, "|"), "|") {
				cells = append(cells, strings.TrimSpace(c))
			}
			rows = append(rows, cells)
		}
	}
	return rows
}

// metricRow gives the cells of the metric's row after its pillar: good cases, all cases, share and score.
func (o outcome) metricRow(name string) ([]string, bool) {
	for _, r := range o.rows() {
		if len(r) == 6 && r[1] == name {
			return r[2:], true
		}
	}
	return nil, false
}

// pillarCell gives the score cell of the pillar.
func (o outcome) pillarCell(name string) (string, bool) {
	for _, r := range o.rows() {
		if len(r) == 3 && r[0] == name {
			return r[1], true
		}
	}
	return "", false
}

// pillarMeasured gives the cell beside the pillar's score: how many measured metrics it rests on, and the warning if any.
func (o outcome) pillarMeasured(name string) (string, bool) {
	for _, r := range o.rows() {
		if len(r) == 3 && r[0] == name {
			return r[2], true
		}
	}
	return "", false
}

// pillarNames gives the pillars of the table of scores, in the order shown.
func (o outcome) pillarNames() []string {
	var names []string
	for _, r := range o.rows() {
		if len(r) == 3 && r[0] != "Pillar" {
			names = append(names, r[0])
		}
	}
	return names
}
