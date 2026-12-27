// Package intake puts open pull requests on the Weave board, the organization's GitHub Project, and keeps
// their Status right: In progress for a draft, In review for one that is ready. It also sets their PR kind, from
// the files they change and the list of kinds in config/planning.json.
package intake

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/github"
)

const (
	inProgress = "In progress"
	inReview   = "In review"
	backlog    = "Backlog"
	pageSize   = 100
	kindField  = "PR kind"
)

const (
	projectQuery = `query($org: String!, $n: Int!) { organization(login: $org) { projectV2(number: $n) { id closed field(name: "Status") { ... on ProjectV2SingleSelectField { id options { id name } } } kind: field(name: "PR kind") { ... on ProjectV2SingleSelectField { id options { id name } } } } } }`
	issuesQuery  = `query($org: String!, $n: Int!, $after: String) { organization(login: $org) { projectV2(number: $n) { items(first: 100, after: $after, query: "is:issue is:open") { pageInfo { hasNextPage endCursor } nodes { id fieldValueByName(name: "Status") { ... on ProjectV2ItemFieldSingleSelectValue { name } } content { ... on Issue { number state repository { name } closedByPullRequestsReferences(first: 1) { totalCount } } } } } } } }`
	addMutation  = `mutation($p: ID!, $c: ID!) { addProjectV2ItemById(input: {projectId: $p, contentId: $c}) { item { id isArchived fieldValueByName(name: "Status") { ... on ProjectV2ItemFieldSingleSelectValue { name } } kind: fieldValueByName(name: "PR kind") { ... on ProjectV2ItemFieldSingleSelectValue { name } } } } }`
	setMutation  = `mutation($p: ID!, $i: ID!, $f: ID!, $o: String!) { updateProjectV2ItemFieldValue(input: {projectId: $p, itemId: $i, fieldId: $f, value: {singleSelectOptionId: $o}}) { projectV2Item { id } } }`
)

type config struct {
	Project struct {
		Number            int      `json:"number"`
		RepositoriesTopic string   `json:"repositories_topic"`
		Repositories      []string `json:"repositories"`
	} `json:"project"`
	PRKinds []kind `json:"pr_kinds"`
}

// kind is a kind of pull request: the files it is about, and those it isn't, in the form of .gitignore.
type kind struct {
	Name   string   `json:"name"`
	Files  []string `json:"files"`
	Except []string `json:"except"`
}

// validateKinds checks that the list of kinds ends with the one for the rest, and has no other like it.
func validateKinds(kinds []kind) error {
	if len(kinds) == 0 {
		return fmt.Errorf("config/planning.json: pr_kinds is empty or missing; it must list the kinds, the last one without files")
	}
	for i, k := range kinds {
		if k.Name == "" {
			return fmt.Errorf("config/planning.json: pr_kinds[%d] has no name", i)
		}
		last := i == len(kinds)-1
		if last && (len(k.Files) > 0 || len(k.Except) > 0) {
			return fmt.Errorf("config/planning.json: the last kind, %s, has patterns; it must have none, to be the kind for the rest", k.Name)
		}
		if !last && len(k.Files) == 0 {
			return fmt.Errorf("config/planning.json: the kind %s has no files, but isn't the last; only the last kind, for the rest, has none", k.Name)
		}
	}
	return nil
}

// kindOf gives the first kind that one of the files fits. The last kind fits every pull request.
func kindOf(kinds []kind, files []string) string {
	for _, k := range kinds[:len(kinds)-1] {
		for _, f := range files {
			if definition.Matches(k.Files, f) && !(len(k.Except) > 0 && definition.Matches(k.Except, f)) {
				return k.Name
			}
		}
	}
	return kinds[len(kinds)-1].Name
}

type project struct {
	id, statusField string
	options         map[string]string // Status option name to id
	kindField       string            // empty when the project has no such field
	kindOptions     map[string]string // PR kind option name to id
	kinds           []kind
	kindProblem     string // what keeps the kind from being set, if anything
}

// Main puts the open pull requests on the project, reading config/planning.json in loom. It gives the
// exit code: 0 if everything was done, 1 otherwise, after handling all it could.
func Main(loom string, getenv func(string) string, out io.Writer) int {
	if err := run(loom, getenv, out); err != nil {
		fmt.Fprintln(out, "intake failed:", err)
		return 1
	}
	return 0
}

