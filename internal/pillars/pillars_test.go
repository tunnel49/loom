package pillars //nolint:testpackage // it tests what the package keeps to itself

import (
	"fmt"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/specrun"
)

// TestSpec runs the spec pillar-scores, with the change score-the-pillars-from-pull-requests that adds it and the change
// the-pillars-are-the-nine-principles and the-pillar-scores-go-to-grafana and score-changes-the-factory-may-make
// and score-files-of-any-implement-definition.
func TestSpec(t *testing.T) {
	specrun.Test(t, "../../openspec/specs/pillar-scores/spec.md", func() specrun.Steps { return steps(t) },
		"score-the-pillars-from-pull-requests", "the-pillars-are-the-nine-principles", "the-pillar-scores-go-to-grafana",
		"score-changes-the-factory-may-make", "score-files-of-any-implement-definition")
}

// steps are the definitions of the sentences about the pillars (openspec/specs/glossary.md).
func steps(t *testing.T) specrun.Steps {
	w := newWorld()
	var out outcome
	var sentAt string // the time of the run that sent
	pull := func(key string) (*testPull, error) {
		if p := w.pull(key); p != nil {
			return p, nil
		}
		return nil, fmt.Errorf("the scenario hasn't described the pull request %s", key)
	}
	merged := func(merged bool) func(specrun.Step) error {
		return func(s specrun.Step) error {
			if w.pull(s.Args[0]) != nil {
				return fmt.Errorf("the pull request %s is described twice", s.Args[0])
			}
			w.add(s.Args[0], merged, s.Args[1])
			return nil
		}
	}
	succeeded := func() error {
		if out.code != 0 {
			return fmt.Errorf("exit code %d, error %q", out.code, out.stderr)
		}
		return nil
	}
	return specrun.Steps{
		"the step {} is defined as:": func(s specrun.Step) error {
			if name, ok := strings.CutPrefix(s.Args[0], "implement-"); ok {
				if w.others == nil {
					w.others = map[string]string{}
				}
				w.others[name] = s.Block
				return nil
			}
			if s.Args[0] != "implement" {
				return fmt.Errorf("only the step implement is read, not %q", s.Args[0])
			}
			w.definition = &s.Block
			return nil
		},
		"the pull request {} was merged at {}":                 merged(true),
		"the pull request {} was closed without a merge at {}": merged(false),
		"{} opened the pull request {} from the branch {}": func(s specrun.Step) error {
			p, err := pull(s.Args[1])
			if err != nil {
				return err
			}
			p.author, p.branch = s.Args[0], s.Args[2]
			p.commits[0].author = s.Args[0]
			return nil
		},
		"the pull request {} changed the files:": func(s specrun.Step) error {
			p, err := pull(s.Args[0])
			if err != nil {
				return err
			}
			p.files = strings.Split(strings.TrimSuffix(s.Block, "\n"), "\n")
			return nil
		},
		"the pull request {} also has a commit by {}": func(s specrun.Step) error {
			p, err := pull(s.Args[0])
			if err != nil {
				return err
			}
			p.commits = append(p.commits, testCommit{s.Args[1], 1})
			return nil
		},
		"{} merged main into the pull request {}": func(s specrun.Step) error {
			p, err := pull(s.Args[1])
			if err != nil {
				return err
			}
			p.commits = append(p.commits, testCommit{s.Args[0], 2})
			return nil
		},
		"{} gave the pull request {} a review that is now {}": func(s specrun.Step) error {
			p, err := pull(s.Args[1])
			if err != nil {
				return err
			}
			p.reviews = append(p.reviews, testReview{s.Args[0], s.Args[2]})
			return nil
		},
		"the text of the pull request {} has the line {}": func(s specrun.Step) error {
			p, err := pull(s.Args[0])
			if err != nil {
				return err
			}
			p.lines = append(p.lines, s.Args[1])
			return nil
		},
		"the issue {} is a {}": func(s specrun.Step) error {
			if w.issues[s.Args[0]] == nil {
				w.issues[s.Args[0]] = &testIssue{}
			}
			w.issues[s.Args[0]].typ = s.Args[1]
			return nil
		},
		"the issue {} is under {}": func(s specrun.Step) error {
			if w.issues[s.Args[0]] == nil {
				return fmt.Errorf("the scenario hasn't described the issue %s", s.Args[0])
			}
			w.issues[s.Args[0]].parent = s.Args[1]
			return nil
		},
		"there are {} more pull requests like {}": func(s specrun.Step) error {
			n, err := strconv.Atoi(s.Args[0])
			if err != nil {
				return err
			}
			p, err := pull(s.Args[1])
			if err != nil {
				return err
			}
			w.more(n, p)
			return nil
		},
		"GitHub refuses every request after the first {} and says {}": func(s specrun.Step) error {
			n, err := strconv.Atoi(s.Args[0])
			w.refuseAfter, w.refusal = n, s.Args[1]
			return err
		},
		"the pillars are scored for the week that ends at {}": func(s specrun.Step) error {
			out = w.run(t, "2027-01-01T00:00:00Z", s.Args[0])
			return nil
		},
		"the pillars are scored and sent at {}": func(s specrun.Step) error {
			sentAt = s.Args[0]
			out = w.run(t, s.Args[0], "--send")
			return nil
		},
		"the pillars are scored and sent for the week that ends at {}": func(s specrun.Step) error {
			sentAt = "2027-01-01T00:00:00Z"
			out = w.run(t, sentAt, "--send", s.Args[0])
			return nil
		},
		"the metric {} is now counted in the way {}": func(s specrun.Step) error {
			n, err := strconv.Atoi(s.Args[1])
			if err != nil {
				return err
			}
			for i := range metricDefs {
				if metricDefs[i].Name == s.Args[0] {
					old := metricDefs[i].Counting
					metricDefs[i].Counting = n
					t.Cleanup(func() { metricDefs[i].Counting = old })
					return nil
				}
			}
			return fmt.Errorf("no metric %q", s.Args[0])
		},
		"Grafana answers with the status {} and the body {}": func(s specrun.Step) error {
			n, err := strconv.Atoi(s.Args[0])
			w.grafana.status, w.grafana.body = n, s.Args[1]
			return err
		},
		"Grafana can't be reached": func(s specrun.Step) error {
			w.grafana.down = true
			return nil
		},
		"the setting {} is missing": func(s specrun.Step) error {
			w.grafana.missing = append(w.grafana.missing, s.Args[0])
			return nil
		},
		"Grafana gets {} good cases of {} and the score {} for the metric {}": func(s specrun.Step) error {
			return w.grafana.gets(s.Args[3], sentAt, map[string]string{"pillar_metric_good_cases": s.Args[0],
				"pillar_metric_all_cases": s.Args[1], "pillar_metric_score": s.Args[2]})
		},
		"Grafana gets {} good cases of {} and no score for the metric {}": func(s specrun.Step) error {
			return w.grafana.gets(s.Args[2], sentAt, map[string]string{"pillar_metric_good_cases": s.Args[0],
				"pillar_metric_all_cases": s.Args[1], "pillar_metric_score": ""})
		},
		"Grafana gets the score {} for the pillar {}": func(s specrun.Step) error {
			return w.grafana.pillarGets(s.Args[1], sentAt, s.Args[0])
		},
		"Grafana gets no score for the pillar {}": func(s specrun.Step) error {
			return w.grafana.pillarGets(s.Args[0], sentAt, "")
		},
		"Grafana gets the way of counting {} for the metric {}": func(s specrun.Step) error {
			return w.grafana.counting(s.Args[1], s.Args[0])
		},
		"Grafana gets nothing": func(s specrun.Step) error {
			if n := len(w.grafana.requests()); n != 0 {
				return fmt.Errorf("Grafana got %d requests", n)
			}
			return nil
		},
		"the sending fails and says {}": func(s specrun.Step) error {
			plain := w.run(t, sentAt, sentAt)
			if out.code != 1 || out.stdout != plain.stdout || plain.code != 0 || !strings.Contains(out.stderr, s.Args[0]) {
				return fmt.Errorf("exit code %d, output %q, error %q; want 1, the printed scores %q, and %q", out.code, out.stdout, out.stderr, plain.stdout, s.Args[0])
			}
			return nil
		},
		"the scoring is refused and says {}": func(s specrun.Step) error {
			if out.code != 2 || out.stdout != "" || !strings.Contains(out.stderr, s.Args[0]) {
				return fmt.Errorf("exit code %d, output %q, error %q; want 2, none, and %q", out.code, out.stdout, out.stderr, s.Args[0])
			}
			return nil
		},
		"nothing that is printed holds {}": func(s specrun.Step) error {
			if strings.Contains(out.stdout, s.Args[0]) || strings.Contains(out.stderr, s.Args[0]) {
				return fmt.Errorf("the output or the error holds %q: %q", s.Args[0], out.stderr)
			}
			return nil
		},
		"the metric {} has {} good cases of {}, the share {} and the score {}": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			got, ok := out.metricRow(s.Args[0])
			if want := s.Args[1:]; !ok || !slices.Equal(got, want) {
				return fmt.Errorf("the metric %q is %q, want %q:\n%s", s.Args[0], got, want, out.stdout)
			}
			return nil
		},
		"the metric {} has {} good cases of {} and isn't measured": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			got, ok := out.metricRow(s.Args[0])
			if want := []string{s.Args[1], s.Args[2], "–", "not measured, fewer than 5 cases"}; !ok || !slices.Equal(got, want) {
				return fmt.Errorf("the metric %q is %q, want %q:\n%s", s.Args[0], got, want, out.stdout)
			}
			return nil
		},
		"the pillar {} has the score {}": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			if got, ok := out.pillarCell(s.Args[0]); !ok || got != s.Args[1] {
				return fmt.Errorf("the pillar %q has %q, want %q:\n%s", s.Args[0], got, s.Args[1], out.stdout)
			}
			return nil
		},
		"the pillar {} has no score": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			if got, ok := out.pillarCell(s.Args[0]); !ok || !strings.HasPrefix(got, "none, ") {
				return fmt.Errorf("the pillar %q has %q, want none:\n%s", s.Args[0], got, out.stdout)
			}
			return nil
		},
		"the pillars are shown in this order:": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			want := strings.Split(strings.TrimSuffix(s.Block, "\n"), "\n")
			if got := out.pillarNames(); !slices.Equal(got, want) {
				return fmt.Errorf("the pillars are %q, want %q:\n%s", got, want, out.stdout)
			}
			return nil
		},
		"the score of the pillar {} rests on {} measured metrics": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			if got, ok := out.pillarMeasured(s.Args[0]); !ok || got != s.Args[1] {
				return fmt.Errorf("beside the pillar %q stands %q, want %q:\n%s", s.Args[0], got, s.Args[1], out.stdout)
			}
			return nil
		},
		"the score of the pillar {} rests on one metric only": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			const want = "1, the score rests on one metric only"
			if got, ok := out.pillarMeasured(s.Args[0]); !ok || got != want {
				return fmt.Errorf("beside the pillar %q stands %q, want %q:\n%s", s.Args[0], got, want, out.stdout)
			}
			return nil
		},
		"the scoring fails, gives no score and says {}": func(s specrun.Step) error {
			if out.code != 1 || out.stdout != "" || !strings.Contains(out.stderr, s.Args[0]) {
				return fmt.Errorf("exit code %d, output %q, error %q; want 1, none, and %q", out.code, out.stdout, out.stderr, s.Args[0])
			}
			return nil
		},
		"GitHub was asked at most {} times": func(s specrun.Step) error {
			n, err := strconv.Atoi(s.Args[0])
			if got := w.asked.Load(); err == nil && got > int64(n) {
				return fmt.Errorf("GitHub was asked %d times", got)
			}
			return err
		},
	}
}

