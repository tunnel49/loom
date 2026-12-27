package act_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
	"github.com/tunnel49/loom/internal/prtext"
)

// designing runs the step propose or record, as loom's main defines it, with the agent trying to write file, and ends as
// Claude Code does with answer, the form it handed back. change changes the act job's environment.
func designing(t *testing.T, name, file, answer string, change map[string]string) job {
	t.Helper()
	t.Setenv("TRY_WRITE", file)
	t.Setenv("ANSWER", `,"structured_output":`+answer)
	if name == "record" {
		d := sandboxStep(t, "record")
		return runStep(t, step{definition: d, commit: map[string]string{"docs/decisions/README.md": "# Rules\n"}, parent: map[string]string{"docs/decisions/README.md": "# Rules\n"}},
			map[string]string{
				"STEP": "record", "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
				"GITHUB_API_URL": githubtest.GitHub(t, recordIssue, map[string]string{"ada": "admin"}),
			}, change)
	}
	return runStep(t, propose(t), onProposal(t), change)
}

const handedTexts = `{"report":"I wrote the change. The Task left open what an empty file counts as, and I chose zero.","pull_request":` +
	`{"title":"words in a file are counted","what":"A new command says how many words a file has. An empty file has none.","why":"Writers have to open an editor to see how long a text is."}}`

var wroteFile = map[string]string{"propose": "openspec/changes/count-words/proposal.md", "record": "docs/decisions/0002-counts/adr.md"}

// textsOf reads texts.sealed of a job, which must not be plaintext.
func textsOf(t *testing.T, j job) prtext.Texts {
	t.Helper()
	sealed, err := os.ReadFile(filepath.Join(j.upload, "texts.sealed"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(sealed), "counted") || strings.Contains(string(sealed), "editor") {
		t.Errorf("texts.sealed is plaintext:\n%s", sealed)
	}
	got, err := prtext.ParseTexts([]byte(handedBackFile(t, j, "texts.sealed")))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// Scenario: The texts for a pull request are handed on (spec step-artifacts).
func TestTheTextsForAPullRequestAreHandedOn(t *testing.T) {
	var want struct {
		Report      string
		PullRequest prtext.Texts `json:"pull_request"`
	}
	if err := json.Unmarshal([]byte(handedTexts), &want); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"propose", "record"} {
		t.Run(name, func(t *testing.T) {
			j := designing(t, name, wroteFile[name], handedTexts, nil)
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			files, err := os.ReadDir(j.upload)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]bool{}
			for _, f := range files {
				got[f.Name()] = true
			}
			if len(got) != 3 || !got["patch.sealed"] || !got["report.sealed"] || !got["texts.sealed"] {
				t.Errorf("the job uploads %v, want the patch, the report and the texts alone", got)
			}
			if p := handedBackFile(t, j, "patch.sealed"); !strings.Contains(p, "diff --git") {
				t.Errorf("patch = %q, want a diff", p)
			}
			if r := handedBackFile(t, j, "report.sealed"); r != want.Report {
				t.Errorf("report = %q, want the agent's words", r)
			}
			if texts := textsOf(t, j); texts != want.PullRequest {
				t.Errorf("texts = %+v, want %+v", texts, want.PullRequest)
			}
		})
	}
}

// Case: Cloud KMS answers 401 from the moment the agent starts (spec step-artifacts). It works for the four decryptions
// and the three keys, the patch's, the report's and the texts', then answers 401 to everything.
func TestSignInRunsOutWhileTheDesignerWorks(t *testing.T) {
	for _, name := range []string{"propose", "record"} {
		t.Run(name, func(t *testing.T) {
			j := designing(t, name, wroteFile[name], handedTexts, map[string]string{"CLOUDKMS_API_URL": envelopetest.ExpiringCloudKMS(t, 7).URL})
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			if got := textsOf(t, j); got.Title != "words in a file are counted" {
				t.Errorf("texts = %+v", got)
			}
		})
	}
}

// Case: the agent changed nothing and handed back its report alone (spec step-artifacts). The job succeeds and hands on the
// report, and no texts.
func TestTheDesignerChangedNothing(t *testing.T) {
	const alone = `{"report":"The Task takes two changes, and I wrote none."}`
	for _, name := range []string{"propose", "record"} {
		t.Run(name, func(t *testing.T) {
			// README.md is open for neither step to write.
			j := designing(t, name, "README.md", alone, nil)
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			if r := handedBackFile(t, j, "report.sealed"); r != "The Task takes two changes, and I wrote none." {
				t.Errorf("report = %q", r)
			}
			if _, err := os.Stat(filepath.Join(j.upload, "texts.sealed")); err == nil {
				t.Error("the job hands on texts that the agent didn't write")
			}
			if p := handedBackFile(t, j, "patch.sealed"); strings.Contains(p, "diff --git") {
				t.Errorf("patch = %q, want none", p)
			}
		})
	}
}

