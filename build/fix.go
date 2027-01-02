package build

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// fixLimit is how long the step fix may take.
const fixLimit = 2 * time.Hour

// fixType is the name of the Activity that finds the pull requests of the factory's for an issue.
const fixType = "Find the pull request to fix"

// FixPullRequest runs the step fix on the newest commit of the open pull request that the factory opened for a Task, and
// ends with links to the pull request and to the step's run. In a repository whose changes are reviewed, the reviewers then
// review the commit the step pushed, as they do in a build; what they find, or fail to, doesn't make it fail. It runs no other step. It fails when there isn't exactly one
// such pull request, and when the step doesn't succeed.
func FixPullRequest(ctx workflow.Context, c Change) (Built, error) {
	return traced(fixPullRequest, "fix")(ctx, c)
}

func fixPullRequest(ctx workflow.Context, c Change) (Built, error) {
	var a *Activities
	var found []PullRequest
	once := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy:         &temporal.RetryPolicy{MaximumAttempts: 1},
	})
	if err := workflow.ExecuteActivity(labelled(once, "Find the factory's pull request for "+c.String()), a.FactoryPullRequests, c).Get(ctx, &found); err != nil {
		if ctx.Err() != nil {
			return Built{}, err
		}
		return Built{}, temporal.NewNonRetryableApplicationError(
			"the open pull requests can't be listed: "+Reason(err), "PullRequestsUnread", nil)
	}
	switch len(found) {
	case 0:
		return Built{}, temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("%s has no open pull request of the factory's", c), "NoPullRequest", nil)
	case 1:
	default:
		var links []string
		for _, p := range found {
			links = append(links, p.url())
		}
		return Built{}, temporal.NewNonRetryableApplicationError(fmt.Sprintf(
			"%s has %d open pull requests of the factory's, and one has to be closed first: %s",
			c, len(found), strings.Join(links, ", ")), "TwoPullRequests", nil)
	}
	pr := found[0]
	// The flow fix goes by ## Code alone, whatever workflow was named (spec change-build).
	c.Workflow = ""
	sandbox, err := sandboxOf(ctx, c)
	if err != nil {
		return Built{}, err
	}
	step, err := runStep(ctx, Step{Name: "fix", Change: c, Sandbox: sandbox, Commit: pr.Commit, Pull: pr.Number, Link: pr.url()}, fixLimit,
		fmt.Sprintf("[Pull request %d](%s). ", pr.Number, pr.url()))
	if err != nil {
		if ctx.Err() != nil || temporal.IsCanceledError(err) {
			return Built{}, err
		}
		return Built{}, temporal.NewNonRetryableApplicationError(
			fmt.Sprintf("nothing was fixed in %s: %s", pr.url(), Reason(err)), "NothingFixed", nil)
	}
	trackerOf(ctx).flush(ctx)
	built := Built{Run: step.URL, PullRequest: pr.url()}
	if !slices.Contains(reviewed, c.Repository) {
		return built, nil
	}
	// The commit the step pushed, which its run hands on: not the one it began with.
	var pushed PullRequest
	reading := labelled(every(ctx, 15*time.Second, 2*time.Minute), "Read which commit the fix pushed")
	if err := workflow.ExecuteActivity(reading, a.OpenedPullRequest, step.ID).Get(ctx, &pushed); err != nil {
		return built.without(ctx, "the fix isn't reviewed, since the commit it pushed can't be read from the step's run", err)
	}
	pr.Commit = pushed.Commit
	return built.reviewed(ctx, c, pr, sandbox)
}

// FactoryPullRequests gives the open pull requests to main that the factory opened for the issue, from a branch of the
// repository itself, with the newest commit of each.
func (a *Activities) FactoryPullRequests(ctx context.Context, c Change) ([]PullRequest, error) {
	var list []struct {
		Number int `json:"number"`
		User   struct {
			Login string `json:"login"`
		} `json:"user"`
		Base struct {
			Ref string `json:"ref"`
		} `json:"base"`
		Head struct {
			Ref  string `json:"ref"`
			SHA  string `json:"sha"`
			Repo *struct {
				FullName string `json:"full_name"`
			} `json:"repo"`
		} `json:"head"`
	}
	full := "tunnel49/" + c.Repository
	if err := a.GitHub.call(ctx, "GET", "/repos/"+full+"/pulls?state=open&per_page=100", nil, &list); err != nil {
		return nil, err
	}
	var found []PullRequest
	for _, p := range list {
		if p.User.Login == finalizeBot && p.Base.Ref == "main" &&
			strings.HasPrefix(p.Head.Ref, fmt.Sprintf("implement/%d-", c.Issue)) &&
			p.Head.Repo != nil && p.Head.Repo.FullName == full {
			found = append(found, PullRequest{Repository: full, Number: p.Number, Commit: p.Head.SHA})
		}
	}
	return found, nil
}
