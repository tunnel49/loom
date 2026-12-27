package act_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

const conventionsIntroText = "What a Story, a Task and a change are, from the conventions of loom, the factory's own repository. " +
	"They hold for this work, whichever repository it is in:"

// asking is the step trial, with loom's conventions on issues asked for and FACTORY.md open.
func asking(files map[string]string) step {
	s := factoryStep(files)
	s.definition = "issue-conventions: true\n" + s.definition
	return s
}

const sampleSection = "## Issues\n\nA Story is value.\n\n```\n## not a heading\n```\n\nA Task is work.\n"

// Scenario: One of loom's own issues (spec agent-sandbox).
func TestConventionsComeFromLoomsMainNotTheCommit(t *testing.T) {
	s := asking(map[string]string{"FACTORY.md": "It greets.\n", "docs/conventions.md": "## Issues\n\nThe commit's own words.\n"})
	j := runStep(t, s, onGreetIssue(t), nil)
	wantTold(t, j, instructions+"\n\n"+conventionsIntroText+"\n\n"+sampleSection+
		"\nAbout the repository, from its FACTORY.md:\n\nIt greets.\n\n"+toldGreetIssue)
	for _, not := range []string{"The commit's own words", "Pull requests", "Introduction."} {
		if strings.Contains(j.log, "told: ") && strings.Contains(strings.SplitN(j.log, "told: ", 2)[1], not) {
			t.Errorf("the agent is told %q", not)
		}
	}
}

// Scenario: A repository without the conventions (spec agent-sandbox).
func TestConventionsInARepositoryWithoutThem(t *testing.T) {
	j := runStep(t, asking(nil), onGreetIssue(t), nil)
	wantTold(t, j, instructions+"\n\n"+conventionsIntroText+"\n\n"+sampleSection+"\n"+toldGreetIssue)
}

// Scenario: The conventions change (spec agent-sandbox).
func TestChangedConventionsAreToldAtOnce(t *testing.T) {
	s := asking(nil)
	s.conventions = "## Issues\n\nA Story is a lot of value.\n\n## Other\n\nx\n"
	j := runStep(t, s, onGreetIssue(t), nil)
	wantTold(t, j, instructions+"\n\n"+conventionsIntroText+"\n\n## Issues\n\nA Story is a lot of value.\n\n"+toldGreetIssue)
}

// Scenario: A step that doesn't ask for the conventions (spec agent-sandbox).
func TestNoConventionsWithoutAsking(t *testing.T) {
	j := runStep(t, factoryStep(map[string]string{"FACTORY.md": "It greets.\n"}), onGreetIssue(t), nil)
	wantTold(t, j, instructions+"\n\nAbout the repository, from its FACTORY.md:\n\nIt greets.\n\n"+toldGreetIssue)
	if strings.Contains(j.log, "Story is value") {
		t.Errorf("the log holds the conventions:\n%s", j.log)
	}
}

// Scenario: No conventions to give (spec agent-sandbox), for a file without the section and for no file.
func TestNoConventionsToGive(t *testing.T) {
	for name, s := range map[string]step{
		"no section": func() step { s := asking(nil); s.conventions = "# Conventions\n\n## Pull requests\n\nx\n"; return s }(),
		"no file":    func() step { s := asking(nil); s.noConventions = true; return s }(),
	} {
		t.Run(name, func(t *testing.T) {
			j := runStep(t, s, onGreetIssue(t), nil)
			if j.code == 0 {
				t.Fatalf("the job succeeded:\n%s", j.log)
			}
			if !strings.Contains(j.log, "docs/conventions.md") || strings.Contains(j.log, "told: ") {
				t.Errorf("the log should say what is missing, and the agent shouldn't start:\n%s", j.log)
			}
			if files, _ := os.ReadDir(j.upload); len(files) != 0 {
				t.Errorf("the job uploads %v", files)
			}
		})
	}
}

// Case 2.4: with the definitions and docs/conventions.md of this repository, each of the steps is told its section "Issues".
func TestSplitAndProposeAreToldTheSectionOfThisRepository(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "conventions.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, rest, _ := strings.Cut("\n"+string(data), "\n## Issues\n")
	section, _, _ := strings.Cut(rest, "\n## ")
	want := "## Issues\n" + strings.TrimRight(section, "\n") + "\n"
	for _, name := range []string{"split", "propose"} {
		for _, repository := range []string{"tunnel49/loom", "tunnel49/loom-e2e"} {
			t.Run(name+" "+repository, func(t *testing.T) {
				s := step{definition: sandboxStep(t, name), commit: map[string]string{"docs/notes.md": "notes\n"}}
				s.conventions = string(data)
				issue := githubtest.Issue{Title: "Count words", Body: "Count the words.\n\n## Change\ncount-words\n", Author: "ada", InLoom: repository == "tunnel49/loom"}
				if name == "split" {
					issue.Body = "Count the words.\n"
				}
				env := map[string]string{
					"STEP": name, "REPOSITORY": repository, "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
					"GITHUB_API_URL": githubtest.GitHub(t, issue, map[string]string{"ada": "admin"}),
				}
				if name == "split" {
					t.Setenv("ANSWER", `,"structured_output":{"tasks":[],"unclear":[]}`)
				} else {
					t.Setenv("ANSWER", `,"structured_output":{"report":"Nothing to write."}`)
				}
				j := runStep(t, s, env, nil)
				if j.code != 0 {
					t.Fatalf("exit code %d:\n%s", j.code, j.log)
				}
				_, told, _ := strings.Cut(j.log, "told: ")
				if !strings.Contains(told, conventionsIntroText+"\n\n"+want+"\n") {
					t.Errorf("%s in %s isn't told the section:\n%s", name, repository, j.log)
				}
			})
		}
	}
}