// Without its form the step fails and uploads nothing, as for the step fix.
func TestTheDesignerWithoutItsFormUploadsNothing(t *testing.T) {
	for name, answer := range map[string]string{
		"another form": `{"findings":[]}`,
		"no report":    `{"pull_request":{"title":"a","what":"b","why":"c"}}`,
		"a text more":  `{"report":"x","pull_request":{"title":"a","what":"b","why":"c","how":"d"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			j := designing(t, "propose", wroteFile["propose"], answer, nil)
			files, _ := os.ReadDir(j.upload)
			if j.code == 0 || len(files) != 0 {
				t.Errorf("exit code %d, uploads %v; want a failure and nothing:\n%s", j.code, files, j.log)
			}
		})
	}
}

// holds checks s against the schema of one text, as far as the form says: the length and the pattern.
func holds(t *testing.T, prop map[string]any, s string) bool {
	t.Helper()
	n := float64(utf8.RuneCountInString(s))
	if min, ok := prop["minLength"].(float64); ok && n < min {
		return false
	}
	if max, ok := prop["maxLength"].(float64); ok && n > max {
		return false
	}
	if pattern, ok := prop["pattern"].(string); ok && !regexp.MustCompile(pattern).MatchString(s) {
		return false
	}
	return true
}

// Scenario: What the agent is held to (spec step-result).
func TestWhatTheDesignerIsHeldTo(t *testing.T) {
	for _, name := range []string{"propose", "record"} {
		t.Run(name, func(t *testing.T) {
			j := designing(t, name, wroteFile[name], handedTexts, nil)
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			if !strings.Contains(j.log, "\ntries: 20\n") {
				t.Errorf("want an agent that has 20 tries to get the form right:\n%s", j.log)
			}
			_, line, _ := strings.Cut(j.log, "form: ")
			line, _, _ = strings.Cut(line, "\n")
			var form struct {
				Required   []string
				Properties struct {
					PullRequest struct {
						Required   []string
						Properties map[string]map[string]any
					} `json:"pull_request"`
				}
			}
			if err := json.Unmarshal([]byte(line), &form); err != nil {
				t.Fatalf("the form %q: %v", line, err)
			}
			if len(form.Required) != 1 || form.Required[0] != "report" {
				t.Errorf("the form requires %v, want the report alone", form.Required)
			}
			pr := form.Properties.PullRequest
			if len(pr.Required) != 3 {
				t.Errorf("the pull request's texts required are %v, want all three", pr.Required)
			}
			title := pr.Properties["title"]
			for text, ok := range map[string]bool{
				strings.Repeat("ä", 54): true, strings.Repeat("a", 55): false, "": false,
				"counting fixes #1": false, "a@b": false, "counting is plain": true,
			} {
				if got := holds(t, title, text); got != ok {
					t.Errorf("the form takes the title %q: %v, want %v", text, got, ok)
				}
			}
			for _, field := range []string{"what", "why"} {
				if holds(t, pr.Properties[field], "") || !holds(t, pr.Properties[field], "Words are counted.") {
					t.Errorf("the form's %s should take a text, and no empty one", field)
				}
			}
		})
	}
}

// The steps implement and fix hand on what they did before, and their agents are asked for no title, What or Why (task 2.4).
func TestOtherStepsAreAskedForNoTexts(t *testing.T) {
	for _, name := range []string{"implement", "fix"} {
		d, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", name+".yaml"))
		if err != nil {
			t.Fatal(err)
		}
		def, err := definition.Parse(d)
		if err != nil || def.PullRequest || strings.Contains(def.Instructions, "title, What and Why") {
			t.Errorf("%s: %+v, %v; want a step that asks for no texts", name, def.PullRequest, err)
		}
	}
	j := runStep(t, implement(t), onGreetIssue(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if strings.Contains(j.log, "form: ") || strings.Contains(j.log, "title, What and Why") {
		t.Errorf("the implement agent is asked for a form or for texts:\n%s", j.log)
	}
	if got := handedBackAs(t, j, "patch.sealed"); !strings.Contains(got, "diff --git") {
		t.Errorf("patch = %q", got)
	}
}
