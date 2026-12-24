package specrun_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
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

// repo writes files, by their path under openspec/, to a new folder and gives the path of the spec words.
func repo(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for path, text := range files {
		path = filepath.Join(root, "openspec", path)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(root, "openspec", "specs", "words", "spec.md")
}

const (
	greeting = "### Requirement: Greeting\n#### Scenario: Greet once\n- **WHEN** I greet\n"
	leaving  = "### Requirement: Leaving\n#### Scenario: Leave\n- **WHEN** I leave\n"
	waving   = "## ADDED Requirements\n### Requirement: Waving\n#### Scenario: Wave once\n- **WHEN** I wave\n"
)

// loadAndRun loads the spec at path with the changes, runs it, and gives the steps that ran.
func loadAndRun(t *testing.T, path string, changes ...string) (ran []string, results []specrun.Result, notes []string, err error) {
	t.Helper()
	spec, notes, err := specrun.Load(path, changes...)
	if err != nil {
		return nil, nil, notes, err
	}
	step := func(s specrun.Step) error { ran = append(ran, s.Text); return nil }
	results = specrun.Run(spec, func() specrun.Steps {
		return specrun.Steps{"I greet": step, "I leave": step, "I wave": step, "I bow": step}
	})
	return ran, results, notes, nil
}

func names(results []specrun.Result) string {
	var n []string
	for _, r := range results {
		if r.Err != nil {
			n = append(n, r.Name+" (failed: "+r.Err.Error()+")")
		} else {
			n = append(n, r.Name)
		}
	}
	return strings.Join(n, ", ")
}

// Scenario: A change adds a scenario (spec spec-runner).
func TestChangeAdds(t *testing.T) {
	path := repo(t, map[string]string{"specs/words/spec.md": greeting, "changes/wave/specs/words/spec.md": waving})
	ran, results, _, err := loadAndRun(t, path, "wave")
	if got := names(results); err != nil || got != "Greet once, Wave once" || strings.Join(ran, ",") != "I greet,I wave" {
		t.Errorf("err = %v, scenarios = %s, ran = %v", err, got, ran)
	}
}

// Scenario: A change rewrites a requirement (spec spec-runner).
func TestChangeRewrites(t *testing.T) {
	bow := "## MODIFIED Requirements\n### Requirement: Greeting\n#### Scenario: Greet once\n- **WHEN** I bow\n"
	path := repo(t, map[string]string{"specs/words/spec.md": greeting + leaving, "changes/bow/specs/words/spec.md": bow})
	ran, results, _, err := loadAndRun(t, path, "bow")
	if got := names(results); err != nil || got != "Greet once, Leave" || strings.Join(ran, ",") != "I bow,I leave" {
		t.Errorf("err = %v, scenarios = %s, ran = %v", err, got, ran)
	}
}

// Scenario: A change removes a requirement (spec spec-runner).
func TestChangeRemoves(t *testing.T) {
	gone := "## REMOVED Requirements\n### Requirement: Leaving\n**Reason**: Nobody leaves.\n"
	path := repo(t, map[string]string{"specs/words/spec.md": greeting + leaving, "changes/stay/specs/words/spec.md": gone})
	ran, results, _, err := loadAndRun(t, path, "stay")
	if got := names(results); err != nil || got != "Greet once" || strings.Join(ran, ",") != "I greet" {
		t.Errorf("err = %v, scenarios = %s, ran = %v", err, got, ran)
	}
}

// Scenario: A spec that only the change has (spec spec-runner).
func TestSpecOnlyTheChangeHas(t *testing.T) {
	path := repo(t, map[string]string{"changes/wave/specs/words/spec.md": waving})
	ran, results, _, err := loadAndRun(t, path, "wave")
	if got := names(results); err != nil || got != "Wave once" || strings.Join(ran, ",") != "I wave" {
		t.Errorf("err = %v, scenarios = %s, ran = %v", err, got, ran)
	}
}

// Scenario: A change that no test names (spec spec-runner).
func TestChangeNotNamed(t *testing.T) {
	path := repo(t, map[string]string{"specs/words/spec.md": greeting, "changes/wave/specs/words/spec.md": waving})
	ran, results, _, err := loadAndRun(t, path)
	if got := names(results); err != nil || got != "Greet once" || strings.Join(ran, ",") != "I greet" {
		t.Errorf("err = %v, scenarios = %s, ran = %v", err, got, ran)
	}
}

// Case (spec spec-runner, "A change's scenarios run with the spec's"): a requirement heading inside a
// fenced block doesn't start a requirement, and a change's requirement with a scenario's text goes whole.
func TestFencedHeadingIsNoRequirement(t *testing.T) {
	spec := "### Requirement: Greeting\n#### Scenario: Greet once\n- **WHEN** I greet\n  ```markdown\n  ### Requirement: Leaving\n  ```\n"
	gone := "## REMOVED Requirements\n### Requirement: Greeting\n"
	path := repo(t, map[string]string{"specs/words/spec.md": spec, "changes/stay/specs/words/spec.md": gone})
	loaded, _, err := specrun.Load(path, "stay")
	if err != nil || strings.Contains(loaded, "Greet once") || strings.Contains(loaded, "Leaving") {
		t.Errorf("loaded = %q, err = %v, want the whole requirement gone", loaded, err)
	}
}

// Scenario: An archived change (spec spec-runner).
func TestChangeArchived(t *testing.T) {
	path := repo(t, map[string]string{"specs/words/spec.md": greeting, "changes/archive/2025-03-01-greet/proposal.md": "x"})
	ran, results, _, err := loadAndRun(t, path, "greet")
	if got := names(results); err != nil || got != "Greet once" || strings.Join(ran, ",") != "I greet" {
		t.Errorf("err = %v, scenarios = %s, ran = %v", err, got, ran)
	}
}

// Scenario: A change that is nowhere (spec spec-runner), and one that has nothing for the spec.
func TestChangeNotThere(t *testing.T) {
	path := repo(t, map[string]string{
		"specs/words/spec.md":                greeting,
		"changes/archive/2025-03-01-greet/x": "x",
		"changes/other/specs/rules/spec.md":  waving,
	})
	for _, name := range []string{"great", "other", "greeting", "archive", "../x"} {
		if _, _, _, err := loadAndRun(t, path, name); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("change %q: err = %v, want a failure that says so", name, err)
		}
	}
}

