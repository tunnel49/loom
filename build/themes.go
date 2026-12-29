package build

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
)

// serviceTheme is the service of the spans that say which Theme a step worked for.
const serviceTheme = "theme"

// themeRepositories are where the open Themes are, in the owner's repositories of the Activities' GitHub.
var themeRepositories = []string{"loom", "weave"}

// maxAbove is how many levels above an issue are followed, which keeps a loop of parents finite.
const maxAbove = 20

// theme is an open Theme, with the issues that its list names.
type theme struct {
	url    string // the Theme's own page, which tells it from another with the same title
	title  string // without "Theme: "
	issues map[string]bool
}

// themeSet is what GitHub said of the Themes for one change: the open ones, and which of them hold the change's issue.
type themeSet struct {
	themes []theme
	of     []theme // those that list the issue or an issue above it
	err    error
}

// themeCache keeps what GitHub gave for each change, so that a flow asks once, and has one warning when GitHub refuses.
type themeCache struct {
	mu     sync.Mutex
	sets   map[string]*themeSet
	warned sync.Once
}

var (
	issueLink = regexp.MustCompile(`^https://github\.com/([^/\s]+/[^/\s]+)/issues/(\d+)$`)
	listItem  = regexp.MustCompile(`^\s*[-*+]\s+\[[^\]]*\]\((\S+?)\)`)
)

// listed gives the issues that the text of a Theme lists under its heading "Issues": the first link of each list item,
// up to the next heading of that level or above. Smaller headings stay inside.
func listed(body string) map[string]bool {
	issues := map[string]bool{}
	inside := false
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimRight(line, " \t\r")
		if h := heading(line); h > 0 {
			if h <= 2 {
				inside = h == 2 && strings.TrimSpace(strings.TrimLeft(line, "#")) == "Issues"
			}
			continue
		}
		if !inside {
			continue
		}
		if m := listItem.FindStringSubmatch(line); m != nil {
			if l := issueLink.FindStringSubmatch(m[1]); l != nil {
				issues[l[1]+"#"+l[2]] = true
			}
		}
	}
	return issues
}

// heading gives the level of a Markdown heading line, or 0.
func heading(line string) int {
	n := len(line) - len(strings.TrimLeft(line, "#"))
	if n == 0 || n > 6 || len(line) == n || (line[n] != ' ' && line[n] != '\t') {
		return 0
	}
	return n
}

// openThemes asks GitHub for the open Themes of the owner's repositories.
func (g GitHub) openThemes(ctx context.Context, owner string) ([]theme, error) {
	var themes []theme
	for _, repo := range themeRepositories {
		for page := 1; ; page++ {
			var issues []struct {
				URL   string `json:"html_url"`
				Title string `json:"title"`
				Body  string `json:"body"`
			}
			path := fmt.Sprintf("/repos/%s/%s/issues?type=Theme&state=open&per_page=100&page=%d", owner, repo, page)
			if err := g.call(ctx, "GET", path, nil, &issues); err != nil {
				return nil, err
			}
			for _, i := range issues {
				themes = append(themes, theme{url: i.URL, title: strings.TrimPrefix(i.Title, "Theme: "), issues: listed(i.Body)})
			}
			if len(issues) < 100 {
				break
			}
		}
	}
	return themes, nil
}

