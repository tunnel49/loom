package build

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
	"gopkg.in/yaml.v3"
)

// workflowType is the Activity that finds the build workflow that takes a Task.
const workflowType = "Find the build workflow of the Task"

// workflowsFile is the file in loom's config that holds the settings of the build workflows.
const workflowsFile = "build-workflows.yaml"

// defaultKind is the kind of code of a Task whose issue says none.
const defaultKind = "go"

// Taken is what a build workflow's settings say it takes and where it runs.
type taken struct {
	Takes struct {
		Code []string `yaml:"code"`
	} `yaml:"takes"`
	Sandbox string `yaml:"sandbox"`
}

// readWorkflows reads and checks config/build-workflows.yaml in the directory dir. Any error names the file.
func readWorkflows(dir string) (map[string]taken, error) {
	fail := func(format string, args ...any) (map[string]taken, error) {
		return nil, fmt.Errorf("config/%s can't be used: %s", workflowsFile, fmt.Sprintf(format, args...))
	}
	data, err := os.ReadFile(filepath.Join(dir, workflowsFile))
	if err != nil {
		return fail("%v", err)
	}
	var all map[string]taken
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(&all); err != nil {
		return fail("%v", err)
	}
	for name, w := range all {
		if !changeName.MatchString(name) {
			return fail("the workflow %q isn't named like a change", name)
		}
		if w.Sandbox != "" && !changeName.MatchString(w.Sandbox) {
			return fail("the sandbox %q of %s isn't named like a change", w.Sandbox, name)
		}
		for _, kind := range w.Takes.Code {
			if !changeName.MatchString(kind) {
				return fail("the kind %q that %s takes isn't named like a change", kind, name)
			}
		}
	}
	return all, nil
}

// codeKind gives the kind of code that an issue's text names, on the first line under the heading ## Code. It gives go
// when there is no such heading or nothing stands under it, and fails when a line stands there that names no kind.
func codeKind(text string) (string, error) {
	line, _ := lineUnder(text, "## Code")
	if line == "" {
		return defaultKind, nil
	}
	kind, _ := namedUnder(text, "## Code")
	if kind == "" {
		return "", temporal.NewNonRetryableApplicationError(fmt.Sprintf(
			"the line %q under ## Code names no kind of code", line), "NoKind", nil)
	}
	return kind, nil
}

// FindWorkflow gives the sandbox of the build workflow that c names, or else of the one that takes the Task c, which is empty for a workflow that names none.
// It fails, without retrying, when no workflow takes the Task's kind of code, or two take the same.
func (a *Activities) FindWorkflow(ctx context.Context, c Change) (string, error) {
	all, err := readWorkflows(cmp.Or(a.Config, "../config"))
	if err != nil {
		return "", temporal.NewNonRetryableApplicationError(err.Error(), "NoSetting", nil)
	}
	names := slices.Sorted(maps.Keys(all))
	owner := map[string]string{}
	var kinds []string
	for _, name := range names {
		for _, kind := range all[name].Takes.Code {
			if first, twice := owner[kind]; twice && first != name {
				return "", temporal.NewNonRetryableApplicationError(fmt.Sprintf(
					"the build workflows %s and %s both take the kind of code %s", first, name, kind), "TwoWorkflows", nil)
			}
			if owner[kind] == "" {
				kinds = append(kinds, kind)
			}
			owner[kind] = name
		}
	}
	if c.Workflow != "" {
		w, ok := all[c.Workflow]
		if !ok {
			return "", temporal.NewNonRetryableApplicationError(fmt.Sprintf(
				"the build workflow %q was asked for, and loom has: %s", c.Workflow, strings.Join(names, ", ")), "NoSuchWorkflow", nil)
		}
		return w.Sandbox, nil
	}
	var issue struct {
		Body string `json:"body"`
	}
	if err := a.GitHub.call(ctx, "GET", fmt.Sprintf("/repos/tunnel49/%s/issues/%d", c.Repository, c.Issue), nil, &issue); err != nil {
		return "", err
	}
	kind, err := codeKind(issue.Body)
	if err != nil {
		return "", err
	}
	name, ok := owner[kind]
	if !ok {
		slices.Sort(kinds)
		return "", temporal.NewNonRetryableApplicationError(fmt.Sprintf(
			"no build workflow takes the kind of code %q; the kinds that are taken: %s", kind, strings.Join(kinds, ", ")), "NoWorkflow", nil)
	}
	return all[name].Sandbox, nil
}

// sandboxOf finds the sandbox that the steps implement and fix of the Task c run in, before they start.
func sandboxOf(ctx workflow.Context, c Change) (string, error) {
	var sandbox string
	reading := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Find the build workflow of "+c.String())
	if err := workflow.ExecuteActivity(reading, workflowType, c).Get(ctx, &sandbox); err != nil {
		if ctx.Err() != nil || temporal.IsCanceledError(err) {
			return "", err
		}
		var app *temporal.ApplicationError
		if errors.As(err, &app) && app.NonRetryable() {
			return "", err
		}
		return "", temporal.NewNonRetryableApplicationError(
			"the flow can't tell which build workflow takes the Task: "+Reason(err), "WorkflowUnread", nil)
	}
	return sandbox, nil
}
