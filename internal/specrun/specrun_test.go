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
