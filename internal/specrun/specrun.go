// Package specrun runs the scenarios of an OpenSpec spec.md as tests: each step of a scenario
// is run through the step definition registered for its text.
package specrun

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Step is one step of a scenario, as its definition gets it.
type Step struct {
	Text  string   // the step as written, after its keyword
	Args  []string // the values in backticks, in order
	Block string   // the fenced block under the step, without its fences; empty if none
}

// Steps maps a step's text to its definition.
type Steps map[string]func(Step) error

// Result is the outcome of one scenario.
type Result struct {
	Name string
	Err  error // nil when the scenario passed
	// Skipped is set for an old scenario that was passed over: none of its steps ran, and Err is nil.
	Skipped bool
}

type scenario struct {
	name    string
	steps   []Step
	err     error // the first line that can't be read
	blocked bool  // whether the last step has its block
}

func (sc *scenario) fail(err error) {
	if sc.err == nil {
		sc.err = err
	}
}

// Run runs every scenario of spec. newSteps gives each scenario its own definitions.
func Run(spec string, newSteps func() Steps) []Result {
	return RunOld(spec, nil, newSteps)
}

// RunOld runs every scenario of spec but those named in old, which are passed over: none of their steps
// run, and they are reported as skipped.
func RunOld(spec string, old []string, newSteps func() Steps) []Result {
	var results []Result
	for _, sc := range parse(spec) {
		if slices.Contains(old, sc.name) {
			results = append(results, Result{Name: sc.name, Skipped: true})
			continue
		}
		defs := newSteps()
		if sc.err != nil {
			results = append(results, Result{Name: sc.name, Err: sc.err})
			continue
		}
		err := sc.err
		for _, st := range sc.steps {
			def, ok := defs[key(st.Text)]
			if !ok {
				err = fmt.Errorf("no step definition for %q", key(st.Text))
				break
			}
			if err = def(st); err != nil {
				err = fmt.Errorf("step %q: %w", st.Text, err)
				break
			}
		}
		results = append(results, Result{Name: sc.name, Err: err})
	}
	return results
}

func parse(spec string) []scenario {
	var scenarios []scenario
	in := false // whether the line is inside a scenario
	lines := strings.Split(spec, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if indent, fence, ok := fenceOpen(line); ok {
			block, next, closed := fenceBody(lines, i+1, indent, fence)
			i = next
			if !in {
				continue
			}
			sc := &scenarios[len(scenarios)-1]
			switch {
			case len(sc.steps) == 0 || sc.steps[len(sc.steps)-1].Block != "" || sc.blocked:
				sc.fail(fmt.Errorf("the block opened by %q isn't a step's", line))
			case !closed:
				sc.fail(fmt.Errorf("the block opened by %q isn't closed", line))
			default:
				sc.steps[len(sc.steps)-1].Block = block
				sc.blocked = true
			}
			continue
		}
		if name, ok := strings.CutPrefix(line, "#### Scenario: "); ok {
			scenarios = append(scenarios, scenario{name: strings.TrimSpace(name)})
			in = true
			continue
		}
		if higherHeading(line) {
			in = false
			continue
		}
		if !in || strings.TrimSpace(line) == "" {
			continue
		}
		sc := &scenarios[len(scenarios)-1]
		text, ok := stepText(line)
		if !ok {
			sc.fail(fmt.Errorf("the line %q isn't written as a step", line))
			continue
		}
		sc.steps = append(sc.steps, Step{Text: text, Args: args(text)})
		sc.blocked = false
	}
	for i := range scenarios {
		if sc := &scenarios[i]; sc.err == nil && len(sc.steps) == 0 {
			sc.err = errors.New("the scenario has no steps")
		}
	}
	return scenarios
}

// higherHeading reports whether line is a heading of a higher level than a scenario's.
func higherHeading(line string) bool {
	n := len(line) - len(strings.TrimLeft(line, "#"))
	return n >= 1 && n <= 3 && strings.HasPrefix(line[n:], " ")
}

// stepText is the text of a line written as a step, "- **WORD** text".
func stepText(line string) (string, bool) {
	rest, ok := strings.CutPrefix(line, "- **")
	if !ok {
		return "", false
	}
	word, text, ok := strings.Cut(rest, "** ")
	text = strings.TrimSpace(text)
	if !ok || word == "" || text == "" || strings.Trim(word, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz") != "" {
		return "", false
	}
	return text, true
}

// fenceOpen reports whether line opens a fenced block, with its indentation and its fence (the
// run of three or more backticks or tildes).
func fenceOpen(line string) (indent, fence string, ok bool) {
	trimmed := strings.TrimLeft(line, " ")
	indent = line[:len(line)-len(trimmed)]
	for _, c := range []string{"`", "~"} {
		n := len(trimmed) - len(strings.TrimLeft(trimmed, c))
		if n >= 3 {
			return indent, trimmed[:n], true
		}
	}
	return "", "", false
}

// fenceBody reads a fenced block's lines from lines[start] up to its closing fence, without the
// fence's indentation, and returns them with the index of the closing fence and whether there is one.
func fenceBody(lines []string, start int, indent, fence string) (string, int, bool) {
	var b strings.Builder
	for i := start; i < len(lines); i++ {
		trimmed := strings.TrimLeft(lines[i], " ")
		if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]) == "" {
			return b.String(), i, true
		}
		b.WriteString(strings.TrimPrefix(lines[i], indent))
		b.WriteString("\n")
	}
	return b.String(), len(lines), false
}

// key is the text a step's definition is registered under: the step's text with each value in
// backticks written as {}.
func key(text string) string {
	parts := strings.Split(text, "`")
	var b strings.Builder
	for i, p := range parts {
		if i%2 == 1 && i < len(parts)-1 {
			b.WriteString("{}")
		} else {
			if i%2 == 1 {
				b.WriteString("`")
			}
			b.WriteString(p)
		}
	}
	return b.String()
}

// args are the values in backticks of a step's text, in order.
func args(text string) []string {
	parts := strings.Split(text, "`")
	var values []string
	for i := 1; i < len(parts)-1; i += 2 {
		values = append(values, parts[i])
	}
	return values
}

// Test runs every scenario of the spec at path, but the old ones (see Old), which it skips, as a subtest of t, named by the scenario. The scenarios of
// the named changes run with it (see Load). A spec that can't be read, or has no scenario, fails t.
func Test(t *testing.T, path string, newSteps func() Steps, changes ...string) {
	t.Helper()
	spec, notes, err := Load(path, changes...)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range notes {
		t.Log(n)
	}
	old, err := Old(path, spec)
	if err != nil {
		t.Fatal(err)
	}
	results := RunOld(spec, old, newSteps)
	if len(results) == 0 {
		t.Fatalf("the spec %s has no scenario", path)
	}
	for _, r := range results {
		t.Run(r.Name, func(t *testing.T) {
			if r.Skipped {
				t.Skip("an old scenario, passed over")
			}
			if r.Err != nil {
				t.Fatal(r.Err)
			}
		})
	}
}
