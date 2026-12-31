package pillars

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/github"
)

// Main scores the pillars for the week that ends at the argument that is an RFC 3339 time, or now when there is none, and
// prints the metrics and scores to stdout. With the argument --send it then sends them to Grafana, and only for the week that
// ends now. The exit code is 0 for scores, 1 when GitHub refused or couldn't be reached, and then stdout stays empty, or when
// Grafana didn't take the scores, and then they are printed all the same, and 2 when the arguments or the environment are
// wrong, before GitHub or Grafana is asked.
func Main(args []string, getenv func(string) string, now func() time.Time, stdout, stderr io.Writer) int {
	end := now()
	var sending bool
	var rest []string
	for _, a := range args {
		if a == "--send" {
			sending = true
		} else {
			rest = append(rest, a)
		}
	}
	args = rest
	switch {
	case len(args) > 1:
		fmt.Fprintln(stderr, "pillars: at most one argument, the end of the week, such as 2026-12-27T10:00:00Z, and --send")
		return 2
	case len(args) == 1:
		var err error
		if end, err = time.Parse(time.RFC3339, args[0]); err != nil {
			fmt.Fprintf(stderr, "pillars: the end of the week must be a time such as 2026-12-27T10:00:00Z, not %q\n", args[0])
			return 2
		}
	}
	end = end.UTC()
	if sending {
		if len(args) == 1 {
			fmt.Fprintln(stderr, "pillars: only the week that ends now can be sent, so --send takes no end of the week")
			return 2
		}
		var missing []string
		for _, name := range grafanaSettings {
			if getenv(name) == "" {
				missing = append(missing, name)
			}
		}
		if len(missing) > 0 {
			fmt.Fprintln(stderr, "pillars: to send, these settings are needed:", strings.Join(missing, ", "))
			return 2
		}
	}
	if getenv("GH_TOKEN") == "" || getenv("GITHUB_API_URL") == "" {
		fmt.Fprintln(stderr, "pillars: GH_TOKEN and GITHUB_API_URL are needed")
		return 2
	}
	allowed, err := factoryMayChange()
	if err != nil {
		fmt.Fprintln(stderr, "pillars:", err)
		return 2
	}
	start := end.AddDate(0, 0, -7)
	metrics, err := count(getenv, allowed, start, end)
	if err != nil {
		var unreachable *github.NotReached
		if errors.As(err, &unreachable) {
			fmt.Fprintln(stderr, "pillars: no scores:", err)
		} else {
			fmt.Fprintln(stderr, "pillars: no scores, GitHub refused:", err)
		}
		return 1
	}
	fmt.Fprint(stdout, render(start, end, metrics))
	if sending {
		if err := send(getenv, end, metrics); err != nil {
			fmt.Fprintln(stderr, "pillars: the scores were not sent:", err)
			return 1
		}
	}
	return 0
}

// The factory's definitions of the step implement, from the folder that the command is started in: definitionPath and
// config/sandbox/implement-<sandbox>.yaml in definitionsDir.
const (
	definitionPath = "config/sandbox/implement.yaml"
	definitionsDir = "config/sandbox"
)

// factoryMayChange reads which files the factory may change from every definition of the step implement, each as a function
// that matches the patterns of policy.allow as the factory checks a patch with them.
func factoryMayChange() ([]func(string) bool, error) {
	paths := []string{definitionPath}
	entries, err := os.ReadDir(definitionsDir)
	if err != nil {
		return nil, fmt.Errorf("%s is needed, and %s can't be listed, the command is started in the checkout's root: %w", definitionPath, definitionsDir, err)
	}
	for _, e := range entries {
		if name := e.Name(); strings.HasPrefix(name, "implement-") && strings.HasSuffix(name, ".yaml") {
			paths = append(paths, filepath.Join(definitionsDir, name))
		}
	}
	var allowed []func(string) bool
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("%s is needed, and the command is started in the checkout's root: %w", path, err)
		}
		d, err := definition.Parse(data)
		if err != nil {
			return nil, fmt.Errorf("%s is not a valid definition: %w", path, err)
		}
		if len(d.Policy.Allow) == 0 {
			return nil, fmt.Errorf("%s allows no file, policy.allow is empty", path)
		}
		allowed = append(allowed, d.Allowed)
	}
	return allowed, nil
}

// count reads the pull requests of the week and counts the metrics.
func count(getenv func(string) string, allowed []func(string) bool, start, end time.Time) ([]metric, error) { //nolint:gocognit // older than the limit
	var pulls []*pull
	for _, repo := range repositories {
		list, err := listPulls(getenv, repo, start, end)
		if err != nil {
			return nil, err
		}
		pulls = append(pulls, list...)
	}
	m := map[string]*metric{}
	var metrics []metric // in the order of the output
	for _, d := range metricDefs {
		metrics = append(metrics, metric{Pillar: d.Pillar, Name: d.Name, Counting: d.Counting})
	}
	for i := range metrics {
		m[metrics[i].Name] = &metrics[i]
	}
	add := func(name string, good bool) {
		m[name].All++
		if good {
			m[name].Good++
		}
	}
	var named [][]issueRef // for each merged pull request, the issues its text names
	for _, p := range pulls {
		byFactory := p.Author.rest() == factory
		design := byFactory && strings.HasPrefix(p.HeadRefName, "propose/")
		implement := byFactory && strings.HasPrefix(p.HeadRefName, "implement/")
		var code, may bool
		if p.merged() || implement {
			var err error
			if code, may, err = readFiles(getenv, p, allowed, p.merged()); err != nil {
				return nil, err
			}
		}
		if p.merged() {
			named = append(named, namedIssues(p.Repo, p.Body))
			approved, err := approvedByPerson(getenv, p)
			if err != nil {
				return nil, err
			}
			add(noApproval, !approved)
			if code {
				add(writesCode, byFactory)
				add(mayChange, may)
			}
		}
		if design || (implement && code) {
			held := false
			if p.merged() {
				var err error
				if held, err = onlyTheFactorys(getenv, p); err != nil {
					return nil, err
				}
			}
			if design {
				add(designsHold, held)
			} else {
				add(codeHolds, held)
			}
		}
	}
	var all []issueRef
	for _, refs := range named {
		all = append(all, refs...)
	}
	leads, err := leadToStory(getenv, all)
	if err != nil {
		return nil, err
	}
	for _, refs := range named {
		add(leadsToStory, func() bool {
			for _, r := range refs {
				if leads[r.key()] {
					return true
				}
			}
			return false
		}())
	}
	return metrics, nil
}
