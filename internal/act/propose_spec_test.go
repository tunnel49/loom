package act_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/findings"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
	"github.com/tunnel49/loom/internal/specrun"
)

// TestProposeSpec runs the spec propose-step, with the change that rewrites its scenarios.
func TestProposeSpec(t *testing.T) {
	specrun.Test(t, "../../openspec/specs/propose-step/spec.md", func() specrun.Steps { return stepSteps(t) },
		"run-the-propose-spec")
}

// TestReviewSpec runs the spec review-step, with the change that rewrites its scenarios.
func TestReviewSpec(t *testing.T) {
	specrun.Test(t, "../../openspec/specs/review-step/spec.md", func() specrun.Steps { return stepSteps(t) },
		"run-the-review-spec")
}

// stepSteps are the step definitions for the scenarios of a step that runs on an issue: they run the prepare and the
// act job on the step's definition in config/sandbox, as loom's main has it, with the stand-ins of runStep.
func stepSteps(t *testing.T) specrun.Steps {
	var (
		commit map[string]string
		tries  []string
		j      job
		// changed is the file that the commit changed; noParent, that it is the first commit.
		changedFile string
		noParent    bool
		defined     = map[string]string{}
		// handBack is the agent's answer in its last line. Without a sentence, an empty list of findings.
		handBack = `,"structured_output":{"findings":[]}`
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
	succeeded := func() error {
		if j.code != 0 {
			return fmt.Errorf("exit code %d:\n%s", j.code, j.log)
		}
		return nil
	}
	return specrun.Steps{
		"the commit changed only the file {}": func(s specrun.Step) error {
			changedFile = s.Args[0]
			return nil
		},
		"the commit has no parent": func(specrun.Step) error {
			noParent = true
			return nil
		},
		"the step {} is defined as:": func(s specrun.Step) error {
			defined[s.Args[0]] = s.Block
			return nil
		},
		"the agent will hand back the findings:": func(s specrun.Step) error {
			var one bytes.Buffer // the stand-in's answer is one line
			if err := json.Compact(&one, []byte(s.Block)); err != nil {
				return err
			}
			handBack = `,"structured_output":{"findings":` + one.String() + `}`
			return nil
		},
		"the agent will hand back no list of findings": func(specrun.Step) error {
			handBack = `,"result":"All is well."`
			return nil
		},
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
			definition, ok := defined[name]
			if !ok {
				d, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", name+".yaml"))
				if err != nil {
					return err
				}
				definition = string(d)
			}
			if commit == nil { // the files don't matter to the scenario
				commit = map[string]string{"README.md": "# Greet\n"}
			}
			st := step{definition: definition, commit: commit, first: noParent, prepareFails: noParent}
			if !noParent {
				st.parent = maps.Clone(commit)
				if changedFile != "" {
					st.parent[changedFile] = "# " + changedFile + " before\n"
				}
			}
			t.Setenv("TRY_WRITE", strings.Join(tries, "\n"))
			t.Setenv("ANSWER", handBack)
			j = runStep(t, st, map[string]string{
				"STEP": name, "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
				"GITHUB_API_URL": githubtest.GitHub(t, issue, map[string]string{"ada": "admin"}),
			}, nil)
			return nil
		},
		"the agent is told {}": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			if !strings.Contains(told(), s.Args[0]) {
				return fmt.Errorf("the agent was told %q, not %q", told(), s.Args[0])
			}
			return nil
		},
		"the agent is told the issue's title and text": func(specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			if want := "# " + issue.Title + "\n\n" + issue.Body; !strings.Contains(told(), want) {
				return fmt.Errorf("the agent was told %q, not %q", told(), want)
			}
			return nil
		},
		"the agent runs on the model {}": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			if !strings.Contains(j.log, "model: "+s.Args[0]+"\n") {
				return fmt.Errorf("the agent didn't run on %q:\n%s", s.Args[0], j.log)
			}
			return nil
		},
		"the agent finds these files and no others:": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			var found []string
			for line := range strings.Lines(j.log) {
				if name, ok := strings.CutPrefix(line, "./"); ok {
					found = append(found, strings.TrimSpace(name))
				}
			}
			return sameFiles("the agent found", found, lines(s.Block))
		},
		"the agent finds in {} what the commit changed": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			diff, err := os.ReadFile(filepath.Join(j.workspace, s.Args[0]))
			if err != nil {
				return err
			}
			var got []string
			for line := range strings.Lines(string(diff)) {
				if strings.HasPrefix(line, "+") || strings.HasPrefix(line, "-") {
					got = append(got, strings.TrimSpace(line))
				}
			}
			want := []string{"--- a/" + changedFile, "+++ b/" + changedFile, "-# " + changedFile + " before", "+# " + changedFile}
			if !slices.Equal(got, want) || strings.Count(string(diff), "diff --git") != 1 {
				return fmt.Errorf("%s is %q, want only the lines %q", s.Args[0], diff, want)
			}
			return nil
		},
		"the agent changed no file": func(specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			var found []string
			for line := range strings.Lines(j.log) {
				if name, ok := strings.CutPrefix(line, "./"); ok {
					found = append(found, strings.TrimSpace(name))
				}
			}
			var have []string
			err := filepath.WalkDir(j.workspace, func(path string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					rel, _ := filepath.Rel(j.workspace, path)
					have = append(have, filepath.ToSlash(rel))
				}
				return err
			})
			if err != nil {
				return err
			}
			if err := sameFiles("the workspace holds", have, found); err != nil {
				return err
			}
			for name, content := range commit {
				if got, err := os.ReadFile(filepath.Join(j.workspace, name)); err != nil || string(got) != content {
					return fmt.Errorf("%s = %q, %v; want it as it was", name, got, err)
				}
			}
			return nil
		},
		"the step hands back these findings and nothing else:": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			var want []findings.Finding
			if err := json.Unmarshal([]byte(s.Block), &want); err != nil {
				return err
			}
			// Claude Code gives the fields in an order of its own, and the key opens what is uploaded.
			got, err := findings.Parse([]byte(handedBackAs(t, j, "findings.sealed")))
			if err != nil || !slices.Equal(got, want) {
				return fmt.Errorf("findings = %+v, %v; want %+v", got, err, want)
			}
			return nil
		},
		"what the step hands back can be read only with the key": func(specrun.Step) error {
			// handedBackAs opens it with the key and fails the test where it is plaintext.
			handedBackFile(t, j, "findings.sealed")
			return nil
		},
		"the step fails, hands back nothing and says {}": func(s specrun.Step) error {
			if j.code == 0 {
				return fmt.Errorf("the step succeeded:\n%s", j.log)
			}
			if files, err := os.ReadDir(j.upload); err != nil || len(files) > 0 {
				return fmt.Errorf("the job uploads %v, %v", files, err)
			}
			if !strings.Contains(j.log, s.Args[0]) {
				return fmt.Errorf("the log lacks %q:\n%s", s.Args[0], j.log)
			}
			return nil
		},
		"the patch changes these files and no others:": func(s specrun.Step) error {
			if err := succeeded(); err != nil {
				return err
			}
			return sameFiles("the patch changes", changed(handedBack(t, j)), lines(s.Block))
		},
	}
}