// Case (spec spec-runner, "A named change has to be there"): with no archive folder to look in, the run
// goes on without the change and says that it isn't there.
func TestNoArchive(t *testing.T) {
	path := repo(t, map[string]string{"specs/words/spec.md": greeting})
	ran, results, notes, err := loadAndRun(t, path, "wave")
	if got := names(results); err != nil || got != "Greet once" || strings.Join(ran, ",") != "I greet" {
		t.Errorf("err = %v, scenarios = %s, ran = %v", err, got, ran)
	}
	if len(notes) != 1 || !strings.Contains(notes[0], "wave") {
		t.Errorf("notes = %q, want one that names the change", notes)
	}
}

// Case (spec spec-runner, "A named change has to be there"): a change that doesn't fit the spec fails,
// and so does a spec that nothing gives.
func TestChangeThatDoesNotFit(t *testing.T) {
	bow := "## MODIFIED Requirements\n### Requirement: Bowing\n#### Scenario: Bow\n- **WHEN** I bow\n"
	path := repo(t, map[string]string{"specs/words/spec.md": greeting, "changes/bow/specs/words/spec.md": bow})
	if _, _, err := specrun.Load(path, "bow"); err == nil || !strings.Contains(err.Error(), "bow") {
		t.Errorf("err = %v, want a failure that names the change", err)
	}
	if _, _, err := specrun.Load(repo(t, nil)); err == nil {
		t.Error("a spec that isn't there loaded")
	}
}

// oldRun loads the spec words with its list of old scenarios (if any) and runs it with "I greet" defined.
func oldRun(t *testing.T, spec, list string) ([]specrun.Result, []string, error) {
	t.Helper()
	files := map[string]string{"specs/words/spec.md": spec}
	if list != "" {
		files["specs/words/old-scenarios.md"] = list
	}
	path := repo(t, files)
	loaded, _, err := specrun.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	old, err := specrun.Old(path, loaded)
	if err != nil {
		return nil, nil, err
	}
	var ran []string
	results := specrun.RunOld(loaded, old, func() specrun.Steps {
		return specrun.Steps{"I greet": func(s specrun.Step) error { ran = append(ran, s.Text); return nil }}
	})
	return results, ran, nil
}

