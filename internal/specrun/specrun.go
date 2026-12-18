// Package specrun runs the scenarios of an OpenSpec spec.md as tests: each step of a scenario
// is run through the step definition registered for its text.
package specrun

import (
	"strings"
)

// Step is one step of a scenario, as its definition gets it.
type Step struct {
	Text string // the step as written, after its keyword
}

// Steps maps a step's text to its definition.
type Steps map[string]func(Step) error

// Result is the outcome of one scenario.
type Result struct {
	Name string
	Err  error // nil when the scenario passed
}

type scenario struct {
	name  string
	steps []Step
}

// Run runs every scenario of spec. newSteps gives each scenario its own definitions.
func Run(spec string, newSteps func() Steps) []Result {
	var results []Result
	for _, sc := range parse(spec) {
		defs := newSteps()
		var err error
		for _, st := range sc.steps {
			if err = defs[st.Text](st); err != nil {
				break
			}
		}
		results = append(results, Result{Name: sc.name, Err: err})
	}
	return results
}

func parse(spec string) []scenario {
	var scenarios []scenario
	for _, line := range strings.Split(spec, "\n") {
		if name, ok := strings.CutPrefix(line, "#### Scenario: "); ok {
			scenarios = append(scenarios, scenario{name: strings.TrimSpace(name)})
			continue
		}
		if len(scenarios) == 0 {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "- **"); ok {
			if _, text, ok := strings.Cut(rest, "** "); ok {
				sc := &scenarios[len(scenarios)-1]
				sc.steps = append(sc.steps, Step{Text: strings.TrimSpace(text)})
			}
		}
	}
	return scenarios
}