// metricOf runs the command and gives the counts of the metric: good cases and all cases.
func metricOf(t *testing.T, o outcome, name string) (good, all string) {
	t.Helper()
	if o.code != 0 {
		t.Fatalf("exit code %d, error %q", o.code, o.stderr)
	}
	row, ok := o.metricRow(name)
	if !ok {
		t.Fatalf("no row for %q:\n%s", name, o.stdout)
	}
	return row[0], row[1]
}

const weekEnd = "2026-12-27T10:00:00Z"

// Scenario: The edges of the week (spec pillar-scores), also with a pull request of the week that was updated after its end,
// one merged before the week and updated in it, and one that is open.
func TestWeekIgnoresWhatIsOutsideIt(t *testing.T) {
	w := newWorld()
	w.add("loom#1", true, "2026-12-26T09:00:00Z").updated = mustTime("2026-12-29T00:00:00Z") // updated after the end, still counts
	w.add("loom#2", true, "2026-12-19T00:00:00Z").updated = mustTime("2026-12-24T00:00:00Z")
	w.add("loom#3", true, "2026-12-26T09:00:00Z").open = true
	w.add("loom#4", false, "2026-12-26T10:00:00Z")
	o := w.run(t, "2027-01-01T00:00:00Z", weekEnd)
	if good, all := metricOf(t, o, noApproval); good != "1" || all != "1" {
		t.Errorf("%s has %s of %s, want 1 of 1 (only the first is merged, in the week):\n%s", noApproval, good, all, o.stdout)
	}
}