// Scenario: A new scenario beside an old one (spec spec-runner).
func TestNewBesideOld(t *testing.T) {
	spec := "#### Scenario: Old\n- **WHEN** it was said in some other way, and at length\n#### Scenario: New\n- **WHEN** I greet\n"
	results, ran, err := oldRun(t, spec, "Some text.\n- Old\n")
	if err != nil || len(results) != 2 {
		t.Fatalf("err = %v, results = %+v", err, results)
	}
	if r := results[0]; r.Name != "Old" || !r.Skipped || r.Err != nil {
		t.Errorf("Old = %+v, want passed over", r)
	}
	if r := results[1]; r.Name != "New" || r.Skipped || r.Err != nil {
		t.Errorf("New = %+v, want passed", r)
	}
	if len(ran) != 1 {
		t.Errorf("ran = %q, want only the step of New", ran)
	}
}

// Scenario: A scenario in prose that isn't on the list (spec spec-runner).
func TestProseNotOnTheList(t *testing.T) {
	spec := "#### Scenario: Old\n- **WHEN** it was said in some other way\n#### Scenario: Newer\n- **WHEN** it is said in yet another way\n"
	results, _, err := oldRun(t, spec, "- Old\n")
	if err != nil || len(results) != 2 || !results[0].Skipped || results[1].Skipped || results[1].Err == nil {
		t.Errorf("err = %v, results = %+v, want Old passed over and Newer failed", err, results)
	}
}

// Scenario: A name that the spec doesn't have (spec spec-runner).
func TestNameSpecDoesNotHave(t *testing.T) {
	_, _, err := oldRun(t, "#### Scenario: New\n- **WHEN** I greet\n", "- Rewritten since\n")
	if err == nil || !strings.Contains(err.Error(), "Rewritten since") {
		t.Errorf("err = %v, want a failure that says Rewritten since", err)
	}
}

// Case (spec spec-runner, "Old scenarios are passed over"): without the list the spec runs whole.
func TestNoList(t *testing.T) {
	results, _, err := oldRun(t, "#### Scenario: Prose\n- **WHEN** said otherwise\n", "")
	if err != nil || len(results) != 1 || results[0].Err == nil || results[0].Skipped {
		t.Errorf("err = %v, results = %+v, want the scenario failed", err, results)
	}
}

// Case (spec spec-runner, "Old scenarios are passed over"): an old scenario that a named change copies
// with its requirement is passed over, and the list may name it.
func TestOldScenarioOfChange(t *testing.T) {
	change := "## ADDED Requirements\n### Requirement: Waving\n#### Scenario: Old wave\n- **WHEN** said otherwise\n"
	path := repo(t, map[string]string{
		"specs/words/spec.md":              greeting,
		"specs/words/old-scenarios.md":     "- Old wave\n",
		"changes/wave/specs/words/spec.md": change,
	})
	_, results, _, err := loadAndRun(t, path, "wave")
	if err != nil {
		t.Fatal(err)
	}
	loaded, _, _ := specrun.Load(path, "wave")
	old, err := specrun.Old(path, loaded)
	if err != nil || len(old) != 1 {
		t.Fatalf("old = %q, err = %v", old, err)
	}
	got := specrun.RunOld(loaded, old, func() specrun.Steps { return specrun.Steps{"I greet": func(specrun.Step) error { return nil }} })
	if len(got) != 2 || got[0].Skipped || got[0].Err != nil || !got[1].Skipped {
		t.Errorf("results = %+v (plain run: %s), want Greet once passed and Old wave passed over", got, names(results))
	}
}

// Case (spec spec-runner, "Old scenarios are passed over"): go test -v shows an old scenario as skipped.
// The test runs in this program started again.
func TestOldScenarioShowsSkipped(t *testing.T) {
	if path := os.Getenv("OLD_SPEC"); path != "" {
		specrun.Test(t, path, func() specrun.Steps {
			return specrun.Steps{"I greet": func(specrun.Step) error { return nil }}
		})
		return
	}
	path := repo(t, map[string]string{
		"specs/words/spec.md":          "#### Scenario: Old\n- **WHEN** said otherwise\n#### Scenario: New\n- **WHEN** I greet\n",
		"specs/words/old-scenarios.md": "- Old\n",
	})
	cmd := exec.Command(os.Args[0], "-test.run=^TestOldScenarioShowsSkipped$", "-test.v")
	cmd.Env = append(os.Environ(), "OLD_SPEC="+path)
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--- SKIP: TestOldScenarioShowsSkipped/Old") ||
		!strings.Contains(string(out), "--- PASS: TestOldScenarioShowsSkipped/New") {
		t.Errorf("want Old skipped and New passed, got %v:\n%s", err, out)
	}
}
