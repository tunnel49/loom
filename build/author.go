package build

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
	"gopkg.in/yaml.v3"
)

// authorType is the Activity that checks who filed a Task in loom.
const authorType = "Check who filed the Task"

// splitAuthor is the user that GitHub names as the author of the Tasks that the flow split files with its job's token.
const splitAuthor = "github-actions[bot]"

// settingsFile is the file in loom's config that says whose Tasks start, beside those that split filed.
const settingsFile = "task-authors.yaml"

// TaskAuthors is the setting config/task-authors.yaml.
type TaskAuthors struct {
	Authors []string  // GitHub logins
	Since   time.Time // a Task filed before this starts whoever filed it
}

// readTaskAuthors reads and checks the setting in the directory dir. Any error names the file.
func readTaskAuthors(dir string) (TaskAuthors, error) { //nolint:gocognit // older than the limit
	name := "config/" + settingsFile
	fail := func(format string, args ...any) (TaskAuthors, error) {
		return TaskAuthors{}, fmt.Errorf("%s can't be used: %s", name, fmt.Sprintf(format, args...))
	}
	data, err := os.ReadFile(filepath.Join(dir, settingsFile))
	if err != nil {
		return fail("%v", err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return fail("%v", err)
	}
	if doc.Kind != yaml.DocumentNode || len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return fail("it isn't a mapping of keys to values")
	}
	var got TaskAuthors
	seen := map[string]bool{}
	m := doc.Content[0]
	for i := 0; i+1 < len(m.Content); i += 2 {
		key, value := m.Content[i], m.Content[i+1]
		if key.Kind != yaml.ScalarNode || seen[key.Value] {
			return fail("the key %q is not one key of its own", key.Value)
		}
		seen[key.Value] = true
		switch key.Value {
		case "authors":
			if value.Kind != yaml.SequenceNode || value.Tag != "!!seq" {
				return fail("authors isn't a list")
			}
			for _, item := range value.Content {
				if item.Kind != yaml.ScalarNode || item.Tag != "!!str" || strings.TrimSpace(item.Value) == "" {
					return fail("authors has an entry that isn't a login")
				}
				got.Authors = append(got.Authors, item.Value)
			}
		case "since":
			if value.Kind != yaml.ScalarNode || value.Tag != "!!timestamp" {
				return fail("since isn't a time")
			}
			t, err := time.Parse(time.RFC3339, value.Value)
			if err != nil {
				return fail("since isn't a time: %v", err)
			}
			got.Since = t
		default:
			return fail("it has the key %q, which it doesn't know", key.Value)
		}
	}
	for _, key := range []string{"authors", "since"} {
		if !seen[key] {
			return fail("it lacks the key %s", key)
		}
	}
	return got, nil
}

// CheckAuthor checks who filed the Task c. It gives the text to fail the flow with when the Task is not to be started,
// and nothing when it is. A Task in another repository is always started.
func (a *Activities) CheckAuthor(ctx context.Context, c Change) (string, error) {
	if !strings.EqualFold(c.Repository, discussRepository) {
		return "", nil
	}
	setting, err := readTaskAuthors(cmp.Or(a.Config, "../config"))
	if err != nil {
		return "", temporal.NewNonRetryableApplicationError(err.Error(), "NoSetting", nil)
	}
	var issue struct {
		CreatedAt string `json:"created_at"`
		User      *struct {
			Login string `json:"login"`
		} `json:"user"`
	}
	if err := a.GitHub.call(ctx, "GET", fmt.Sprintf("/repos/tunnel49/%s/issues/%d", c.Repository, c.Issue), nil, &issue); err != nil {
		return "", err
	}
	if issue.User == nil || issue.User.Login == "" {
		return "", temporal.NewNonRetryableApplicationError(fmt.Sprintf("GitHub doesn't say who filed %s", c), "NoAuthor", nil)
	}
	login := issue.User.Login
	if strings.EqualFold(login, splitAuthor) {
		return "", nil
	}
	for _, listed := range setting.Authors {
		if strings.EqualFold(login, listed) {
			return "", nil
		}
	}
	filed, err := time.Parse(time.RFC3339, issue.CreatedAt)
	if err != nil {
		return "", temporal.NewNonRetryableApplicationError(fmt.Sprintf("GitHub doesn't say when %s was filed: %q", c, issue.CreatedAt), "NoAuthor", nil)
	}
	if filed.Before(setting.Since) {
		return "", nil
	}
	return fmt.Sprintf("Nothing was started: %s was filed by `%s`, and the factory starts only Tasks that it made from a Story. "+
		"Say in a Story who this helps and start the flow `split` for it.", c, login), nil
}

// checkAuthor fails the flow when the Task c in loom isn't one that the factory starts.
func checkAuthor(ctx workflow.Context, c Change) error {
	if !strings.EqualFold(c.Repository, discussRepository) {
		return nil
	}
	var refused string
	checking := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Check who filed "+c.String())
	if err := workflow.ExecuteActivity(checking, authorType, c).Get(ctx, &refused); err != nil {
		if ctx.Err() != nil || temporal.IsCanceledError(err) {
			return err
		}
		return temporal.NewNonRetryableApplicationError("no step was started, since it can't be checked who filed the Task: "+Reason(err), "AuthorUnchecked", nil)
	}
	if refused != "" {
		return temporal.NewNonRetryableApplicationError(refused, "NotFromStory", nil)
	}
	return nil
}