// Scenario: More than GitHub gives at once (spec pillar-scores), also for a pull request whose 101st file is its only code,
// whose 101st review is its only approval, and whose 101st commit is its only one by someone else.
func TestListsOfMoreThanAPage(t *testing.T) {
	w := newWorld()
	p := w.add("loom#1", true, "2026-12-26T09:00:00Z")
	p.author, p.branch, p.commits[0].author = factory, "implement/7-count", factory
	p.files = nil
	for i := range 100 {
		p.files = append(p.files, fmt.Sprintf("docs/%d.md", i))
	}
	p.files = append(p.files, "internal/count/count.go")
	for range 100 {
		p.reviews = append(p.reviews, testReview{"ada", "COMMENTED"})
		p.commits = append(p.commits, testCommit{factory, 1})
	}
	p.reviews = append(p.reviews, testReview{"ada", "APPROVED"})
	p.commits = append(p.commits[:100], testCommit{"ada", 1}) // 101 commits, the last by someone else
	o := w.run(t, "2027-01-01T00:00:00Z", weekEnd)
	for name, want := range map[string][2]string{writesCode: {"1", "1"}, noApproval: {"0", "1"}, codeHolds: {"0", "1"}} {
		if good, all := metricOf(t, o, name); good != want[0] || all != want[1] {
			t.Errorf("%s has %s of %s, want %s of %s", name, good, all, want[0], want[1])
		}
	}
}

