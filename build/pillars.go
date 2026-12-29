package build

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"
)

// servicePillar is the service of the spans that say which principle a step worked for. GitHub's field and Grafana's scores
// call a principle a pillar.
const servicePillar = "pillar"

// pillars are the nine principles, in their order, as Grafana's pillar_score names them. build is a module of its own and
// can't use internal/pillars.
var pillars = [9]string{
	"Expand span and batch by improving the machinery",
	"Hand over goals, not tasks",
	"The agent sees and acts wherever a human can",
	"Fix the machinery, not the output",
	"Define and enforce the qualities you care about",
	"The agent isn't done until the checks pass",
	"Value flows faster as span and batch grow",
	"Humans spend their time on problems, not on reviewing",
	"No human reads or writes code",
}

// pillarSpelling is how the field in GitHub spells a name that Grafana's scores spell otherwise.
var pillarSpelling = map[string]string{
	"Humans spend their time on problems, not reviewing": pillars[7],
}

// pillarPosition gives the position, 1 to 9, of a name that is one of the nine, or 0.
func pillarPosition(name string) int {
	for i, p := range pillars {
		if p == name {
			return i + 1
		}
	}
	return 0
}

// pillarSet is what GitHub said of the principle for one change.
type pillarSet struct {
	name  string // empty when no issue has one
	found bool
	err   error
}

// pillarCache keeps what GitHub gave for each change, so that a flow asks once, and has one warning when GitHub refuses.
type pillarCache struct {
	mu     sync.Mutex
	sets   map[string]*pillarSet
	warned sync.Once
}

// pillarOf gives the principle of one issue, and whether its field Pillar has a value.
func (g GitHub) pillarOf(ctx context.Context, issue string) (string, bool, error) {
	repo, number, _ := strings.Cut(issue, "#")
	var values []struct {
		Name   string `json:"issue_field_name"`
		Option *struct {
			Name string `json:"name"`
		} `json:"single_select_option"`
	}
	if err := g.call(ctx, "GET", fmt.Sprintf("/repos/%s/issues/%s/issue-field-values", repo, number), nil, &values); err != nil {
		return "", false, err
	}
	for _, v := range values {
		if v.Name == "Pillar" && v.Option != nil && v.Option.Name != "" {
			if s, ok := pillarSpelling[v.Option.Name]; ok {
				return s, true, nil
			}
			return v.Option.Name, true, nil
		}
	}
	return "", false, nil
}

// pillarFor gives the principle for a change, from GitHub or from what an earlier call found.
func (a *Activities) pillarFor(ctx context.Context, change string) *pillarSet {
	c := &a.pillars
	c.mu.Lock()
	defer c.mu.Unlock()
	if s := c.sets[change]; s != nil {
		return s
	}
	s := a.lookUpPillar(ctx, change)
	if s.err != nil {
		return s // not kept: the next step asks again
	}
	if c.sets == nil {
		c.sets = map[string]*pillarSet{}
	}
	c.sets[change] = s
	return s
}

func (a *Activities) lookUpPillar(ctx context.Context, change string) *pillarSet {
	owner, _, _ := strings.Cut(a.GitHub.Repository, "/")
	if !strings.Contains(change, "#") {
		return &pillarSet{err: fmt.Errorf("the change %q has no issue", change)}
	}
	if end, ok := ctx.Deadline(); ok {
		// When GitHub doesn't answer, most of the Activity's time is left for Grafana.
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Until(end)/4)
		defer cancel()
	}
	issue := owner + "/" + change
	for level := 0; ; level++ {
		name, ok, err := a.GitHub.pillarOf(ctx, issue)
		if err != nil {
			return &pillarSet{err: err}
		}
		if ok {
			return &pillarSet{name: name, found: true}
		}
		if level >= maxAbove {
			return &pillarSet{}
		}
		up, ok, err := a.GitHub.above(ctx, issue)
		if err != nil {
			return &pillarSet{err: err}
		}
		if !ok {
			return &pillarSet{}
		}
		issue = up
	}
}

// withPillars gives spans with those of the principles added: for each step, one that names its principle or says there is
// none; and for the flow's end, one without length for each of the nine. When GitHub can't say what the principle is, the run
// page says so once, and the steps get none; the spans without length are sent all the same.
func (a *Activities) withPillars(ctx context.Context, spans []Span) []Span {
	out := spans
	failed := false
	for _, s := range spans {
		switch s.Service {
		case serviceFlow:
			trace := digest(16, "pillars ", s.ID)
			for i, name := range pillars {
				n := name
				out = append(out, Span{Service: servicePillar, Name: "idle", Trace: trace, ID: digest(8, "pillar idle ", s.ID, "/", i+1),
					Start: s.End, End: s.End, Change: s.Change, Title: s.Title, Pillar: &n, Position: i + 1})
			}
		case serviceStep:
			if failed {
				continue
			}
			set := a.pillarFor(ctx, s.Change)
			if set.err != nil {
				failed = true
				a.pillars.warned.Do(func() {
					if a.Grafana.Warn != nil {
						a.Grafana.Warn(a.Grafana.redact("Grafana gets no principles: " + set.err.Error()))
					}
				})
				continue
			}
			x := Span{Service: servicePillar, Name: s.Name, Trace: digest(16, "pillars ", s.Parent), ID: digest(8, "pillar ", s.ID),
				Start: s.Start, End: s.End, Failed: s.Failed, Reason: s.Reason, Link: s.Link, Change: s.Change, Title: s.Title}
			if set.found {
				n := set.name
				x.Pillar, x.Position = &n, pillarPosition(n)
			}
			out = append(out, x)
		}
	}
	return out
}
