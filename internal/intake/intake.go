// Package intake puts open pull requests on the Weave board, the organization's GitHub Project, and keeps
// their Status right: In progress for a draft, In review for one that is ready.
package intake

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tunnel49/loom/internal/github"
)

const (
	inProgress = "In progress"
	inReview   = "In review"
	pageSize   = 100
)

const (
	projectQuery = `query($org: String!, $n: Int!) { organization(login: $org) { projectV2(number: $n) { id closed field(name: "Status") { ... on ProjectV2SingleSelectField { id options { id name } } } } } }`
	addMutation  = `mutation($p: ID!, $c: ID!) { addProjectV2ItemById(input: {projectId: $p, contentId: $c}) { item { id isArchived fieldValueByName(name: "Status") { ... on ProjectV2ItemFieldSingleSelectValue { name } } } } }`
	setMutation  = `mutation($p: ID!, $i: ID!, $f: ID!, $o: String!) { updateProjectV2ItemFieldValue(input: {projectId: $p, itemId: $i, fieldId: $f, value: {singleSelectOptionId: $o}}) { projectV2Item { id } } }`
)

type config struct {
	Project struct {
		Number            int      `json:"number"`
		RepositoriesTopic string   `json:"repositories_topic"`
		Repositories      []string `json:"repositories"`
	} `json:"project"`
}

type project struct {
	id, statusField string
	options         map[string]string // Status option name to id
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
	proj, err := openProject(getenv, org, cfg.Project.Number)
	if err != nil {
		return err
	}

	var refused []string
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
	if len(refused) > 0 {
		return fmt.Errorf("GitHub refused:\n  %s", strings.Join(refused, "\n  "))
	}
	return nil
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
					Field  *struct {
						ID      string
						Options []struct{ ID, Name string }
					}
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
	var missing []string
	for _, name := range []string{inProgress, inReview} {
		if proj.options[name] == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("the Status of project %d has no option %s", number, strings.Join(missing, " or "))
	}
	return proj, nil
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
	if item.FieldValueByName != nil && item.FieldValueByName.Name == want {
		return nil
	}
	var set struct{}
	vars := map[string]any{"p": proj.id, "i": item.ID, "f": proj.statusField, "o": proj.options[want]}
	if err := graphQL(getenv, setMutation, vars, &set); err != nil {
		return err
	}
	fmt.Fprintf(out, "%s#%d is on the project with the Status %s\n", repo, p.Number, want)
	return nil
}