// Scenario: More than GitHub gives at once (spec pillar-scores), also for a week with more pull requests than one page.
func TestPagesOfPullRequestsAreAllRead(t *testing.T) {
	w := newWorld()
	w.more(120, w.add("loom#1", true, "2026-12-26T09:00:00Z"))
	// Older than the week, so the list ends there.
	w.more(60, w.add("loom#2", true, "2026-12-01T09:00:00Z"))
	o := w.run(t, "2027-01-01T00:00:00Z", weekEnd)
	if good, all := metricOf(t, o, noApproval); good != "121" || all != "121" {
		t.Errorf("%s has %s of %s, want 121 of 121", noApproval, good, all)
	}
	if got := w.lists.Load(); got > 5+3 { // one list for each of the other repositories, three pages for loom
		t.Errorf("asked for %d lists, want the old pull requests left unread", got)
	}
}

// Scenario: The edges of the week (spec pillar-scores), with the end left out and one that isn't a time.
func TestEndOfTheWeek(t *testing.T) {
	w := newWorld()
	w.add("loom#1", true, "2026-12-26T09:00:00Z")
	w.add("loom#2", true, "2026-12-29T09:00:00Z") // after the week that ends on the 27th, inside the one that ends on the 30th
	w.add("loom#3", true, "2026-12-19T09:00:00Z") // before both
	url := w.serve(t)
	o := runAt(t, url, "2026-12-30T00:00:00Z")
	if good, all := metricOf(t, o, noApproval); good != "2" || all != "2" {
		t.Errorf("without an end: %s of %s, want 2 of 2", good, all)
	}
	if !strings.HasPrefix(o.stdout, "The pillars from 2026-12-23 00:00 to 2026-12-30 00:00 UTC\n") {
		t.Errorf("heading = %q", o.stdout)
	}
	before := w.asked.Load()
	for _, end := range []string{"yesterday", "2026-12-27", "2026-12-27T10:00:00", ""} {
		if o := runAt(t, url, "2026-12-30T00:00:00Z", end); o.code != 2 || o.stdout != "" || !strings.Contains(o.stderr, "end of the week") {
			t.Errorf("end %q: exit code %d, output %q, error %q", end, o.code, o.stdout, o.stderr)
		}
	}
	if o := runAt(t, url, "2026-12-30T00:00:00Z", weekEnd, "more"); o.code != 2 {
		t.Errorf("two arguments: exit code %d", o.code)
	}
	if got := w.asked.Load(); got != before {
		t.Errorf("GitHub was asked %d times for an end that isn't a time", got-before)
	}
}