// above gives the issue above one, as "owner/repo#number", and whether there is one.
func (g GitHub) above(ctx context.Context, issue string) (string, bool, error) {
	repo, number, _ := strings.Cut(issue, "#")
	var parent struct {
		URL string `json:"html_url"`
	}
	err := g.call(ctx, "GET", fmt.Sprintf("/repos/%s/issues/%s/parent", repo, number), nil, &parent)
	var bad *badAnswer
	if errors.As(err, &bad) && bad.status == http.StatusNotFound {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	m := issueLink.FindStringSubmatch(parent.URL)
	if m == nil {
		return "", false, fmt.Errorf("the issue above %s has the address %q", issue, parent.URL)
	}
	return m[1] + "#" + m[2], true, nil
}

// themesOf gives the Themes for a change, from GitHub or from what an earlier call found.
func (a *Activities) themesOf(ctx context.Context, change string) *themeSet {
	c := &a.themes
	c.mu.Lock()
	defer c.mu.Unlock()
	if s := c.sets[change]; s != nil {
		return s
	}
	s := &themeSet{}
	s.themes, s.err = a.lookUpThemes(ctx, change, s)
	if s.err != nil {
		return &themeSet{err: s.err} // not kept: the next step asks again
	}
	if c.sets == nil {
		c.sets = map[string]*themeSet{}
	}
	c.sets[change] = s
	return s
}

func (a *Activities) lookUpThemes(ctx context.Context, change string, s *themeSet) ([]theme, error) {
	owner, _, _ := strings.Cut(a.GitHub.Repository, "/")
	i := strings.LastIndex(change, "#")
	if i < 0 {
		return nil, fmt.Errorf("the change %q has no issue", change)
	}
	if end, ok := ctx.Deadline(); ok {
		// When GitHub doesn't answer, most of the Activity's time is left for Grafana.
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Until(end)/4)
		defer cancel()
	}
	themes, err := a.GitHub.openThemes(ctx, owner)
	if err != nil {
		return nil, err
	}
	issue := owner + "/" + change
	chain := []string{issue}
	for len(chain) <= maxAbove {
		up, ok, err := a.GitHub.above(ctx, chain[len(chain)-1])
		if err != nil {
			return nil, err
		}
		if !ok {
			break
		}
		chain = append(chain, up)
	}
	for _, t := range themes {
		for _, c := range chain {
			if t.issues[c] {
				s.of = append(s.of, t)
				break
			}
		}
	}
	return themes, nil
}

// withThemes gives spans with those of the Themes added: for each step, one for each Theme that holds its issue, or one
// without a Theme; and for the flow's end, one without length for each open Theme and one without a Theme. When GitHub
// can't say what the Themes are, the run page says so once, and spans are as they came.
func (a *Activities) withThemes(ctx context.Context, spans []Span) []Span {
	var wanted bool
	for _, s := range spans {
		wanted = wanted || s.Service == serviceStep || s.Service == serviceFlow
	}
	if !wanted {
		return spans
	}
	out := spans
	for _, s := range spans {
		if s.Service != serviceStep && s.Service != serviceFlow {
			continue
		}
		set := a.themesOf(ctx, s.Change)
		if set.err != nil {
			a.themes.warned.Do(func() {
				if a.Grafana.Warn != nil {
					a.Grafana.Warn(a.Grafana.redact("Grafana gets no Themes: " + set.err.Error()))
				}
			})
			return spans
		}
		flowID := s.ID
		if s.Service == serviceStep {
			flowID = s.Parent
			trace := digest(16, "themes ", flowID)
			base := Span{Service: serviceTheme, Name: s.Name, Trace: trace, Start: s.Start, End: s.End, Failed: s.Failed,
				Reason: s.Reason, Link: s.Link, Change: s.Change, Title: s.Title, At: s.Start.UnixMilli()}
			if len(set.of) == 0 {
				x := base
				x.ID = digest(8, "theme ", s.ID, "/")
				out = append(out, x)
			}
			for _, t := range set.of {
				x, title := base, t.title
				x.Theme, x.ID = &title, digest(8, "theme ", s.ID, "/", t.url)
				out = append(out, x)
			}
			continue
		}
		trace := digest(16, "themes ", flowID)
		idle := Span{Service: serviceTheme, Name: "idle", Trace: trace, Start: s.End, End: s.End, Change: s.Change, Title: s.Title}
		x := idle
		x.ID = digest(8, "idle ", flowID, "/")
		out = append(out, x)
		for _, t := range set.themes {
			x, title := idle, t.title
			x.Theme, x.ID = &title, digest(8, "idle ", flowID, "/", t.url)
			out = append(out, x)
		}
	}
	return out
}
