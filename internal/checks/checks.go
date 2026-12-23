// Package checks evaluates a step's rules, written in CEL, over facts about its result
// (openspec/changes/check-results-with-rules, spec step-checks). The rules see two values, before and after, each
// a map of the facts that the step's collectors gathered.
package checks

import (
	"fmt"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/ext"
)

// costLimit bounds what one rule may spend.
const costLimit = 1_000_000

// Facts are what the collectors gathered, by collector name and then by the collector's own shape: for
// the collector lines, a map of path to the list of the file's lines.
type Facts map[string]any

// Rule is a rule with the message that says what is wrong when it doesn't give true.
type Rule struct {
	Rule    string
	Message string
}

// Failure is a rule that didn't pass.
type Failure struct {
	Message string
	// Problem is why the rule could not be evaluated, or what it gave in place of true; empty when it gave false.
	Problem string
}

func env() (*cel.Env, error) {
	dict := cel.MapType(cel.StringType, cel.DynType)
	return cel.NewEnv(ext.Strings(), ext.Sets(), ext.TwoVarComprehensions(),
		cel.Variable("before", dict), cel.Variable("after", dict))
}

func compile(rule string) (cel.Program, error) {
	e, err := env()
	if err != nil {
		return nil, err
	}
	ast, iss := e.Compile(rule)
	if iss.Err() != nil {
		return nil, iss.Err()
	}
	if t := ast.OutputType(); !t.IsAssignableType(cel.BoolType) {
		return nil, fmt.Errorf("gives %s, not a bool", t)
	}
	return e.Program(ast, cel.CostLimit(costLimit))
}

// Validate reports why a rule can't be used: it isn't valid CEL, or doesn't give a bool.
func Validate(rule string) error {
	_, err := compile(rule)
	return err
}

// Run evaluates the rules over the facts before and after, and gives those that didn't give true, in order.
func Run(rules []Rule, before, after Facts) []Failure {
	var failed []Failure
	for _, r := range rules {
		prg, err := compile(r.Rule)
		if err != nil {
			failed = append(failed, Failure{r.Message, err.Error()})
			continue
		}
		out, _, err := prg.Eval(map[string]any{"before": map[string]any(before), "after": map[string]any(after)})
		switch {
		case err != nil:
			failed = append(failed, Failure{r.Message, "could not be evaluated: " + err.Error()})
		case out.Value() != true:
			failed = append(failed, Failure{r.Message, ""})
		}
	}
	return failed
}
