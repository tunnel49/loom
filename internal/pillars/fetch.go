package pillars

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tunnel49/loom/internal/github"
)

const (
	org     = "tunnel49"
	factory = "tunnel49-loom-finalize[bot]"
	// pullsPage is how many pull requests a query asks for: with 100 files and 100 reviews each, far below GitHub's limit of
	// 500,000 entries for a query.
	pullsPage = 50
	// issuesPage is how many issues a query asks for under aliases.
	issuesPage = 50
	// maxHeight stops a walk up the issues that go round in a circle.
	maxHeight = 50
)

var repositories = []string{"loom", "tackler", "weave", "temple", "loom-e2e", "dialekt"}

type user struct {
	Typename string `json:"__typename"`
	Login    string
}

// rest is the login as REST has it: GraphQL leaves out the [bot] of an App's.
func (u *user) rest() string {
	switch {
	case u == nil:
		return ""
	case u.Typename == "Bot":
		return u.Login + "[bot]"
	}
	return u.Login
}

func (u *user) isApp() bool { return u != nil && u.Typename == "Bot" }

type pageInfo struct {
	HasNextPage bool
	EndCursor   string
}

type fileList struct {
	Nodes    []struct{ Path string }
	PageInfo pageInfo
}

type reviewList struct {
	Nodes []struct {
		State  string
		Author *user
	}
	PageInfo pageInfo
}

// pull is a pull request as GraphQL gives it.
type pull struct {
	Repo      string // the name in tunnel49, which the query isn't given
	Number    int
	MergedAt  *time.Time
	ClosedAt  *time.Time
	UpdatedAt time.Time
	// HeadRefName is the branch.
	HeadRefName string
	Body        string
	Author      *user
	Files       fileList
	Reviews     reviewList
}

func (p *pull) merged() bool { return p.MergedAt != nil }

// closedAt is when it was merged or closed.
func (p *pull) closedAt() time.Time {
	if p.MergedAt != nil {
		return *p.MergedAt
	}
	if p.ClosedAt != nil {
		return *p.ClosedAt
	}
	return time.Time{}
}

const listQuery = `query($owner: String!, $name: String!, $first: Int!, $after: String) {
  repository(owner: $owner, name: $name) {
    pullRequests(first: $first, after: $after, states: [MERGED, CLOSED], orderBy: {field: UPDATED_AT, direction: DESC}) {
      nodes {
        number mergedAt closedAt updatedAt headRefName body author { __typename login }
        files(first: 100) { nodes { path } pageInfo { hasNextPage endCursor } }
        reviews(first: 100) { nodes { state author { __typename login } } pageInfo { hasNextPage endCursor } }
      }
      pageInfo { hasNextPage endCursor }
    }
  }
}`

// listPulls gives the pull requests of repo that were merged or closed from start (including it) to end (excluding it). The
// list is newest update first, so it is read until an entry was updated before start. An entry updated since end may still
// have been closed in the week, and is no reason to stop.
func listPulls(getenv func(string) string, repo string, start, end time.Time) ([]*pull, error) {
	var found []*pull
	var after any
	for {
		var answer struct {
			Data struct {
				Repository *struct {
					PullRequests struct {
						Nodes    []*pull
						PageInfo pageInfo
					}
				}
			}
		}
		vars := map[string]any{"owner": org, "name": repo, "first": pullsPage, "after": after}
		if err := graphQL(getenv, listQuery, vars, &answer, ""); err != nil {
			return nil, fmt.Errorf("reading the pull requests of %s: %w", repo, err)
		}
		if answer.Data.Repository == nil {
			return nil, fmt.Errorf("reading the pull requests of %s: GitHub has no such repository", repo)
		}
		list := answer.Data.Repository.PullRequests
		for _, p := range list.Nodes {
			if p.UpdatedAt.Before(start) {
				return found, nil
			}
			if at := p.closedAt(); !at.Before(start) && at.Before(end) {
				p.Repo = repo
				found = append(found, p)
			}
		}
		if !list.PageInfo.HasNextPage {
			return found, nil
		}
		after = list.PageInfo.EndCursor
	}
}

func graphQL(getenv func(string) string, query string, vars map[string]any, out any, tolerated string) error {
	return github.CallTolerating(getenv, http.MethodPost, "/graphql", map[string]any{"query": query, "variables": vars}, out, tolerated)
}

// moreQuery reads the next page of one list of a pull request; %s is files or reviews and its fields.
const moreQuery = `query($owner: String!, $name: String!, $number: Int!, $after: String) {
  repository(owner: $owner, name: $name) {
    pullRequest(number: $number) {
      %s(first: 100, after: $after) { nodes { %s } pageInfo { hasNextPage endCursor } }
    }
  }
}`