// Scenario: A share on an edge (spec pillar-scores), and the scores of other counts.
func TestScores(t *testing.T) {
	for _, c := range []struct {
		good, all int
		score     int
		share     string
	}{
		{0, 5, 1, "0.0%"}, {1, 5, 2, "20.0%"}, {2, 5, 2, "40.0%"}, {3, 6, 3, "50.0%"}, {4, 5, 4, "80.0%"}, {18, 20, 4, "90.0%"},
		{19, 20, 5, "95.0%"}, {473, 498, 4, "95.0%"}, {19, 100, 1, "19.0%"}, {79, 100, 3, "79.0%"}, {5, 5, 5, "100.0%"},
	} {
		m := metric{Good: c.good, All: c.all}
		if m.score() != c.score || m.share() != c.share {
			t.Errorf("%d of %d: score %d share %s, want %d and %s", c.good, c.all, m.score(), m.share(), c.score, c.share)
		}
	}
}

// exampleMetrics are the counts of the proposal's example, with the marks that stand beside the metrics in the code.
func exampleMetrics() []metric {
	metrics := slices.Clone(metricDefs[1:]) // the five metrics that the example has
	for i, c := range [][2]int{{329, 375}, {4, 10}, {28, 70}, {0, 375}, {63, 204}} {
		metrics[i].Good, metrics[i].All = c[0], c[1]
	}
	return metrics
}

// Scenario: Two measured metrics and one (spec pillar-scores), with the counts of the proposal's example.
func TestPrintedAsTheProposalShowsIt(t *testing.T) {
	metrics := exampleMetrics()
	got := render(mustTime("2026-12-20T10:00:00Z"), mustTime(weekEnd), metrics)
	want := `The pillars from 2026-12-20 10:00 to 2026-12-27 10:00 UTC

| Pillar | Metric | Good cases | All cases | Share | Score |
|---|---|---|---|---|---|
| Define and enforce the qualities you care about | Work leads back to a Story | 329 | 375 | 87.7% | 4 |
| The agent isn't done until the checks pass | Designs hold as the factory wrote them | 4 | 10 | 40.0% | 2 |
| The agent isn't done until the checks pass | The factory's code holds as it was written | 28 | 70 | 40.0% | 2 |
| Humans spend their time on problems, not on reviewing | Nobody had to approve it | 0 | 375 | 0.0% | 1 |
| No human reads or writes code | The factory writes the code | 63 | 204 | 30.9% | 2 |

| Pillar | Score | Measured metrics |
|---|---|---|
| Expand span and batch by improving the machinery | none, it has no metric yet | 0 |
| Hand over goals, not tasks | none, it has no metric yet | 0 |
| The agent sees and acts wherever a human can | none, it has no metric yet | 0 |
| Fix the machinery, not the output | none, it has no metric yet | 0 |
| Define and enforce the qualities you care about | 4.0 | 1, the score rests on one metric only |
| The agent isn't done until the checks pass | 2.0 | 2 |
| Value flows faster as span and batch grow | none, it has no metric yet | 0 |
| Humans spend their time on problems, not on reviewing | 1.0 | 1, the score rests on one metric only |
| No human reads or writes code | 2.0 | 1, the score rests on one metric only |
`
	if got != want {
		t.Errorf("printed:\n%s\nwant:\n%s", got, want)
	}
	metrics[1].All, metrics[1].Good = 4, 3
	metrics[2].All, metrics[2].Good = 0, 0
	got = render(mustTime("2026-12-20T10:00:00Z"), mustTime(weekEnd), metrics)
	for _, line := range []string{
		"| The agent isn't done until the checks pass | Designs hold as the factory wrote them | 3 | 4 | – | not measured, fewer than 5 cases |",
		"| The agent isn't done until the checks pass | none, none of its metrics is measured | 0 |",
		"| No human reads or writes code | 2.0 | 1, the score rests on one metric only |",
	} {
		if !strings.Contains(got, line+"\n") {
			t.Errorf("the output lacks %q:\n%s", line, got)
		}
	}
}

// Scenario: Each way to name an issue (spec pillar-scores): a repository without its owner is one of ours, and its number
// isn't taken for one of the pull request's own repository.
func TestIssueNamedByItsRepositoryAlone(t *testing.T) {
	for line, want := range map[string]string{"Refs weave#85": "1", "Refs loom-e2e#7": "0"} {
		w := newWorld()
		w.add("loom#1", true, "2026-12-26T09:00:00Z").lines = []string{line}
		w.issues["weave#85"] = &testIssue{typ: "Story"}
		w.issues["loom-e2e#7"] = &testIssue{typ: "Task"}
		w.issues["loom#7"] = &testIssue{typ: "Story"}
		if good, all := metricOf(t, w.run(t, "2027-01-01T00:00:00Z", weekEnd), leadsToStory); good != want || all != "1" {
			t.Errorf("with %q, %s has %s of %s, want %s of 1", line, leadsToStory, good, all, want)
		}
	}
}

