package act_test

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/tunnel49/loom/internal/definition"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/answer"
	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/modelproxy/modelproxytest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

// discuss gives the discuss step as loom's main defines it, for a commit with code and docs.
func discuss(t *testing.T) step {
	t.Helper()
	return step{definition: sandboxStep(t, "discuss"),
		commit: map[string]string{"docs/notes.md": "notes\n", "internal/greet/greet.go": "package greet\n\nconst Name = \"weft\"\n"}}
}

// discussion is the issue greetIssue with a comment by someone with Write in loom.
var discussion = githubtest.Issue{Title: greetIssue.Title, Body: greetIssue.Body, Author: "ada",
	Comments: []githubtest.Text{{Body: "Does it greet twice?", Author: "wren", At: "2026-12-03T01:00:00Z"}}}

// onDiscussion gives the environment of the prepare job for the step discuss on discussion.
func onDiscussion(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{
		"STEP": "discuss", "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, discussion, map[string]string{"ada": "admin", "wren": "write"}),
	}
}

const (
	someAnswer = `{"replies":[{"asked":"Does it greet twice?","reply":"No, once."}],"understood":["Only one name."],` +
		`"questions":[{"question":"What about no name?","suggestion":"Say hello to nobody."}],"open":["Whether it shouts."]}`
	nothingNeeded = `{"replies":[],"understood":[],"questions":[],"open":[]}`
	readTo        = "https://github.com/tunnel49/loom-e2e/issues/7#issuecomment-4000000000"
)

// uploaded gives the names of the files the act job uploads.
func uploaded(t *testing.T, j job) []string {
	t.Helper()
	files, err := os.ReadDir(j.upload)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name())
	}
	return names
}

// Scenarios: What the discuss agent is asked, Told when nothing needs an answer (spec discuss-step), and The prompt of a step
// that hands back an answer (spec agent-sandbox).
func TestWhatTheDiscussAgentIsAsked(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+nothingNeeded)
	j := runStep(t, discuss(t), onDiscussion(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	_, told, _ := strings.Cut(j.log, "told: ")
	told, _, _ = strings.Cut(told, "<end>\n")
	instructions := sandboxStep(t, "discuss")
	_, wantInstructions, _ := strings.Cut(instructions, "instructions: |\n")
	wantInstructions, _, _ = strings.Cut(wantInstructions, "\nmodel:")
	wantInstructions = strings.ReplaceAll(wantInstructions, "\n  ", "\n")
	wantInstructions = strings.TrimPrefix(wantInstructions, "  ")
	if !strings.HasPrefix(told, wantInstructions) {
		t.Errorf("the agent isn't told the step's instructions first:\n%s", told)
	}
	rest := told[len(wantInstructions):]
	for _, want := range []string{"# Greet by name", greetIssue.Body, "wren wrote this comment (https://github.com/tunnel49/loom-e2e/issues/7#issuecomment-4000000000):\n\nDoes it greet twice?"} {
		if !strings.Contains(rest, want) {
			t.Errorf("the agent isn't told %q after the instructions:\n%s", want, rest)
		}
	}
	for _, want := range []string{"model: claude-opus-5-6\n", "tools: Bash,Read\n", "system prompt: " + answerPrompt} {
		if !strings.Contains(j.log, want) {
			t.Errorf("the log lacks %q:\n%s", want, j.log)
		}
	}
	if strings.Contains(j.log, "system prompt: "+prompt+"<end>") || strings.Contains(j.log, "system prompt: "+findingsPrompt) {
		t.Errorf("the agent got another prompt:\n%s", j.log)
	}
	if !strings.Contains(told, `Leave all four empty when nothing needs an answer, as after "thanks" or a remark between people.`) {
		t.Errorf("the agent isn't told to leave every part empty when nothing needs an answer:\n%s", told)
	}
}

// Scenario: The prompt of a step that hands back an answer (spec agent-sandbox), with loom's own prompt file.
func TestTheAnswerPromptIsLooms(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "prompt-answer.md"))
	if err != nil || !strings.HasPrefix(string(data), "You carry out one step of a software factory: answering what people wrote on a GitHub issue.") {
		t.Errorf("prompt-answer.md = %q, %v", data, err)
	}
}

