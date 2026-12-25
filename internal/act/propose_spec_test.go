package act_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/prepare/githubtest"
	"github.com/tunnel49/loom/internal/specrun"
)

// TestProposeSpec runs the spec propose-step, with the change that rewrites its scenarios.
func TestProposeSpec(t *testing.T) {
	specrun.Test(t, "../../openspec/specs/propose-step/spec.md", func() specrun.Steps { return stepSteps(t) },
		"run-the-propose-spec")
}

// stepSteps are the step definitions for the scenarios of a step that runs on an issue: they run the prepare and the
// act job on the step's definition in config/sandbox, as loom's main has it, with the stand-ins of runStep.
func stepSteps(t *testing.T) specrun.Steps {
	var (
		commit map[string]string
		tries  []string
		j      job
		// Without the sentence that names its change, the issue names none.
		issue = githubtest.Issue{Title: "Count words", Author: "ada", Body: "Count the words.\n"}
	)
	lines := func(block string) []string { return strings.Split(strings.TrimSuffix(block, "\n"), "\n") }
	// told is what the agent was told, as the log has it.
	told := func() string {
		_, rest, _ := strings.Cut(j.log, "told: ")
		told, _, _ := strings.Cut(rest, "<end>\n")
		return told
	}
	sameFiles := func(what string, got, want []string) error {
		slices.Sort(got)
		if want = slices.Sorted(slices.Values(want)); !slices.Equal(got, want) {
			return fmt.Errorf("%s %q, want %q", what, got, want)
		}
		return nil
	}
	return specrun.Steps{
		"the issue names the change {}": func(s specrun.Step) error {
			issue.Body += "\n## Change\n\n" + s.Args[0] + "\n"
			return nil
		},
		"the commit holds only the files:": func(s specrun.Step) error {
			commit = map[string]string{}
			for _, name := range lines(s.Block) {
				commit[name] = "# " + name + "\n"
			}
			return nil
		},
		"the agent will try to write the files:": func(s specrun.Step) error {
			tries = lines(s.Block)
			return nil
		},
		"the step {} runs for the issue": func(s specrun.Step) error {
			name := s.Args[0]
			definition, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", name+".yaml"))
			if err != nil {
				return err
			}
			if commit == nil { // the files don't matter to the scenario
				commit = map[string]string{"README.md": "# Greet\n"}
			}
			t.Setenv("TRY_WRITE", strings.Join(tries, "\n"))
			j = runStep(t, step{definition: string(definition), commit: commit}, map[string]string{
				"STEP": name, "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
				"GITHUB_API_URL": githubtest.GitHub(t, issue, map[string]string{"ada": "admin"}),
			}, nil)
			if j.code != 0 {
				return fmt.Errorf("exit code %d:\n%s", j.code, j.log)
			}
			return nil
		},
		"the agent is told {}": func(s specrun.Step) error {
			if !strings.Contains(told(), s.Args[0]) {
				return fmt.Errorf("the agent was told %q, not %q", told(), s.Args[0])
			}
			return nil
		},
		"the agent is told the issue's title and text": func(specrun.Step) error {
			if want := "# " + issue.Title + "\n\n" + issue.Body; !strings.Contains(told(), want) {
				return fmt.Errorf("the agent was told %q, not %q", told(), want)
			}
			return nil
		},
		"the agent runs on the model {}": func(s specrun.Step) error {
			if !strings.Contains(j.log, "model: "+s.Args[0]+"\n") {
				return fmt.Errorf("the agent didn't run on %q:\n%s", s.Args[0], j.log)
			}
			return nil
		},
		"the agent finds these files and no others:": func(s specrun.Step) error {
			var found []string
			for line := range strings.Lines(j.log) {
				if name, ok := strings.CutPrefix(line, "./"); ok {
					found = append(found, strings.TrimSpace(name))
				}
			}
			return sameFiles("the agent found", found, lines(s.Block))
		},
		"the patch changes these files and no others:": func(s specrun.Step) error {
			return sameFiles("the patch changes", changed(handedBack(t, j)), lines(s.Block))
		},
	}
}