// Scenario: One of several issues (spec pillar-scores), also with both on one line.
func TestTwoIssuesOnOneLine(t *testing.T) {
	w := newWorld()
	w.add("loom#1", true, "2026-12-26T09:00:00Z").lines = []string{"Closes #848, Refs #471"}
	w.issues["loom#848"] = &testIssue{typ: "Task"}
	w.issues["loom#471"] = &testIssue{typ: "Story"}
	if good, all := metricOf(t, w.run(t, "2027-01-01T00:00:00Z", weekEnd), leadsToStory); good != "1" || all != "1" {
		t.Errorf("%s has %s of %s, want 1 of 1", leadsToStory, good, all)
	}
}

// Scenario: No way to a Story (spec pillar-scores), also for an issue without a type, a name that doesn't begin a line,
// a repository that GitHub doesn't know and a pull request that is named.
func TestNoWayToAStory(t *testing.T) {
	w := newWorld()
	w.add("loom#1", true, "2026-12-26T09:00:00Z").lines = []string{"Closes #848"}
	w.issues["loom#848"] = &testIssue{} // no type
	w.add("loom#2", true, "2026-12-26T09:00:00Z").lines = []string{"Refs tunnel49/nothere#1"}
	w.add("loom#3", true, "2026-12-26T09:00:00Z").lines = []string{"Refs #10"} // a pull request
	w.add("loom#10", true, "2026-12-26T09:00:00Z").lines = []string{"Refs #3"}
	w.add("loom#4", true, "2026-12-26T09:00:00Z").lines = []string{"See Refs #471", " Refs #471"}
	w.issues["loom#471"] = &testIssue{typ: "Story"}
	// Issues that go round in a circle lead nowhere, and end.
	w.add("loom#5", true, "2026-12-26T09:00:00Z").lines = []string{"Refs #600"}
	w.issues["loom#600"] = &testIssue{typ: "Task", parent: "loom#601"}
	w.issues["loom#601"] = &testIssue{typ: "Task", parent: "loom#600"}
	if good, all := metricOf(t, w.run(t, "2027-01-01T00:00:00Z", weekEnd), leadsToStory); good != "0" || all != "6" {
		t.Errorf("%s has %s of %s, want 0 of 6", leadsToStory, good, all)
	}
}

// Scenario: Code by the factory and by a person (spec pillar-scores), also for each ending in the spec, and for a deleted file.
func TestEveryEndingIsCode(t *testing.T) {
	for _, file := range []string{"a.go", "a.rs", "a.ts", "a.tsx", "a.mts", "a.cts", "a.js", "a.jsx", "a.mjs", "a.cjs", "a.tf", "a.tofu",
		"a.sh", "a.bash", "a.py", "deleted/old.go"} {
		w := newWorld()
		w.add("loom#1", true, "2026-12-26T09:00:00Z").files = []string{file}
		if _, all := metricOf(t, w.run(t, "2027-01-01T00:00:00Z", weekEnd), writesCode); all != "1" {
			t.Errorf("%s isn't code", file)
		}
	}
	for _, file := range []string{"a.md", "a.yaml", "a.gox", "Makefile", "openspec/specs/x/a.go", "a.PY"} {
		w := newWorld()
		w.add("loom#1", true, "2026-12-26T09:00:00Z").files = []string{file}
		if _, all := metricOf(t, w.run(t, "2027-01-01T00:00:00Z", weekEnd), writesCode); all != "0" {
			t.Errorf("%s is code", file)
		}
	}
}

// Scenario: Designs that held and that didn't (spec pillar-scores), also for a commit whose author GitHub doesn't know.
func TestCommitWithoutAnAccount(t *testing.T) {
	w := newWorld()
	p := w.add("loom#1", true, "2026-12-26T09:00:00Z")
	p.author, p.branch = factory, "propose/7-count"
	p.commits = []testCommit{{factory, 1}, {"", 1}}
	w.add("loom#2", true, "2026-12-26T09:00:00Z").author, w.pull("loom#2").branch = factory, "propose/8-count"
	w.pull("loom#2").commits = []testCommit{{factory, 1}, {"", 2}} // a merge of main, whoever made it
	if good, all := metricOf(t, w.run(t, "2027-01-01T00:00:00Z", weekEnd), designsHold); good != "1" || all != "2" {
		t.Errorf("%s has %s of %s, want 1 of 2", designsHold, good, all)
	}
}

