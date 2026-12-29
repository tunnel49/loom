// Package pillars scores the project's pillars from the pull requests of one week: it reads them from GitHub, counts six
// metrics and turns the counts into scores. It reads GitHub, and when asked sends the scores to Grafana.
package pillars

import (
	"fmt"
	"strings"
	"time"
)

// minCases is the number of cases that a metric needs to be measured.
const minCases = 5

// Metric names, as the output and the spec have them.
const (
	leadsToStory = "Work leads back to a Story"
	designsHold  = "Designs hold as the factory wrote them"
	writesCode   = "The factory writes the code"
	codeHolds    = "The factory's code holds as it was written"
	noApproval   = "Nobody had to approve it"
	mayChange    = "The factory may change every file of it"
)

// metricDefs are the metrics in the order of the output, each with its pillar and the mark of the way it is counted. Counting
// goes up by one whenever a change makes the same week give other numbers for that metric.
var metricDefs = []metric{
	{Pillar: pillarSpan, Name: mayChange, Counting: 1},
	{Pillar: pillarQuality, Name: leadsToStory, Counting: 1},
	{Pillar: pillarChecks, Name: designsHold, Counting: 1},
	{Pillar: pillarChecks, Name: codeHolds, Counting: 1},
	{Pillar: pillarHumans, Name: noApproval, Counting: 1},
	{Pillar: pillarNoReader, Name: writesCode, Counting: 1},
}

// metric is the count of one metric: its good cases out of all of them, and the mark of the way it was counted.
type metric struct {
	Pillar, Name string
	Good, All    int
	Counting     int
}

func (m metric) measured() bool { return m.All >= minCases }

// score is the score of a measured metric: its exact share decides, not the one shown.
func (m metric) score() int {
	switch g := m.Good * 100; {
	case g >= 95*m.All:
		return 5
	case g >= 80*m.All:
		return 4
	case g >= 50*m.All:
		return 3
	case g >= 20*m.All:
		return 2
	}
	return 1
}

// share is the share shown, a percentage rounded to one decimal.
func (m metric) share() string {
	tenths := (m.Good*2000 + m.All) / (2 * m.All)
	return fmt.Sprintf("%d.%d%%", tenths/10, tenths%10)
}

// Pillar names: the nine principles of hyper-agentic engineering, https://hyperagentic.org/#principles.
const (
	pillarSpan     = "Expand span and batch by improving the machinery"
	pillarGoals    = "Hand over goals, not tasks"
	pillarSees     = "The agent sees and acts wherever a human can"
	pillarMachine  = "Fix the machinery, not the output"
	pillarQuality  = "Define and enforce the qualities you care about"
	pillarChecks   = "The agent isn't done until the checks pass"
	pillarFlow     = "Value flows faster as span and batch grow"
	pillarHumans   = "Humans spend their time on problems, not on reviewing"
	pillarNoReader = "No human reads or writes code"
)

// pillarOrder is the order of the pillars in the output.
var pillarOrder = []string{pillarSpan, pillarGoals, pillarSees, pillarMachine, pillarQuality, pillarChecks, pillarFlow, pillarHumans,
	pillarNoReader}

// pillarScore is the score of the pillar, the harmonic mean of the scores of its measured metrics, or why it has none, and
// the text for the number of measured metrics beside it.
func pillarScore(metrics []metric, pillar string) (score, measured string) {
	var n, all int
	var inverse float64
	for _, m := range metrics {
		if m.Pillar == pillar {
			all++
			if m.measured() {
				n++
				inverse += 1 / float64(m.score())
			}
		}
	}
	switch {
	case all == 0:
		return "none, it has no metric yet", "0"
	case n == 0:
		return "none, none of its metrics is measured", "0"
	case n == 1:
		return fmt.Sprintf("%.1f", 1/inverse), "1, the score rests on one metric only"
	}
	return fmt.Sprintf("%.1f", float64(n)/inverse), fmt.Sprint(n)
}

// render is what the command prints for the week from start to end.
func render(start, end time.Time, metrics []metric) string {
	const layout = "2006-01-02 15:04"
	var b strings.Builder
	fmt.Fprintf(&b, "The pillars from %s to %s UTC\n\n", start.UTC().Format(layout), end.UTC().Format(layout))
	b.WriteString("| Pillar | Metric | Good cases | All cases | Share | Score |\n|---|---|---|---|---|---|\n")
	for _, m := range metrics {
		share, score := "–", "not measured, fewer than 5 cases"
		if m.measured() {
			share, score = m.share(), fmt.Sprint(m.score())
		}
		fmt.Fprintf(&b, "| %s | %s | %d | %d | %s | %s |\n", m.Pillar, m.Name, m.Good, m.All, share, score)
	}
	b.WriteString("\n| Pillar | Score | Measured metrics |\n|---|---|---|\n")
	for _, p := range pillarOrder {
		score, measured := pillarScore(metrics, p)
		fmt.Fprintf(&b, "| %s | %s | %s |\n", p, score, measured)
	}
	return b.String()
}
