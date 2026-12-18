package specrun_test

import (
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