// Scenario: The limit is reached on the way (spec pillar-scores), also when GraphQL answers with status 200 and an error, when
// one of the six repositories isn't found, and when GitHub can't be reached.
func TestRefusals(t *testing.T) {
	check := func(name string, o outcome, say string) {
		t.Helper()
		if o.code != 1 || o.stdout != "" || !strings.Contains(o.stderr, say) {
			t.Errorf("%s: exit code %d, output %q, error %q; want 1, none, and %q", name, o.code, o.stdout, o.stderr, say)
		}
		if strings.Contains(o.stderr, token) {
			t.Errorf("%s: the error holds the token", name)
		}
	}
	w := newWorld()
	w.add("loom#1", true, "2026-12-26T09:00:00Z")
	w.add("dialekt#1", true, "2026-12-26T09:00:00Z")
	w.graphQLError = "Something went wrong"
	check("a GraphQL error", w.run(t, "2027-01-01T00:00:00Z", weekEnd), "Something went wrong")

	w = newWorld()
	w.add("loom#1", true, "2026-12-26T09:00:00Z")
	w.missing["temple"] = true
	check("a missing repository", w.run(t, "2027-01-01T00:00:00Z", weekEnd), "Could not resolve to a Repository")

	// The last request fails, after everything else was read.
	w = newWorld()
	w.add("loom#1", true, "2026-12-26T09:00:00Z").lines = []string{"Refs #471"}
	w.issues["loom#471"] = &testIssue{typ: "Story"}
	w.refuseAfter, w.refusal = 6, "API rate limit exceeded"
	check("the issues", w.run(t, "2027-01-01T00:00:00Z", weekEnd), "API rate limit exceeded")

	gone := httptest.NewServer(nil)
	gone.Close()
	check("unreachable", runAt(t, gone.URL, "2027-01-01T00:00:00Z", weekEnd), "couldn't be reached")
}

// Scenario: Files that the factory may change and one that it may not (spec pillar-scores), also for a pull request with 101
// files whose only code is the first and whose only file outside the list is the last, and for one where it is the other way
// round.
func TestMayChangeOverMoreThanAPage(t *testing.T) {
	for name, c := range map[string]struct{ first, last string }{
		"code first, the file outside last": {"cmd/a.go", "scripts/x.txt"},
		"the file outside first, code last": {"scripts/x.txt", "cmd/a.go"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld()
			p := w.add("loom#1", true, "2026-12-26T09:00:00Z")
			p.files = []string{c.first}
			for i := range 99 {
				p.files = append(p.files, fmt.Sprintf("docs/%d.md", i))
			}
			p.files = append(p.files, c.last)
			w.more(4, p)
			o := w.run(t, "2027-01-01T00:00:00Z", weekEnd)
			if good, all := metricOf(t, o, mayChange); good != "0" || all != "5" {
				t.Errorf("%s has %s of %s, want 0 of 5", mayChange, good, all)
			}
			if good, all := metricOf(t, o, writesCode); good != "0" || all != "5" {
				t.Errorf("%s has %s of %s, want 0 of 5", writesCode, good, all)
			}
		})
	}
}

// Scenario: No list of the files (spec pillar-scores), also when config/sandbox/implement.yaml isn't there and when it isn't a
// valid definition.
func TestNoListOfTheFiles(t *testing.T) {
	for name, text := range map[string]string{"missing": "-", "not valid": "policy: [", "unknown field": "nothing: 1\n", "no policy": ""} {
		t.Run(name, func(t *testing.T) {
			w := newWorld()
			w.add("loom#1", true, "2026-12-26T09:00:00Z")
			w.definition = &text
			o := w.run(t, "2027-01-01T00:00:00Z", weekEnd)
			if o.code != 2 || o.stdout != "" || !strings.Contains(o.stderr, "config/sandbox/implement.yaml") || w.asked.Load() != 0 {
				t.Errorf("exit code %d, output %q, error %q, GitHub asked %d times; want 2, none, the file named, 0", o.code, o.stdout, o.stderr, w.asked.Load())
			}
		})
	}
}

