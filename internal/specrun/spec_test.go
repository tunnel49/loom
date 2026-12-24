package specrun_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/specrun"
)

// TestSpec runs the spec runner's own spec, spec-runner, with the runner itself, and the scenarios of the
// changes that add the running of changes' scenarios and the passing over of old ones.
func TestSpec(t *testing.T) {
	specrun.Test(t, "../../openspec/specs/spec-runner/spec.md", func() specrun.Steps { return runnerSteps(t) },
		"run-the-changes-scenarios", "pass-over-old-scenarios")
}

// runnerSteps are the step definitions of spec spec-runner: a spec under test, run in-process
// with step definitions that record what they got.
func runnerSteps(t *testing.T) specrun.Steps {
	var (
		spec    string
		defined = specrun.Steps{}
		ran     []string
		got     = map[string]specrun.Step{}
		results []specrun.Result
		changes = map[string]string{} // the open changes' parts for the spec
		done    []string              // the archived changes
		oldList string                // the list of old scenarios
		runErr  error                 // why the spec couldn't be loaded
	)
	// run writes the spec, the changes and the archive to a folder as a repository has them, and runs the
	// spec from there with the named changes.
	run := func(named ...string) error {
		root := t.TempDir()
		write := func(path, text string) error {
			path = filepath.Join(root, "openspec", path)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return err
			}
			return os.WriteFile(path, []byte(text), 0o644)
		}
		if spec != "" {
			if err := write("specs/words/spec.md", spec); err != nil {
				return err
			}
		}
		if oldList != "" {
			if err := write("specs/words/old-scenarios.md", oldList); err != nil {
				return err
			}
		}
		for name, part := range changes {
			if err := write("changes/"+name+"/specs/words/spec.md", part); err != nil {
				return err
			}
		}
		if len(done) > 0 {
			if err := os.MkdirAll(filepath.Join(root, "openspec", "changes", "archive"), 0o755); err != nil {
				return err
			}
		}
		for _, name := range done {
			if err := os.MkdirAll(filepath.Join(root, "openspec", "changes", "archive", "2025-01-02-"+name), 0o755); err != nil {
				return err
			}
		}
		loaded, _, err := specrun.Load(filepath.Join(root, "openspec", "specs", "words", "spec.md"), named...)
		var old []string
		if err == nil {
			old, err = specrun.Old(filepath.Join(root, "openspec", "specs", "words", "spec.md"), loaded)
		}
		if runErr = err; err == nil {
			results = specrun.RunOld(loaded, old, func() specrun.Steps { return defined })
		}
		return nil
	}
	result := func(name string) (specrun.Result, error) {
		for _, r := range results {
			if r.Name == name {
				return r, nil
			}
		}
		return specrun.Result{}, fmt.Errorf("no scenario %q in the results %+v", name, results)
	}
	lines := func(block string) []string { return strings.Split(strings.TrimSuffix(block, "\n"), "\n") }
	define := func(key string, err error) {
		defined[key] = func(s specrun.Step) error {
			ran = append(ran, key)
			got[key] = s
			return err
		}
	}
	return specrun.Steps{
		"the spec:": func(s specrun.Step) error { spec = s.Block; return nil },
		"the step {} is defined": func(s specrun.Step) error {
			define(s.Args[0], nil)
			return nil
		},
		"the step {} is defined to fail with {}": func(s specrun.Step) error {
			define(s.Args[0], fmt.Errorf("%s", s.Args[1]))
			return nil
		},
		"the list of old scenarios:": func(s specrun.Step) error { oldList = s.Block; return nil },
		"the scenario {} was passed over": func(s specrun.Step) error {
			r, err := result(s.Args[0])
			if err == nil && (!r.Skipped || r.Err != nil) {
				err = fmt.Errorf("scenario %q wasn't passed over: %+v", r.Name, r)
			}
			return err
		},
		"the spec is run": func(specrun.Step) error { return run() },
		"the change {} for the spec:": func(s specrun.Step) error {
			changes[s.Args[0]] = s.Block
			return nil
		},
		"the change {} is archived": func(s specrun.Step) error {
			done = append(done, s.Args[0])
			return nil
		},
		"the spec is run with the change {}": func(s specrun.Step) error { return run(s.Args[0]) },
		"the run passed": func(specrun.Step) error {
			if runErr != nil {
				return runErr
			}
			for _, r := range results {
				if r.Err != nil {
					return fmt.Errorf("scenario %q failed: %v", r.Name, r.Err)
				}
			}
			return nil
		},
		"the run failed and says {}": func(s specrun.Step) error {
			if runErr == nil || !strings.Contains(runErr.Error(), s.Args[0]) {
				return fmt.Errorf("the run's failure is %v, want one that says %q", runErr, s.Args[0])
			}
			return nil
		},
		"the scenario {} passed": func(s specrun.Step) error {
			r, err := result(s.Args[0])
			if err == nil && r.Err != nil {
				err = fmt.Errorf("scenario %q failed: %v", r.Name, r.Err)
			}
			if err == nil && r.Skipped {
				err = fmt.Errorf("scenario %q was passed over", r.Name)
			}
			return err
		},
		"the scenario {} failed": func(s specrun.Step) error {
			r, err := result(s.Args[0])
			if err == nil && r.Err == nil {
				err = fmt.Errorf("scenario %q passed", r.Name)
			}
			return err
		},
		"its failure says {}": func(s specrun.Step) error {
			for _, r := range results {
				if r.Err != nil && strings.Contains(r.Err.Error(), s.Args[0]) {
					return nil
				}
			}
			return fmt.Errorf("no failure says %q in %+v", s.Args[0], results)
		},
		"the steps ran in this order:": func(s specrun.Step) error {
			if want := lines(s.Block); !slices.Equal(ran, want) {
				return fmt.Errorf("ran %q, want %q", ran, want)
			}
			return nil
		},
		"the step {} got the arguments:": func(s specrun.Step) error {
			if args, want := got[s.Args[0]].Args, lines(s.Block); !slices.Equal(args, want) {
				return fmt.Errorf("got %q, want %q", args, want)
			}
			return nil
		},
		"the step {} got the block:": func(s specrun.Step) error {
			if block := got[s.Args[0]].Block; block != s.Block {
				return fmt.Errorf("got %q, want %q", block, s.Block)
			}
			return nil
		},
		"the spec has 1 scenario": func(specrun.Step) error {
			if len(results) != 1 {
				return fmt.Errorf("%d scenarios: %+v", len(results), results)
			}
			return nil
		},
		"the step {} did not run": func(s specrun.Step) error {
			if slices.Contains(ran, s.Args[0]) {
				return fmt.Errorf("the step %q ran", s.Args[0])
			}
			return nil
		},
	}
}
