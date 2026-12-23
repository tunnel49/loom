package specrun_test

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/specrun"
)

// These tests don't go through the runner to judge it, as TestSpec does: a runner that ran no step, or
// lost a step's failure, would pass its own spec.

// weaving is a spec with one scenario.
const weaving = "#### Scenario: Weave\n- **GIVEN** a warp\n- **WHEN** I weave\n- **THEN** there is cloth\n"

// weave gives definitions for weaving's steps that record what ran in ran, the last of which gives err.
func weave(ran *[]string, err error) func() specrun.Steps {
	step := func(err error) func(specrun.Step) error {
		return func(s specrun.Step) error { *ran = append(*ran, s.Text); return err }
	}
	return func() specrun.Steps {
		return specrun.Steps{"a warp": step(nil), "I weave": step(nil), "there is cloth": step(err)}
	}
}

// Scenario: Every kind of step runs, in order (spec spec-runner).
func TestStepsRun(t *testing.T) {
	var ran []string
	results := specrun.Run(weaving, weave(&ran, nil))
	if len(results) != 1 || results[0].Name != "Weave" || results[0].Err != nil {
		t.Errorf("results = %+v, want the scenario Weave passed", results)
	}
	if got := strings.Join(ran, ", "); got != "a warp, I weave, there is cloth" {
		t.Errorf("the steps that ran: %s; want all three, in order", got)
	}
}

// Scenario: A step whose definition fails (spec spec-runner).
func TestFalseOutcomeFails(t *testing.T) {
	var ran []string
	results := specrun.Run(weaving, weave(&ran, errors.New("there is none")))
	if len(results) != 1 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "there is none") {
		t.Errorf("results = %+v, want one failure that says why", results)
	}
}

// Scenario: A step with no definition (spec spec-runner).
func TestUndefinedStepFails(t *testing.T) {
	results := specrun.Run(weaving, func() specrun.Steps { return nil })
	if len(results) != 1 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), "a warp") {
		t.Errorf("results = %+v, want one failure that names the step", results)
	}
}

// Case (spec spec-runner, "Each scenario runs as a test"): a scenario that fails, or a spec with none,
// fails the test it runs in. That test runs in this program started again, since it can't fail here.
func TestFailureFailsTheTest(t *testing.T) {
	if path := os.Getenv("FAILING_SPEC"); path != "" {
		var ran []string
		specrun.Test(t, path, weave(&ran, errors.New("there is none")))
		return
	}
	for name, c := range map[string]struct{ spec, want string }{
		"a false outcome": {weaving, "--- FAIL: TestFailureFailsTheTest/Weave"},
		"no scenario":     {"### Requirement: Weaving\n", "has no scenario"},
	} {
		t.Run(name, func(t *testing.T) {
			path := t.TempDir() + "/spec.md"
			if err := os.WriteFile(path, []byte(c.spec), 0o644); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(os.Args[0], "-test.run=^TestFailureFailsTheTest$")
			cmd.Env = append(os.Environ(), "FAILING_SPEC="+path)
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(out), c.want) {
				t.Errorf("want the test failed with %q, got %v:\n%s", c.want, err, out)
			}
		})
	}
}

// runIt runs spec with the one step "it runs" defined, and gives its results and whether the step ran.
func runIt(spec string) ([]specrun.Result, bool) {
	ran := false
	results := specrun.Run(spec, func() specrun.Steps {
		return specrun.Steps{
			"it runs":  func(specrun.Step) error { ran = true; return nil },
			"a result": func(specrun.Step) error { return nil },
		}
	})
	return results, ran
}

// failsWith checks that spec has one scenario that failed with want in its failure, and ran no step.
func failsWith(t *testing.T, spec, want string) {
	t.Helper()
	results, ran := runIt(spec)
	if len(results) != 1 || results[0].Err == nil || !strings.Contains(results[0].Err.Error(), want) {
		t.Errorf("results = %+v, want one failure with %q", results, want)
	}
	if ran {
		t.Error("the step ran, want none")
	}
}

// Scenario: A line that isn't written as a step (spec spec-runner).
func TestLineNotAStepFails(t *testing.T) {
	for name, line := range map[string]string{
		"star":   "* **THEN** a result",
		"colon":  "- **THEN**: a result",
		"colon2": "- **THEN:** a result",
		"indent": "  - **THEN** a result",
		"plain":  "- THEN a result",
		"text":   "THEN a result",
	} {
		t.Run(name, func(t *testing.T) {
			failsWith(t, "#### Scenario: Star\n- **WHEN** it runs\n"+line+"\n",
				`the line "`+strings.ReplaceAll(line, `"`, `\"`)+`" isn't written as a step`)
		})
	}
}

// Scenario: A step that goes on on the next line (spec spec-runner).
func TestWrappedStepFails(t *testing.T) {
	failsWith(t, "#### Scenario: Wrapped\n- **WHEN** it runs\n- **THEN** a result\n  that goes on\n",
		`the line "  that goes on" isn't written as a step`)
}

// Scenario: A block that is no step's (spec spec-runner).
func TestStrayBlockFails(t *testing.T) {
	failsWith(t, "#### Scenario: Two blocks\n- **WHEN** it runs\n  ```text\n  one\n  ```\n  ```text\n  two\n  ```\n", "isn't a step's")
	failsWith(t, "#### Scenario: Early\n  ```text\n  one\n  ```\n- **WHEN** it runs\n", "isn't a step's")
}

// Scenario: A block that isn't closed (spec spec-runner).
func TestUnclosedBlockFails(t *testing.T) {
	failsWith(t, "#### Scenario: Open block\n- **WHEN** it runs\n  ```text\n  one\n- **THEN** a result\n", "isn't closed")
}

// Scenario: A scenario with no steps (spec spec-runner).
func TestNoStepsFails(t *testing.T) {
	failsWith(t, "#### Scenario: Empty\n", "the scenario has no steps")
}

// Case (spec spec-runner, "Every line of a scenario is read"): empty lines between steps, a block under a
// step, and text under the next higher heading don't fail the scenario.
func TestReadableScenarioPasses(t *testing.T) {
	spec := "#### Scenario: Fine\n\n- **WHEN** it runs\n  ```text\n  one\n  ```\n\n- **THEN** a result\n\n### Requirement: Next\nSome text that goes on.\n* a list\n"
	results, ran := runIt(spec)
	if len(results) != 1 || results[0].Err != nil || !ran {
		t.Errorf("results = %+v, ran = %v, want the scenario passed", results, ran)
	}
}
