// Package pillars scores the project's pillars from the pull requests of one week: it reads them from GitHub, counts five
// metrics and turns the counts into scores. It only reads.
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
)

// metric is the count of one metric: its good cases out of all of them.
type metric struct {
	Pillar, Name string
	Good, All    int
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

// pillarOrder is the order of the pillars in the output.
var pillarOrder = []string{"Intake", "Building", "Trust"}

// pillarScore is the text for the pillar's score: the harmonic mean of the scores of its measured metrics, or why it has none.
func pillarScore(metrics []metric, pillar string) string {
	var n int
	var inverse float64
	for _, m := range metrics {
		if m.Pillar == pillar && m.measured() {
			n++
			inverse += 1 / float64(m.score())
		}
	}
	switch {
	case n == 0:
		return "none, none of its metrics is measured"
	case n == 1:
		return "none, only 1 of its metrics is measured"
	}
	return fmt.Sprintf("%.1f", float64(n)/inverse)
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
	b.WriteString("\n| Pillar | Score |\n|---|---|\n")
	for _, p := range pillarOrder {
		fmt.Fprintf(&b, "| %s | %s |\n", p, pillarScore(metrics, p))
	}
	return b.String()
}