func run(loom string, getenv func(string) string, out io.Writer) error {
	org := getenv("GITHUB_REPOSITORY_OWNER")
	data, err := os.ReadFile(filepath.Join(loom, "config", "planning.json"))
	if err != nil {
		return err
	}
	var cfg config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("config/planning.json: %w", err)
	}
	if err := validateKinds(cfg.PRKinds); err != nil {
		return err
	}
	proj, err := openProject(getenv, org, cfg.Project.Number)
	if err != nil {
		return err
	}
	proj.kinds = cfg.PRKinds
	proj.checkKindOptions(cfg.Project.Number)
	var refused []string
	if proj.kindProblem != "" {
		refused = append(refused, proj.kindProblem)
	}

	repos := append([]string(nil), cfg.Project.Repositories...)
	if topic := cfg.Project.RepositoriesTopic; topic != "" {
		named, err := topicRepositories(getenv, org, topic)
		if err != nil {
			refused = append(refused, fmt.Sprintf("repositories with the topic %s: %v", topic, err))
		}
		repos = append(repos, named...)
	}
	sort.Strings(repos)

	var last string
	for _, repo := range repos {
		if repo == last {
			continue
		}
		last = repo
		pulls, err := openPulls(getenv, org, repo)
		if err != nil {
			refused = append(refused, fmt.Sprintf("%s: %v", repo, err))
		}
		for _, p := range pulls {
			if err := handle(getenv, out, proj, repo, p); err != nil {
				refused = append(refused, fmt.Sprintf("%s#%d: %v", repo, p.Number, err))
			}
		}
	}
	refused = append(refused, handleIssues(getenv, out, proj, cfg.Project.Number)...)
	if len(refused) > 0 {
		return fmt.Errorf("GitHub refused:\n  %s", strings.Join(refused, "\n  "))
	}
	return nil
}

type selectField struct {
	ID      string
	Options []struct{ ID, Name string }
}

func graphQL(getenv func(string) string, query string, vars map[string]any, out any) error {
	return github.Call(getenv, "POST", "/graphql", map[string]any{"query": query, "variables": vars}, out)
}

// openProject reads the project and its Status options, and checks that it can be used.
func openProject(getenv func(string) string, org string, number int) (*project, error) {
	var res struct {
		Data struct {
			Organization struct {
				ProjectV2 *struct {
					ID     string
					Closed bool
					Field  *selectField
					Kind   *selectField
				}
			}
		}
	}
	if err := graphQL(getenv, projectQuery, map[string]any{"org": org, "n": number}, &res); err != nil {
		return nil, fmt.Errorf("project %d: %w", number, err)
	}
	p := res.Data.Organization.ProjectV2
	if p == nil || p.Closed {
		return nil, fmt.Errorf("project %d is closed or isn't there", number)
	}
	if p.Field == nil || p.Field.ID == "" {
		return nil, fmt.Errorf("project %d has no Status field", number)
	}
	proj := &project{id: p.ID, statusField: p.Field.ID, options: map[string]string{}}
	for _, o := range p.Field.Options {
		proj.options[o.Name] = o.ID
	}
	proj.kindOptions = map[string]string{}
	if p.Kind == nil || p.Kind.ID == "" {
		proj.kindProblem = fmt.Sprintf("project %d has no field %s", number, kindField)
	} else {
		proj.kindField = p.Kind.ID
		for _, o := range p.Kind.Options {
			proj.kindOptions[o.Name] = o.ID
		}
	}
	var missing []string
	for _, name := range []string{inProgress, inReview, backlog} {
		if proj.options[name] == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("the Status of project %d has no option %s", number, strings.Join(missing, " or "))
	}
	return proj, nil
}

// checkKindOptions notes which kinds the field has no option for.
func (p *project) checkKindOptions(number int) {
	if p.kindField == "" {
		return
	}
	var missing []string
	for _, k := range p.kinds {
		if p.kindOptions[k.Name] == "" {
			missing = append(missing, k.Name)
		}
	}
	if len(missing) > 0 {
		p.kindProblem = fmt.Sprintf("the field %s of project %d has no option %s", kindField, number, strings.Join(missing, ", "))
	}
}

func topicRepositories(getenv func(string) string, org, topic string) ([]string, error) {
	var names []string
	for page := 1; ; page++ {
		var res struct{ Items []struct{ Name string } }
		path := fmt.Sprintf("/search/repositories?q=org:%s+topic:%s&per_page=%d&page=%d", org, topic, pageSize, page)
		if err := github.Call(getenv, "GET", path, nil, &res); err != nil {
			return names, err
		}
		for _, i := range res.Items {
			names = append(names, i.Name)
		}
		if len(res.Items) < pageSize {
			return names, nil
		}
	}
}

type pull struct {
	Number int
	NodeID string `json:"node_id"`
	Draft  bool
}

// openPulls gives the open pull requests of repo, and those it got before a refusal.
func openPulls(getenv func(string) string, org, repo string) ([]pull, error) {
	var all []pull
	for page := 1; ; page++ {
		var got []pull
		path := fmt.Sprintf("/repos/%s/%s/pulls?state=open&per_page=%d&page=%d", org, repo, pageSize, page)
		if err := github.Call(getenv, "GET", path, nil, &got); err != nil {
			return all, err
		}
		all = append(all, got...)
		if len(got) < pageSize {
			return all, nil
		}
	}
}