// nextPage reads the page of the list, files or reviews, that follows the cursor.
func nextPage(getenv func(string) string, p *pull, list, fields string, cursor string, out any) error {
	var answer struct {
		Data struct {
			Repository *struct {
				PullRequest map[string]json.RawMessage
			}
		}
	}
	vars := map[string]any{"owner": org, "name": p.Repo, "number": p.Number, "after": cursor}
	if err := graphQL(getenv, fmt.Sprintf(moreQuery, list, fields), vars, &answer, ""); err != nil {
		return fmt.Errorf("reading the %s of %s#%d: %w", list, p.Repo, p.Number, err)
	}
	if answer.Data.Repository == nil || answer.Data.Repository.PullRequest == nil {
		return fmt.Errorf("reading the %s of %s#%d: GitHub has no such pull request", list, p.Repo, p.Number)
	}
	return json.Unmarshal(answer.Data.Repository.PullRequest[list], out)
}

var codeEndings = []string{".go", ".rs", ".ts", ".tsx", ".mts", ".cts", ".js", ".jsx", ".mjs", ".cjs", ".tf", ".tofu", ".sh", ".bash", ".py"}

func isCode(path string) bool {
	return !strings.HasPrefix(path, "openspec/") && slices.ContainsFunc(codeEndings, func(e string) bool { return strings.HasSuffix(path, e) })
}

// readFiles says whether the pull request changes a file of code and, when wantAllowed, whether every file it changes, those in
// openspec/ left out, is one that one of the definitions in allowed matches. It reads more of the files only until that is known.
func readFiles(getenv func(string) string, p *pull, allowed []func(string) bool, wantAllowed bool) (code, mayChange bool, err error) {
	holds := make([]bool, len(allowed)) // whether each definition has allowed every file so far
	for i := range holds {
		holds[i] = true
	}
	files := p.Files
	for {
		for _, f := range files.Nodes {
			if isCode(f.Path) {
				code = true
			}
			if strings.HasPrefix(f.Path, "openspec/") {
				continue
			}
			for i, a := range allowed {
				if holds[i] && !a(f.Path) {
					holds[i] = false
				}
			}
		}
		mayChange = slices.Contains(holds, true)
		if (code && (!mayChange || !wantAllowed)) || !files.PageInfo.HasNextPage {
			return code, mayChange, nil
		}
		cursor := files.PageInfo.EndCursor
		files = fileList{}
		if err := nextPage(getenv, p, "files", "path", cursor, &files); err != nil {
			return false, false, err
		}
	}
}

// approvedByPerson says whether a person approved the pull request, or had an approval taken away by a push, reading more of
// its reviews only while it hasn't found one.
func approvedByPerson(getenv func(string) string, p *pull) (bool, error) {
	reviews := p.Reviews
	for {
		for _, r := range reviews.Nodes {
			if (r.State == "APPROVED" || r.State == "DISMISSED") && !r.Author.isApp() {
				return true, nil
			}
		}
		if !reviews.PageInfo.HasNextPage {
			return false, nil
		}
		reviews = reviewList{}
		if err := nextPage(getenv, p, "reviews", "state author { __typename login }", p.Reviews.PageInfo.EndCursor, &reviews); err != nil {
			return false, err
		}
		p.Reviews = reviews
	}
}

// onlyTheFactorys says whether each commit of the pull request is the factory's. A commit that merges main, with more than one
// parent, doesn't count, and one whose author GitHub doesn't know is someone else's. REST gives an App's account, which
// GraphQL's commits don't always.
func onlyTheFactorys(getenv func(string) string, p *pull) (bool, error) {
	const size = 100
	for page := 1; ; page++ {
		var commits []struct {
			Author  *struct{ Login string }
			Parents []struct{}
		}
		path := fmt.Sprintf("/repos/%s/%s/pulls/%d/commits?per_page=%d&page=%d", org, p.Repo, p.Number, size, page)
		if err := github.Call(getenv, http.MethodGet, path, nil, &commits); err != nil {
			return false, fmt.Errorf("reading the commits of %s#%d: %w", p.Repo, p.Number, err)
		}
		for _, c := range commits {
			if len(c.Parents) <= 1 && (c.Author == nil || c.Author.Login != factory) {
				return false, nil
			}
		}
		if len(commits) < size {
			return true, nil
		}
	}
}

// issueRef is an issue that a pull request's text names.
type issueRef struct {
	Owner, Repo string
	Number      int
}

func (r issueRef) key() string {
	return strings.ToLower(fmt.Sprintf("%s/%s#%d", r.Owner, r.Repo, r.Number))
}

var mentions = regexp.MustCompile(`https://github\.com/([A-Za-z0-9_.-]+)/([A-Za-z0-9_.-]+)/issues/(\d{1,9})\b|([A-Za-z0-9_.-]+)/([A-Za-z0-9_.-]+)#(\d{1,9})\b|([A-Za-z0-9_.-]*)#(\d{1,9})\b`)

