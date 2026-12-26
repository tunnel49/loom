package build

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// titleCache keeps the title that each flow found for its issue, so that a flow asks once and all its spans have the
// same title, also when the issue is renamed later or GitHub didn't answer. A title that changes shows from the next flow on.
type titleCache struct {
	mu     sync.Mutex
	titles map[string]string // by the flow's span ID; empty when GitHub gave none
	warned sync.Once
}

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

// withTitles gives spans with the title of their change's issue. The first request of a flow asks GitHub, and the others
// of the same flow have the same title. When GitHub doesn't give it, the spans have none, and the run page says so once.
func (a *Activities) withTitles(ctx context.Context, spans []Span) []Span {
	out := make([]Span, len(spans))
	copy(out, spans)
	c := &a.titles
	for i, s := range out {
		flow := s.Parent
		if s.Service == serviceFlow {
			flow = s.ID
		}
		if s.Change == "" || flow == "" {
			continue
		}
		c.mu.Lock()
		title, known := c.titles[flow]
		if !known {
			var err error
			if title, err = a.issueTitle(ctx, s.Change); err != nil {
				title = ""
				c.warned.Do(func() {
					if a.Grafana.Warn != nil {
						a.Grafana.Warn(a.Grafana.redact("Grafana gets no titles: " + err.Error()))
					}
				})
			}
			if c.titles == nil {
				c.titles = map[string]string{}
			}
			c.titles[flow] = title
		}
		c.mu.Unlock()
		out[i].Title = title
	}
	return out
}