// Scenario: What the discuss agent can change (spec discuss-step): the agent finds the whole commit, and the stand-in for
// Claude Code writes where the group may, which is nowhere.
func TestWhatTheDiscussAgentCanChange(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+nothingNeeded)
	t.Setenv("TRY_WRITE", "internal/greet/greet.go\ndocs/notes.md\nnew.md")
	s := discuss(t)
	j := runStep(t, s, onDiscussion(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	for _, want := range []string{"./docs/notes.md\n", "./internal/greet/greet.go\n"} {
		if !strings.Contains(j.log, want) {
			t.Errorf("the agent doesn't find %q:\n%s", want, j.log)
		}
	}
	for name, content := range s.commit {
		if got, err := os.ReadFile(filepath.Join(j.workspace, name)); err != nil || string(got) != content {
			t.Errorf("%s = %q, %v; want it as it was", name, got, err)
		}
	}
	if _, err := os.Stat(filepath.Join(j.workspace, "new.md")); err == nil {
		t.Error("a file was added")
	}
}

// Scenarios: An answer, Only questions, Nothing needs an answer (spec discuss-step), and Downloading a run's artifacts (spec
// step-artifacts) for what the act job uploads.
func TestTheDiscussAgentHandsBackAnAnswer(t *testing.T) {
	two := `{"replies":[],"understood":[],"questions":[{"question":"A?","suggestion":"Yes."},{"question":"B?","suggestion":"No."}],"open":[]}`
	for name, handed := range map[string]string{"an answer": someAnswer, "only questions": two, "nothing needs an answer": nothingNeeded} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("ANSWER", `,"structured_output":`+handed)
			j := runStep(t, discuss(t), onDiscussion(t), nil)
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			// No patch and no report, and the address of the comment goes on as it came.
			if got := strings.Join(uploaded(t, j), " "); got != "answer.sealed read-to.md.sealed" {
				t.Fatalf("the job uploads %s, want the answer and the address alone", got)
			}
			got := handedBackFile(t, j, "answer.sealed")
			a, err := answer.Parse([]byte(got))
			want, werr := answer.Parse([]byte(handed))
			if err != nil || werr != nil || !bytes.Equal(mustMarshal(t, a), mustMarshal(t, want)) {
				t.Errorf("handed on %s, %v; want %s", got, err, handed)
			}
			sealed, err := os.ReadFile(filepath.Join(j.upload, "read-to.md.sealed"))
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(sealed, []byte("tunnel49")) {
				t.Error("the address is plaintext")
			}
			if p, err := envelope.Open(context.Background(), j.kms, sealed); err != nil || string(p) != readTo {
				t.Errorf("the address = %q, %v; want %q", p, err, readTo)
			}
		})
	}
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// Scenario: No answer handed back (spec discuss-step).
func TestNoAnswerHandedBack(t *testing.T) {
	j := runStep(t, discuss(t), onDiscussion(t), nil)
	if j.code == 0 || !strings.Contains(j.log, "::error::act: the agent stopped without handing back an answer") {
		t.Errorf("exit code %d; want a failure that says so:\n%s", j.code, j.log)
	}
	if got := uploaded(t, j); len(got) > 0 {
		t.Errorf("the job uploads %v", got)
	}
}

// Unlike a review, the step is told nothing of refusals, so it may go on with another model after one.
func TestDiscussMayGoOnWithAnotherModel(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+nothingNeeded)
	j := runStep(t, discuss(t), onDiscussion(t), nil)
	if strings.Contains(j.log, "settings:") {
		t.Errorf("the agent is told not to switch models:\n%s", j.log)
	}
}

// Scenario: A question without a suggestion (spec discuss-step), and What the discuss agent can change, in the containers
// for real: Claude Code refuses the answer with the schema, and the agent hands it back again.
func TestDiscussInItsContainer(t *testing.T) {
	answerOf := func(suggestion string) modelproxytest.ToolCall {
		question := map[string]any{"question": "What about no name?"}
		if suggestion != "" {
			question["suggestion"] = suggestion
		}
		return modelproxytest.ToolCall{Name: "StructuredOutput", Input: map[string]any{"replies": []any{}, "understood": []any{},
			"questions": []any{question}, "open": []any{}}}
	}
	j, a := stepInContainers(t, discuss(t), onDiscussion(t), modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "cat docs/notes.md; echo x >> docs/notes.md; echo x >> internal/greet/greet.go; echo x > new.md"}},
		answerOf(""), answerOf("Say hello to nobody.")))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 3 {
		t.Fatalf("the model got %d requests, want 3:\n%s", len(got), j.log)
	}
	if !strings.Contains(got[1].Text, "notes") || strings.Count(got[1].Text, "Permission denied") != 3 {
		t.Errorf("want the file read and all three writes refused:\n%s", got[1].Text)
	}
	if !strings.Contains(got[2].Text, "Output does not match required schema: /questions/0") {
		t.Errorf("the agent wasn't told what is wrong with its answer:\n%s", got[2].Text)
	}
	handed, err := answer.Parse([]byte(handedBackFile(t, j, "answer.sealed")))
	if err != nil || len(handed.Questions) != 1 || handed.Questions[0].Suggestion != "Say hello to nobody." {
		t.Errorf("answer = %+v, %v", handed, err)
	}
}

// Scenarios: What the discuss agent is asked (spec discuss-step): the step's definition is as the spec says.
func TestTheDiscussDefinition(t *testing.T) {
	d, err := definition.Parse([]byte(sandboxStep(t, "discuss")))
	if err != nil {
		t.Fatal(err)
	}
	if d.Model != "claude-opus-5-6" || !d.Discussion || d.Result != definition.Answer || !reflect.DeepEqual(d.Permissions.Readable, []string{"/"}) ||
		len(d.Permissions.Writable) > 0 || len(d.Policy.Allow) > 0 {
		t.Errorf("definition = %+v", d)
	}
	if !strings.HasPrefix(d.Instructions, "Answer the discussion on the issue below, for the people who wrote in it.\n\n") ||
		!strings.Contains(d.Instructions, "- open: what else isn't settled yet, and can wait\n\nLeave a part empty") {
		t.Errorf("instructions = %q", d.Instructions)
	}
}