// namedIssues are the issues that the text names in lines that begin with Closes or Refs.
func namedIssues(repo, body string) []issueRef {
	var refs []issueRef
	for line := range strings.Lines(body) {
		rest, ok := strings.CutPrefix(line, "Closes")
		if !ok {
			if rest, ok = strings.CutPrefix(line, "Refs"); !ok {
				continue
			}
		}
		for _, m := range mentions.FindAllStringSubmatch(rest, -1) {
			var r issueRef
			var n string
			switch {
			case m[1] != "":
				r.Owner, r.Repo, n = m[1], m[2], m[3]
			case m[4] != "":
				r.Owner, r.Repo, n = m[4], m[5], m[6]
			case m[7] != "": // a repository without its owner is one of ours
				r.Owner, r.Repo, n = org, m[7], m[8]
			default:
				r.Owner, r.Repo, n = org, repo, m[8]
			}
			r.Number, _ = strconv.Atoi(n) // the pattern lets only digits through
			refs = append(refs, r)
		}
	}
	return refs
}

// issueInfo is what is known of an issue: whether it is a Story, and the issue right above it, if any.
type issueInfo struct {
	story  bool
	parent *issueRef
}

// issueAnswer is the answer for one alias; a nil Issue is a number that isn't there.
type issueAnswer struct {
	Issue *struct {
		Typename  string `json:"__typename"`
		IssueType *struct{ Name string }
		Parent    *struct {
			Number     int
			Repository struct{ NameWithOwner string }
		}
	} `json:"issueOrPullRequest"`
}

// fetchIssues reads the issues, many in one query. A number or a repository that isn't there leaves the issue out of what it
// gives, and so does a pull request, which leads to nothing.
func fetchIssues(getenv func(string) string, refs []issueRef, known map[string]*issueInfo) error {
	var b strings.Builder
	b.WriteString("query {")
	for i, r := range refs {
		owner, _ := json.Marshal(r.Owner)
		name, _ := json.Marshal(r.Repo)
		fmt.Fprintf(&b, " a%d: repository(owner: %s, name: %s) { issueOrPullRequest(number: %d) { __typename ... on Issue { issueType { name } parent { number repository { nameWithOwner } } } } }", i, owner, name, r.Number)
	}
	b.WriteString(" }")
	var answer struct{ Data map[string]*issueAnswer }
	if err := graphQL(getenv, b.String(), nil, &answer, "NOT_FOUND"); err != nil {
		return fmt.Errorf("reading issues: %w", err)
	}
	for i, r := range refs {
		info := &issueInfo{}
		known[r.key()] = info
		a := answer.Data[fmt.Sprintf("a%d", i)]
		if a == nil || a.Issue == nil || a.Issue.Typename != "Issue" {
			continue
		}
		info.story = a.Issue.IssueType != nil && a.Issue.IssueType.Name == "Story"
		if p := a.Issue.Parent; p != nil {
			if owner, repo, ok := strings.Cut(p.Repository.NameWithOwner, "/"); ok {
				info.parent = &issueRef{owner, repo, p.Number}
			}
		}
	}
	return nil
}

// walk goes up from the issue while the issues are known. It tells whether it met a Story, or else the first issue that isn't
// known yet.
func walk(start issueRef, known map[string]*issueInfo) (story bool, unknown *issueRef) {
	seen := map[string]bool{}
	cur := start
	for range maxHeight {
		info, ok := known[cur.key()]
		if !ok {
			return false, &cur
		}
		if info.story {
			return true, nil
		}
		if info.parent == nil || seen[cur.key()] {
			return false, nil
		}
		seen[cur.key()] = true
		cur = *info.parent
	}
	return false, nil
}

// leadToStory gives, for each of the issues, whether it is a Story or has one above it, at any height. It asks for the issues
// level by level, many in a query, and never asks for one twice.
func leadToStory(getenv func(string) string, starts []issueRef) (map[string]bool, error) {
	known := map[string]*issueInfo{}
	for {
		need := map[string]issueRef{}
		for _, s := range starts {
			if _, u := walk(s, known); u != nil {
				need[u.key()] = *u
			}
		}
		if len(need) == 0 {
			break
		}
		keys := slices.Sorted(func(yield func(string) bool) {
			for k := range need {
				if !yield(k) {
					return
				}
			}
		})
		for batch := range slices.Chunk(keys, issuesPage) {
			refs := make([]issueRef, len(batch))
			for i, k := range batch {
				refs[i] = need[k]
			}
			if err := fetchIssues(getenv, refs, known); err != nil {
				return nil, err
			}
		}
	}
	leads := map[string]bool{}
	for _, s := range starts {
		leads[s.key()], _ = walk(s, known)
	}
	return leads, nil
}
