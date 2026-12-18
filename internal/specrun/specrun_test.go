package specrun_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/specrun"
)

// Scenario: Two scenarios run as two tests (spec spec-runner).
func TestTwoScenariosRunAsTwoTests(t *testing.T) {
	spec := "### Requirement: Greeting\nThe greeter SHALL greet.\n\n" +
		"#### Scenario: Greet once\n- **WHEN** I greet\n- **THEN** I am greeted\n\n" +
		"#### Scenario: Greet again\n- **WHEN** I greet\n- **THEN** I am greeted\n"
	steps := func() specrun.Steps {
		return specrun.Steps{
			"I greet":      func(specrun.Step) error { return nil },
			"I am greeted": func(specrun.Step) error { return nil },
		}
	}
	results := specrun.Run(spec, steps)
	if len(results) != 2 || results[0].Name != "Greet once" || results[1].Name != "Greet again" {
		t.Fatalf("results = %+v, want Greet once and Greet again", results)
	}
	for _, r := range results {
		if r.Err != nil {
			t.Errorf("scenario %q failed: %v", r.Name, r.Err)
		}
	}
}

// Scenario: Every kind of step runs, in order (spec spec-runner).
func TestEveryKindOfStepRunsInOrder(t *testing.T) {
	spec := "#### Scenario: All kinds\n- **GIVEN** a start\n- **AND** more start\n" +
		"- **WHEN** something happens\n- **THEN** a result\n- **AND** another result\n"
	var ran []string
	steps := func() specrun.Steps {
		s := specrun.Steps{}
		for _, text := range []string{"a start", "more start", "something happens", "a result", "another result"} {
			s[text] = func(specrun.Step) error { ran = append(ran, text); return nil }
		}
		return s
	}
	results := specrun.Run(spec, steps)
	if len(results) != 1 || results[0].Err != nil {
		t.Fatalf("results = %+v, want All kinds passed", results)
	}
	want := "a start|more start|something happens|a result|another result"
	if got := strings.Join(ran, "|"); got != want {
		t.Errorf("ran %q, want %q", got, want)
	}
}

// Scenario: Values in backticks are the step's arguments (spec spec-runner).
func TestValuesInBackticksAreArguments(t *testing.T) {
	spec := "#### Scenario: Arguments\n- **WHEN** `alice` sends `hello`\n"
	var got []string
	steps := func() specrun.Steps {
		return specrun.Steps{"{} sends {}": func(s specrun.Step) error { got = s.Args; return nil }}
	}
	results := specrun.Run(spec, steps)
	if len(results) != 1 || results[0].Err != nil {
		t.Fatalf("results = %+v, want Arguments passed", results)
	}
	if strings.Join(got, "|") != "alice|hello" {
		t.Errorf("arguments %q, want alice and hello", got)
	}
}

// Scenario: A fenced block under a step is passed to it (spec spec-runner).
func TestFencedBlockIsPassedToItsStep(t *testing.T) {
	spec := "#### Scenario: Block\n- **GIVEN** the text:\n  ```text\n  #### Scenario: Not a scenario\n  line two\n  ```\n"
	var got string
	steps := func() specrun.Steps {
		return specrun.Steps{"the text:": func(s specrun.Step) error { got = s.Block; return nil }}
	}
	results := specrun.Run(spec, steps)
	if len(results) != 1 || results[0].Name != "Block" || results[0].Err != nil {
		t.Fatalf("results = %+v, want only Block, passed", results)
	}
	if want := "#### Scenario: Not a scenario\nline two\n"; got != want {
		t.Errorf("block %q, want %q", got, want)
	}
}

// Scenario: A step with no definition (spec spec-runner).
func TestStepWithNoDefinition(t *testing.T) {
	spec := "#### Scenario: Undefined\n- **WHEN** something nobody defined\n- **THEN** a result\n"
	ran := false
	steps := func() specrun.Steps {
		return specrun.Steps{"a result": func(specrun.Step) error { ran = true; return nil }}
	}
	results := specrun.Run(spec, steps)
	if len(results) != 1 || results[0].Err == nil {
		t.Fatalf("results = %+v, want Undefined failed", results)
	}
	if want := `no step definition for "something nobody defined"`; !strings.Contains(results[0].Err.Error(), want) {
		t.Errorf("failure %q, want it to say %q", results[0].Err, want)
	}
	if ran {
		t.Error("the step a result ran")
	}
}

// Scenario: A step whose definition fails (spec spec-runner).
func TestStepWhoseDefinitionFails(t *testing.T) {
	spec := "#### Scenario: Failing\n- **WHEN** it breaks\n- **THEN** a result\n"
	ran := false
	steps := func() specrun.Steps {
		return specrun.Steps{
			"it breaks": func(specrun.Step) error { return errors.New("boom") },
			"a result":  func(specrun.Step) error { ran = true; return nil },
		}
	}
	results := specrun.Run(spec, steps)
	if len(results) != 1 || results[0].Err == nil {
		t.Fatalf("results = %+v, want Failing failed", results)
	}
	if want := `step "it breaks": boom`; !strings.Contains(results[0].Err.Error(), want) {
		t.Errorf("failure %q, want it to say %q", results[0].Err, want)
	}
	if ran {
		t.Error("the step a result ran")
	}
}