// Scenario: The limit is reached on the way (spec pillar-scores), when it is reached while the files of a pull request are read.
func TestRefusalWhileReadingFiles(t *testing.T) {
	w := newWorld()
	p := w.add("loom#1", true, "2026-12-26T09:00:00Z")
	p.files = nil
	for i := range 101 {
		p.files = append(p.files, fmt.Sprintf("docs/%d.md", i))
	}
	w.refuseAfter, w.refusal = 6, "API rate limit exceeded"
	o := w.run(t, "2027-01-01T00:00:00Z", weekEnd)
	if o.code != 1 || o.stdout != "" || !strings.Contains(o.stderr, "API rate limit exceeded") {
		t.Errorf("exit code %d, output %q, error %q; want 1, none, the limit", o.code, o.stdout, o.stderr)
	}
}

// Scenario: Only two definitions together allow every file (spec pillar-scores), also for a pull request with 101 files whose
// first is allowed only by one definition and whose last only by the other.
func TestMayChangeNeedsOneDefinition(t *testing.T) {
	w := newWorld()
	text := "policy:\n  allow: [\"/cmd/\", \"/docs/\"]\n"
	w.definition = &text
	w.others = map[string]string{"other": "policy:\n  allow: [\"/crates/\", \"/docs/\"]\n"}
	p := w.add("loom#1", true, "2026-12-26T09:00:00Z")
	p.files = []string{"cmd/a.go"}
	for i := range 99 {
		p.files = append(p.files, fmt.Sprintf("docs/%d.md", i))
	}
	p.files = append(p.files, "crates/a/src/lib.rs")
	o := w.run(t, "2027-01-01T00:00:00Z", weekEnd)
	if good, all := metricOf(t, o, mayChange); good != "0" || all != "1" {
		t.Errorf("%s has %s of %s, want 0 of 1", mayChange, good, all)
	}
}

// Scenario: Another definition allows no file (spec pillar-scores), also when that definition isn't valid and when it can't be
// read.
func TestAnotherDefinitionUnusable(t *testing.T) {
	for name, text := range map[string]string{"empty list": "policy:\n  allow: []\n", "not valid": "policy: [", "unreadable": "-"} {
		t.Run(name, func(t *testing.T) {
			w := newWorld()
			w.add("loom#1", true, "2026-12-26T09:00:00Z")
			w.others = map[string]string{"other": text}
			o := w.run(t, "2027-01-01T00:00:00Z", weekEnd)
			if o.code != 2 || o.stdout != "" || !strings.Contains(o.stderr, "config/sandbox/implement-other.yaml") || w.asked.Load() != 0 {
				t.Errorf("exit code %d, output %q, error %q, GitHub asked %d times; want 2, none, the file named, 0", o.code, o.stdout, o.stderr, w.asked.Load())
			}
		})
	}
}

// Scenario: No list of the files (spec pillar-scores), when config/sandbox/implement.yaml isn't there and another definition is.
func TestNoListWithAnotherDefinition(t *testing.T) {
	w := newWorld()
	w.add("loom#1", true, "2026-12-26T09:00:00Z")
	missing := "-"
	w.definition = &missing
	w.others = map[string]string{"other": "policy:\n  allow: [\"/cmd/\"]\n"}
	o := w.run(t, "2027-01-01T00:00:00Z", weekEnd)
	if o.code != 2 || o.stdout != "" || !strings.Contains(o.stderr, "config/sandbox/implement.yaml") || w.asked.Load() != 0 {
		t.Errorf("exit code %d, output %q, error %q, GitHub asked %d times; want 2, none, the file named, 0", o.code, o.stdout, o.stderr, w.asked.Load())
	}
}

// Scenario: No list of the files (spec pillar-scores), when the folder config/sandbox can't be listed.
func TestNoFolderOfDefinitions(t *testing.T) {
	w := newWorld()
	w.add("loom#1", true, "2026-12-26T09:00:00Z")
	url, env := w.serve(t), w.grafana.env(t)
	t.Chdir(t.TempDir())
	o := runEnv(t, url, env, "2027-01-01T00:00:00Z", weekEnd)
	if o.code != 2 || o.stdout != "" || !strings.Contains(o.stderr, "config/sandbox/implement.yaml") || w.asked.Load() != 0 {
		t.Errorf("exit code %d, output %q, error %q, GitHub asked %d times; want 2, none, the file named, 0", o.code, o.stdout, o.stderr, w.asked.Load())
	}
}
