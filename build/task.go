package build

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// phaseType is the Activity that finds out which phase of a Task is due.
const phaseType = "Find the phase that is due"

// The phases of a Task, as a Phase gives them. None means that nothing is due.
const (
	phasePropose = "propose"
	phaseBuild   = "build"
)

// Phase says which phase of a Task is due and, when none is, why, with the addresses of what the Task waits for.
type Phase struct {
	Due string // phasePropose, phaseBuild or empty
	Why string // set when Due is empty
}

// finalizeBot opens the pull requests of the factory's steps.
const finalizeBot = "tunnel49-loom-finalize[bot]"

// WorkOnTask finds out which phase of an active Task is due and does it, as the flow propose or the flow build does.
// When nothing is due it starts no step, and succeeds with the reason. It never sets or removes a label.
func WorkOnTask(ctx workflow.Context, c Change) (Built, error) {
	var phase Phase
	reading := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Find which phase of the Task is due")
	if err := workflow.ExecuteActivity(reading, phaseType, c).Get(ctx, &phase); err != nil {
		if ctx.Err() != nil || temporal.IsCanceledError(err) {
			return Built{}, err
		}
		var app *temporal.ApplicationError
		if errors.As(err, &app) && app.NonRetryable() {
			return Built{}, err
		}
		return Built{}, temporal.NewNonRetryableApplicationError(
			"the flow can't tell which phase is due: "+Reason(err), "PhaseUnread", nil)
	}
	if phase.Due != "" {
		// Only an open, active Task gets here: ask who filed it before a step is started.
		if err := checkAuthor(ctx, c); err != nil {
			return Built{}, err
		}
	}
	switch phase.Due {
	case phasePropose:
		return traced(proposeChange, "propose")(ctx, c)
	case phaseBuild:
		return traced(buildChange, building)(ctx, c)
	}
	return Built{Nothing: phase.Why}, nil
}

// changeNamed gives the name of the OpenSpec change that an issue's text names, on the first line under the
// heading ## Change, and whether there is such a heading. It is a copy of the one in internal/prepare/change.go.
func changeNamed(text string) (string, bool) {
	under := false
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if under && line != "" {
			if strings.HasPrefix(line, "#") {
				break
			}
			return strings.Trim(line, "`"), true
		}
		under = under || line == "## Change"
	}
	return "", under
}

// changeName is how OpenSpec names a change. It is a copy of ChangeName in internal/definition/definition.go.
var changeName = regexp.MustCompile("^[a-z][a-z0-9]*(-[a-z0-9]+)*$")

// archived says whether folder is how the change name is called once it is archived: the date, then the name.
func archived(folder, name string) bool {
	if len(folder) < 11 || folder[10] != '-' {
		return false
	}
	if _, err := time.Parse(time.DateOnly, folder[:10]); err != nil {
		return false
	}
	return folder[11:] == name
}

