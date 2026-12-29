package act_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/findings"
	"github.com/tunnel49/loom/internal/modelproxy/modelproxytest"
	"github.com/tunnel49/loom/internal/workspace"
)

// review gives the review step as loom's main defines it, for a commit that changed one of its two files.
func review(t *testing.T) step {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "review.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return step{definition: string(d),
		parent: map[string]string{"docs/notes.md": "notes\n", "internal/greet/greet.go": "package greet\n\nconst Name = \"warp\"\n"},
		commit: map[string]string{"docs/notes.md": "notes\n", "internal/greet/greet.go": "package greet\n\nconst Name = \"weft\"\n"}}
}

const handed = `{"findings":[{"weight":"block","place":"internal/greet/greet.go:3","problem":"It greets nobody."}]}`

// Scenario: The prompt of a step that hands back findings (spec agent-sandbox). The scenarios of review-step that
// this once showed run in TestReviewSpec.
func TestReview(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	j := runStep(t, review(t), onGreetIssue(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	for _, want := range []string{"tools: Bash,Read\n", "system prompt: " + findingsPrompt} {
		if !strings.Contains(j.log, want) {
			t.Errorf("the log lacks %q:\n%s", want, j.log)
		}
	}
}

// Scenario: The review's effort (spec review-step).
func TestReviewEffort(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	j := runStep(t, review(t), onGreetIssue(t), nil)
	if !strings.Contains(j.log, "effort: high\n") {
		t.Errorf("want the agent started with the effort high:\n%s", j.log)
	}
}

// Scenario: A definition with an effort (spec agent-sandbox).
func TestDefinitionWithAnEffort(t *testing.T) {
	s := trial
	s.definition = "effort: xhigh\n" + trialFile
	if j := runStep(t, s, nil, nil); !strings.Contains(j.log, "effort: xhigh\n") {
		t.Errorf("want the agent started with the effort xhigh:\n%s", j.log)
	}
}

// Scenario: A definition without one (spec agent-sandbox).
func TestDefinitionWithoutAnEffort(t *testing.T) {
	if j := run(t, nil); strings.Contains(j.log, "effort:") {
		t.Errorf("want the agent started without a level:\n%s", j.log)
	}
}

// Scenarios: The agent answers in another form (spec review-step), A review that writes in its copy (spec agent-sandbox),
// in the containers for real: the agent changes a file, deletes a file and a folder, adds a file in the root, and adds a
// folder with a file in a folder that holds only folders. None of it is refused.
func TestReviewInItsContainer(t *testing.T) {
	finding := func(weight string) modelproxytest.ToolCall {
		return modelproxytest.ToolCall{Name: "StructuredOutput", Input: map[string]any{"findings": []any{
			map[string]any{"weight": weight, "place": "internal/greet/greet.go:3", "problem": "It greets nobody."}}}}
	}
	s := review(t)
	for _, files := range []map[string]string{s.parent, s.commit} {
		files["docs/old.md"] = "old\n"
		files["gone/deep/f.txt"] = "f\n"
	}
	const writes = "cat change.diff && echo x >> docs/notes.md && rm docs/old.md && rm -r gone && echo x > new.md && " +
		"mkdir internal/fresh && echo x > internal/fresh/f.txt && echo \"writes: $((40 + 2)) done\""
	j, a := stepInContainers(t, s, onGreetIssue(t), modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": writes}},
		finding("grave"), finding("block")))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 3 {
		t.Fatalf("the model got %d requests, want 3:\n%s", len(got), j.log)
	}
	if !strings.Contains(got[1].Text, `+const Name = \"weft\"`) || !strings.Contains(got[1].Text, "writes: 42 done") || strings.Contains(got[1].Text, "Permission denied") {
		t.Errorf("want the change shown and none of the writes refused:\n%s", got[1].Text)
	}
	if !strings.Contains(got[2].Text, "Output does not match required schema: /findings/0/weight") {
		t.Errorf("the agent wasn't told what is wrong with its answer:\n%s", got[2].Text)
	}
	// Claude Code gives the fields in an order of its own.
	found, err := findings.Parse([]byte(handedBackAs(t, j, "findings.sealed")))
	want := []findings.Finding{{Weight: "block", Place: "internal/greet/greet.go:3", Problem: "It greets nobody."}}
	if err != nil || !slices.Equal(found, want) {
		t.Errorf("findings = %+v, %v; want %+v", found, err, want)
	}
}

// Scenario: The sign-in runs out during a review (spec step-artifacts). Cloud KMS works for the four
// decryptions and the one key, then answers 401 to everything.
func TestSignInRunsOutDuringAReview(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	j := runStep(t, review(t), onGreetIssue(t), map[string]string{"CLOUDKMS_API_URL": envelopetest.ExpiringCloudKMS(t, 5).URL})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := handedBackAs(t, j, "findings.sealed"); got != handed {
		t.Errorf("findings = %s, want %s", got, handed)
	}
}

// sandboxStep reads the definition of a step as loom's main has it.
func sandboxStep(t *testing.T, name string) string {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", name+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(d)
}

// Scenario: The same question on another model (spec review-step).
func TestSecondModelIsNotAReviewer(t *testing.T) {
	dir := filepath.Join("..", "..", "config", "sandbox")
	files, err := filepath.Glob(filepath.Join(dir, "*.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".yaml")
		d, err := definition.Parse([]byte(sandboxStep(t, name)))
		if err != nil {
			t.Fatal(err)
		}
		if d.Result == definition.Findings {
			got = append(got, name)
		}
	}
	for _, want := range []string{"review", "review-general", "review-with-history"} {
		if !slices.Contains(got, want) {
			t.Errorf("reviewers = %v, lack %s", got, want)
		}
	}
	if slices.Contains(got, "review-second-model") {
		t.Errorf("reviewers = %v, review-second-model is among them", got)
	}
}

// Scenario: The general review (spec review-step).
func TestGeneralReviewDefinition(t *testing.T) {
	a, err := definition.Parse([]byte(sandboxStep(t, "review")))
	if err != nil {
		t.Fatal(err)
	}
	g, err := definition.Parse([]byte(sandboxStep(t, "review-general")))
	if err != nil {
		t.Fatal(err)
	}
	if a.Model != g.Model || a.Effort != g.Effort || a.Result != g.Result || !reflect.DeepEqual(a.Permissions, g.Permissions) {
		t.Errorf("model, effort, result or files differ:\n%+v\n%+v", a, g)
	}
	if g.Effort != "high" || g.Result != definition.Findings {
		t.Errorf("effort %q, result %q", g.Effort, g.Result)
	}
	const fact = "a commit's id has 64 hexadecimal digits"
	if !strings.Contains(strings.ToLower(g.Instructions), fact) {
		t.Errorf("the general review's instructions lack the fact about 64 digits")
	}
	if strings.Contains(strings.ToLower(a.Instructions), "64 hexadecimal") {
		t.Errorf("review is told the facts")
	}
}

// Scenario: What a general review is given (spec review-step).
func TestGeneralReviewIsGiven(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	s := review(t)
	s.definition = sandboxStep(t, "review-general")
	j := runStep(t, s, onGreetIssue(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	for _, want := range []string{"./docs/notes.md\n", "./internal/greet/greet.go\n", "./change.diff\n", greetIssue.Body,
		"model: claude-opus-5-6\n", "effort: high\n", "64 hexadecimal digits"} {
		if !strings.Contains(j.log, want) {
			t.Errorf("the log lacks %q:\n%s", want, j.log)
		}
	}
	diff, err := os.ReadFile(filepath.Join(j.workspace, "change.diff"))
	if err != nil || !strings.Contains(string(diff), `+const Name = "weft"`) || strings.Contains(string(diff), "notes.md") {
		t.Errorf("change.diff = %q, %v; want only the one file's change", diff, err)
	}
	// The reviewer can write to all of it: what the stand-in agent wrote is there.
	for name, content := range s.commit {
		if got, err := os.ReadFile(filepath.Join(j.workspace, name)); err != nil || string(got) != content+"Changed in the sandbox.\n" {
			t.Errorf("%s = %q, %v; want it as it was, with what the agent wrote", name, got, err)
		}
	}
}

// refusal is the last line of Claude Code when the model refused: the exit code is 1.
const refusal = `{"type":"result","subtype":"success","is_error":true,"stop_reason":"refusal","result":"refused"}`

// Scenario: The reviewer's model refuses (spec review-step).
func TestReviewerModelRefuses(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	t.Setenv("LAST_LINE", refusal)
	t.Setenv("EXIT", "1")
	j := runStep(t, review(t), onGreetIssue(t), nil)
	if j.code == 0 || !strings.Contains(j.log, "::error::act: the model claude-opus-5-6 refused the request") {
		t.Errorf("exit code %d; want a failure that names the model and says it refused:\n%s", j.code, j.log)
	}
	if files, err := os.ReadDir(j.upload); err != nil || len(files) > 0 {
		t.Errorf("the job uploads %v, %v", files, err)
	}
}

// Scenario: No other model for a review (spec review-step).
func TestReviewStaysOnItsModel(t *testing.T) {
	t.Setenv("ANSWER", `,"structured_output":`+handed)
	j := runStep(t, review(t), onGreetIssue(t), nil)
	if !strings.Contains(j.log, `settings: {"switchModelsOnFlag":false}`+"\n") {
		t.Errorf("want Claude Code told not to switch models:\n%s", j.log)
	}
}

// Scenario: A step that isn't a review (spec review-step).
func TestPatchStepToldNothingOfRefusals(t *testing.T) {
	j := run(t, nil)
	if strings.Contains(j.log, "settings:") {
		t.Errorf("want Claude Code told nothing about refusals:\n%s", j.log)
	}
}

// Scenario: The three reviewers' definitions (spec agent-sandbox): each, from loom's main, is accepted and builds the
// workspace of a commit with files at several depths, a link, an .env file and a key: it holds change.diff and every
// file but those three, and every file and folder in it is writable.
func TestReviewersDefinitionsAreWritable(t *testing.T) {
	files := []string{"README.md", "docs/notes.md", "internal/greet/greet.go", "a/b/c/d.txt", "cmd/tool/main.go"}
	for _, name := range []string{"review", "review-general", "review-with-history"} {
		t.Run(name, func(t *testing.T) {
			d, err := definition.Parse([]byte(sandboxStep(t, name)))
			if err != nil {
				t.Fatal(err)
			}
			if d.Result != definition.Findings {
				t.Fatalf("result %q, want findings", d.Result)
			}
			src, dst := t.TempDir(), t.TempDir()
			put := func(rel string) {
				p := filepath.Join(src, filepath.FromSlash(rel))
				if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			for _, f := range append(slices.Clone(files), ".env", "deploy/server.key", "change.diff") {
				put(f)
			}
			if err := os.Symlink("/etc/passwd", filepath.Join(src, "link")); err != nil {
				t.Fatal(err)
			}
			if err := workspace.Build(src, dst, d); err != nil {
				t.Fatal(err)
			}
			var got, folders []string
			err = filepath.WalkDir(dst, func(p string, e fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				rel, _ := filepath.Rel(dst, p)
				info, err := e.Info()
				if err != nil {
					return err
				}
				if info.Mode().Perm()&0o020 == 0 {
					t.Errorf("%s is %v, not writable by the group", rel, info.Mode())
				}
				if e.IsDir() {
					folders = append(folders, rel)
				} else {
					got = append(got, filepath.ToSlash(rel))
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			want := append(slices.Clone(files), "change.diff")
			slices.Sort(want)
			slices.Sort(got)
			if !slices.Equal(got, want) {
				t.Errorf("files = %v, want %v", got, want)
			}
			if !slices.Contains(folders, ".") || !slices.Contains(folders, "a") {
				t.Errorf("folders = %v; want the root and a", folders)
			}
		})
	}
}

// Scenario: What a reviewer is told about its copy (spec agent-sandbox).
func TestReviewersPromptSaysTheCopyIsWritable(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "prompt-findings.md"))
	if err != nil {
		t.Fatal(err)
	}
	const want = "You work in a copy of the repository. You can run things there, and write anywhere in it and in `/tmp`. When you finish, the factory takes the list of findings you hand back, and throws away the copy and all else that you wrote. Nobody can answer questions while you work."
	if !strings.Contains(string(b), want) || strings.Contains(string(b), "not change") {
		t.Errorf("the prompt lacks the paragraph, or says the copy can't be changed:\n%s", b)
	}
}