// handle puts one pull request on the project and sets its Status if that isn't right.
func handle(getenv func(string) string, out io.Writer, proj *project, repo string, p pull) error {
	var added struct {
		Data struct {
			AddProjectV2ItemById struct {
				Item struct {
					ID               string
					IsArchived       bool
					FieldValueByName *struct{ Name string }
					Kind             *struct{ Name string }
				}
			}
		}
	}
	if err := graphQL(getenv, addMutation, map[string]any{"p": proj.id, "c": p.NodeID}, &added); err != nil {
		return err
	}
	item := added.Data.AddProjectV2ItemById.Item
	if item.IsArchived {
		return nil
	}
	want := inReview
	if p.Draft {
		want = inProgress
	}
	var errs []error
	if item.FieldValueByName == nil || item.FieldValueByName.Name != want {
		var set struct{}
		vars := map[string]any{"p": proj.id, "i": item.ID, "f": proj.statusField, "o": proj.options[want]}
		if err := graphQL(getenv, setMutation, vars, &set); err != nil {
			errs = append(errs, err)
		} else {
			fmt.Fprintf(out, "%s#%d is on the project with the Status %s\n", repo, p.Number, want)
		}
	}
	if proj.kindField != "" {
		if err := setKind(getenv, out, proj, repo, p, item.ID, item.Kind); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// setKind sets the PR kind of a pull request on the project, if it isn't right already.
func setKind(getenv func(string) string, out io.Writer, proj *project, repo string, p pull, itemID string, has *struct{ Name string }) error {
	files, err := github.ChangedFiles(getenv, getenv("GITHUB_REPOSITORY_OWNER")+"/"+repo, p.Number)
	if err != nil {
		return err
	}
	want := kindOf(proj.kinds, files)
	if has != nil && has.Name == want {
		return nil
	}
	optionID := proj.kindOptions[want]
	if optionID == "" {
		return nil // the missing option is reported once, for the project
	}
	var set struct{}
	vars := map[string]any{"p": proj.id, "i": itemID, "f": proj.kindField, "o": optionID}
	if err := graphQL(getenv, setMutation, vars, &set); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s#%d has the PR kind %s\n", repo, p.Number, want)
	return nil
}

// handleIssues goes through the open issues on the project: one that an open pull request closes gets In
// progress, one that is In progress or In review without such a pull request gets Backlog. Whether a pull
// request closes an issue is GitHub's answer. It gives what GitHub refused.
func handleIssues(getenv func(string) string, out io.Writer, proj *project, number int) []string {
	var refused []string
	after := ""
	for {
		var res struct {
			Data struct {
				Organization struct {
					ProjectV2 *struct {
						Items struct {
							PageInfo struct {
								HasNextPage bool
								EndCursor   string
							}
							Nodes []struct {
								ID               string
								FieldValueByName *struct{ Name string }
								Content          *struct {
									Number     int
									State      string
									Repository struct{ Name string }
									Closed     struct{ TotalCount int } `json:"closedByPullRequestsReferences"`
								}
							}
						}
					}
				}
			}
		}
		vars := map[string]any{"org": getenv("GITHUB_REPOSITORY_OWNER"), "n": number, "after": nil}
		if after != "" {
			vars["after"] = after
		}
		if err := graphQL(getenv, issuesQuery, vars, &res); err != nil {
			return append(refused, fmt.Sprintf("issues on project %d: %v", number, err))
		}
		p := res.Data.Organization.ProjectV2
		if p == nil {
			return append(refused, fmt.Sprintf("issues on project %d: GitHub gave none", number))
		}
		for _, n := range p.Items.Nodes {
			c := n.Content
			if c == nil || c.Number == 0 || c.State != "OPEN" {
				continue
			}
			has := ""
			if n.FieldValueByName != nil {
				has = n.FieldValueByName.Name
			}
			want := ""
			switch {
			case c.Closed.TotalCount > 0:
				if has != inProgress {
					want = inProgress
				}
			case has == inProgress || has == inReview:
				want = backlog
			}
			if want == "" {
				continue
			}
			var set struct{}
			vars := map[string]any{"p": proj.id, "i": n.ID, "f": proj.statusField, "o": proj.options[want]}
			if err := graphQL(getenv, setMutation, vars, &set); err != nil {
				refused = append(refused, fmt.Sprintf("%s#%d: %v", c.Repository.Name, c.Number, err))
				continue
			}
			fmt.Fprintf(out, "%s#%d has the Status %s\n", c.Repository.Name, c.Number, want)
		}
		if !p.Items.PageInfo.HasNextPage {
			return refused
		}
		after = p.Items.PageInfo.EndCursor
	}
}
