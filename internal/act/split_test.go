package act_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
	"github.com/tunnel49/loom/internal/tasks"
)

// splitting is the step split as loom's main defines it, for a commit with code and docs.
func splitting(t *testing.T) step {
	t.Helper()
	return step{definition: sandboxStep(t, "split"),
		commit: map[string]string{"docs/notes.md": "notes\n", "internal/greet/greet.go": "package greet\n"}}
}

// onStory gives the environment of the prepare job for the step split on an issue with two sub-issues.
func onStory(t *testing.T) map[string]string {
	t.Helper()
	story := githubtest.Issue{Title: greetIssue.Title, Body: greetIssue.Body, Author: "ada", SubIssues: []githubtest.SubIssue{
		{Number: 12, State: "OPEN", Title: "Greet once", Body: "Say hello once.", Author: "ada"},
		{Number: 13, State: "CLOSED", Reason: "NOT_PLANNED", Title: "Greet twice", Body: "Say hello twice.", Author: "wren"}}}
	return map[string]string{
		"STEP": "split", "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, story, map[string]string{"ada": "admin", "wren": "write"}),
	}
}

const twoEmptyLists = `{"cases":["On 2 May a writer sent a text that was four pages too long, and it came back. If the Story had been done, they would have seen the length before sending it."],"turned_down":"","tasks":[],"unclear":[]}`

const turnedDown = `{"cases":[],"turned_down":"This is a Proposal, since it holds more than one Story.","tasks":[],"unclear":[]}`

const someTasks = `{"cases":["On 2 May a writer sent a text that was four pages too long, and it came back. If the Story had been done, they would have seen the length before sending it."],"turned_down":"","tasks":[{"title":"Words in a file are counted","gives":"Writers see how long a text is.",` +
	`"assumes":["A missing file is an error, since the other commands treat it so."],"must_hold":["Empty lines don't count."],` +
	`"done_when":["Counting a file of three words prints 3."],"change":"count-words","after":[]},` +
	`{"title":"Words are counted in a folder","gives":"Writers count a folder.","assumes":[],"must_hold":[],"done_when":["A folder of two files prints both counts."],` +
	`"change":"count-folder","after":["count-words"]}],` +
	`"unclear":[{"question":"What about a missing file?","suggestion":"Fail and name it."}]}`

// Scenarios: Open and closed sub-issues (spec agent-sandbox), and The prompt of a step that hands back Tasks.
func TestTheSplitAgentIsToldTheSubIssues(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+twoEmptyLists)
	j := runStep(t, splitting(t), onStory(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	_, told, _ := strings.Cut(j.log, "told: ")
	told, _, _ = strings.Cut(told, "<end>\n")
	at := 0
	for _, part := range []string{"# Greet by name", "tunnel49/loom#12 (open)", "# Greet once\n\nSay hello once.",
		"tunnel49/loom#13 (closed as not planned)", "# Greet twice\n\nSay hello twice."} {
		i := strings.Index(told[at:], part)
		if i < 0 {
			t.Fatalf("%q is missing or out of order in:\n%s", part, told)
		}
		at += i
	}
	for _, want := range []string{"model: claude-opus-5-6\n", "tools: Bash,Read\n", "system prompt: " + tasksPrompt + "\n"} {
		if !strings.Contains(j.log, want) {
			t.Errorf("the log lacks %q:\n%s", want, j.log)
		}
	}
	for _, not := range []string{"system prompt: " + prompt + "<end>", "system prompt: " + findingsPrompt, "system prompt: " + answerPrompt} {
		if strings.Contains(j.log, not) {
			t.Errorf("the agent got another prompt, %q:\n%s", not, j.log)
		}
	}
}

// Scenario: The prompt of a step that hands back Tasks (spec agent-sandbox), with loom's own prompt file.
func TestTheTasksPromptIsLooms(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "prompt-tasks.md"))
	if err != nil || !strings.HasPrefix(string(data), "You carry out one step of a software factory: splitting a Story into Tasks.") {
		t.Errorf("prompt-tasks.md = %q, %v", data, err)
	}
}

// Scenarios: Tasks and a question (spec step-result) and Downloading a run's artifacts (spec step-artifacts), for what the act
// job uploads: the Tasks, encrypted, and nothing else.
func TestTheSplitAgentHandsBackTasks(t *testing.T) {
	for name, handed := range map[string]string{"tasks and a question": someTasks, "two empty lists": twoEmptyLists, "a Story turned down": turnedDown} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("ANSWER", `,"structured_output":`+handed)
			j := runStep(t, splitting(t), onStory(t), nil)
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			if got := strings.Join(uploaded(t, j), " "); got != "tasks.sealed" {
				t.Fatalf("the job uploads %s, want the Tasks alone", got)
			}
			got := handedBackFile(t, j, "tasks.sealed")
			r, err := tasks.Parse([]byte(got))
			want, werr := tasks.Parse([]byte(handed))
			if err != nil || werr != nil || !reflect.DeepEqual(r, want) {
				t.Errorf("handed on %s, %v; want %s", got, err, handed)
			}
		})
	}
}

// Scenario: No Tasks handed back, as for the other kinds of result.
func TestNoTasksHandedBack(t *testing.T) {
	j := runStep(t, splitting(t), onStory(t), nil)
	if j.code == 0 || !strings.Contains(j.log, "::error::act: the agent stopped without handing back Tasks") {
		t.Errorf("exit code %d; want a failure that says so:\n%s", j.code, j.log)
	}
	if got := uploaded(t, j); len(got) > 0 {
		t.Errorf("the job uploads %v", got)
	}
}

// The step's definition is as the spec says.
func TestTheSplitDefinition(t *testing.T) {
	d, err := definition.Parse([]byte(sandboxStep(t, "split")))
	if err != nil {
		t.Fatal(err)
	}
	if d.Model != "claude-opus-5-6" || !d.SubIssues || d.Discussion || d.Result != definition.Tasks || !reflect.DeepEqual(d.Permissions.Readable, []string{"/"}) ||
		len(d.Permissions.Writable) > 0 || len(d.Policy.Allow) > 0 {
		t.Errorf("definition = %+v", d)
	}
}
