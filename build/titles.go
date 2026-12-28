package build

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

// issueTitle asks GitHub for the title of the issue of a change, such as "loom-e2e#41", in the owner's repositories.
func (a *Activities) issueTitle(ctx context.Context, change string) (string, error) {
	repo, number, ok := strings.Cut(change, "#")
	if !ok {
		return "", fmt.Errorf("the change %q has no issue", change)
	}
	owner, _, _ := strings.Cut(a.GitHub.Repository, "/")
	if end, ok := ctx.Deadline(); ok {
		// When GitHub doesn't answer, most of the Activity's time is left for Grafana.
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Until(end)/4)
		defer cancel()
	}
	var issue struct {
		Title string `json:"title"`
	}
	if err := a.GitHub.call(ctx, "GET", fmt.Sprintf("/repos/%s/%s/issues/%s", owner, repo, number), nil, &issue); err != nil {
		return "", err
	}
	return issue.Title, nil
}

// withTitle gives spans, which are of one flow, with the title of their change's issue, and that title. Only the flow's
// first request asks GitHub; the flow puts the answer in the others, so all its spans have the same title, also when the
// issue is renamed meanwhile or another job goes on with the flow. When GitHub doesn't give the title it is empty, and
// the run page says so once.
func (a *Activities) withTitle(ctx context.Context, spans []Span) ([]Span, *string) {
	if len(spans) == 0 || spans[0].Change == "" {
		return spans, nil
	}
	title := spans[0].Title
	if title == nil {
		found, err := a.issueTitle(ctx, spans[0].Change)
		if err != nil {
			a.untitled.Do(func() {
				if a.Grafana.Warn != nil {
					a.Grafana.Warn(a.Grafana.redact("Grafana gets no titles: " + err.Error()))
				}
			})
		}
		title = &found
	}
	out := slices.Clone(spans)
	for i := range out {
		out[i].Title = title
	}
	return out, title
}