// FindPhase finds out which phase of the Task c is due, from what GitHub says of it.
func (a *Activities) FindPhase(ctx context.Context, c Change) (Phase, error) {
	g := a.GitHub
	repo := "/repos/tunnel49/" + c.Repository
	var issue struct {
		State  string `json:"state"`
		Body   string `json:"body"`
		Number int    `json:"number"`
		Type   *struct {
			Name string `json:"name"`
		} `json:"type"`
		Labels []struct {
			Name string `json:"name"`
		} `json:"labels"`
	}
	if err := g.call(ctx, "GET", fmt.Sprintf("%s/issues/%d", repo, c.Issue), nil, &issue); err != nil {
		return Phase{}, err
	}
	switch {
	case issue.State != "open":
		return Phase{Why: "the issue is closed"}, nil
	case !slices.ContainsFunc(issue.Labels, func(l struct {
		Name string `json:"name"`
	}) bool {
		return l.Name == "loom:active"
	}):
		return Phase{Why: "the Task isn't active: it lacks the label loom:active"}, nil
	case issue.Type == nil || issue.Type.Name != "Task":
		return Phase{Why: "the flow works on Tasks only"}, nil
	}
	name, ok := changeNamed(issue.Body)
	if !ok || name == "" {
		return Phase{}, temporal.NewNonRetryableApplicationError("the Task names no change: its text has no heading ## Change with a name", "NoChange", nil)
	}
	if !changeName.MatchString(name) || name == "archive" { // the folder of all archived changes
		return Phase{}, temporal.NewNonRetryableApplicationError(fmt.Sprintf("the Task names no change: %q isn't the name of one", name), "NoChange", nil)
	}

	// A pull request of the factory for either phase of this Task, which waits for a person.
	for page := 1; ; page++ {
		var pulls []struct {
			URL  string `json:"html_url"`
			User struct {
				Login string `json:"login"`
			} `json:"user"`
			Head struct {
				Ref string `json:"ref"`
			} `json:"head"`
		}
		if err := g.call(ctx, "GET", fmt.Sprintf("%s/pulls?state=open&per_page=100&page=%d", repo, page), nil, &pulls); err != nil {
			return Phase{}, err
		}
		for _, p := range pulls {
			for _, step := range []string{"propose", "implement"} {
				if p.User.Login == finalizeBot && strings.HasPrefix(p.Head.Ref, fmt.Sprintf("%s/%d-", step, c.Issue)) {
					return Phase{Why: fmt.Sprintf("the pull request of the step %s is open: %s", step, p.URL)}, nil
				}
			}
		}
		if len(pulls) < 100 {
			break
		}
	}

	onMain, err := a.folders(ctx, repo+"/contents/openspec/changes/archive")
	if err != nil {
		return Phase{}, err
	}
	if slices.ContainsFunc(onMain, func(f string) bool { return archived(f, name) }) {
		return Phase{Why: fmt.Sprintf("the change %s is built: it is in the archive", name)}, nil
	}
	changes, err := a.folders(ctx, repo+"/contents/openspec/changes")
	if err != nil {
		return Phase{}, err
	}
	if !slices.Contains(changes, name) {
		return Phase{Due: phasePropose}, nil
	}

	var blockers []string
	for page := 1; ; page++ {
		var blocking []struct {
			State string `json:"state"`
			URL   string `json:"html_url"`
		}
		path := fmt.Sprintf("%s/issues/%d/dependencies/blocked_by?per_page=100&page=%d", repo, c.Issue, page)
		if err := g.call(ctx, "GET", path, nil, &blocking); err != nil {
			return Phase{}, err
		}
		for _, b := range blocking {
			if b.State == "open" {
				blockers = append(blockers, b.URL)
			}
		}
		if len(blocking) < 100 {
			break
		}
	}
	if len(blockers) > 0 {
		return Phase{Why: "the change is approved, and the Task waits for the open issues that block it: " + strings.Join(blockers, ", ")}, nil
	}
	return Phase{Due: phaseBuild}, nil
}

// folders gives the names of the folders in a directory of the repository's main. A directory that isn't there has none.
func (a *Activities) folders(ctx context.Context, path string) ([]string, error) {
	data, err := a.GitHub.send(ctx, "GET", path+"?ref=main", nil)
	var answer *badAnswer
	if errors.As(err, &answer) && answer.status == 404 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var entries []struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var names []string
	for _, e := range entries {
		if e.Type == "dir" {
			names = append(names, e.Name)
		}
	}
	return names, nil
}

// sandboxNamed gives the name of the sandbox that an issue's text names, on the first line under the heading ## Sandbox,
// with or without backticks, and whether there is such a heading.
func sandboxNamed(text string) (string, bool) {
	under := false
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if under && line != "" {
			if strings.HasPrefix(line, "#") {
				break
			}
			return strings.Trim(line, "`"), true
		}
		under = under || line == "## Sandbox"
	}
	return "", under
}

// TaskSandbox gives the sandbox that the Task's issue names, empty when it names none. A name that has not the form
// of a change's name fails for good, since the jobs would refuse it.
func (a *Activities) TaskSandbox(ctx context.Context, c Change) (string, error) {
	var issue struct {
		Body string `json:"body"`
	}
	if err := a.GitHub.call(ctx, "GET", fmt.Sprintf("/repos/tunnel49/%s/issues/%d", c.Repository, c.Issue), nil, &issue); err != nil {
		return "", err
	}
	name, _ := sandboxNamed(issue.Body)
	if name != "" && !changeName.MatchString(name) {
		return "", temporal.NewNonRetryableApplicationError(fmt.Sprintf("%q is not the name of a sandbox", name), "NoSandbox", nil)
	}
	return name, nil
}

// sandboxOf reads the sandbox that the Task c names, before the step implement or fix is started in it.
func sandboxOf(ctx workflow.Context, c Change) (string, error) {
	var name string
	reading := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Read the sandbox of "+c.String())
	if err := workflow.ExecuteActivity(reading, sandboxType, c).Get(ctx, &name); err != nil {
		if ctx.Err() != nil || temporal.IsCanceledError(err) {
			return "", err
		}
		var app *temporal.ApplicationError
		if errors.As(err, &app) && app.NonRetryable() {
			return "", err
		}
		return "", temporal.NewNonRetryableApplicationError("no step was started, since the Task's sandbox can't be read: "+Reason(err), "SandboxUnread", nil)
	}
	return name, nil
}
