package finalize_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/finalize"
)

const (
	answerHanded = `{"replies":[{"asked":"Does it count empty lines?","reply":"Yes, as wc does."}],"understood":["Only words count."],` +
		`"questions":[{"question":"What about a missing file?","suggestion":"Fail and name it."}],"open":["Whether it reads standard input."]}`
	oneQuestion = `{"replies":[],"understood":[],"questions":[{"question":"A file?","suggestion":"Name it."}],"open":[]}`
	allEmpty    = `{"replies":[],"understood":[],"questions":[],"open":[]}`
	newest      = "https://github.com/tunnel49/loom/issues/7#issuecomment-4000000002"
)

// runAnswer runs the finalize job for the step discuss, whose act job handed back handed and whose prepare job read up to
// readTo, which it hands on sealed unless it is nil. GitHub is a server that fails the test at any call. It gives the job
// and the answer.json it left to upload, empty when there is none.
func runAnswer(t *testing.T, handed string, readTo *string) (j job, handedOn string) {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 0)
	seal := func(s string) string {
		sealed, err := envelope.Seal(context.Background(), kms, []byte(s))
		if err != nil {
			t.Fatal(err)
		}
		return string(sealed)
	}
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("the job called GitHub: %s %s", r.Method, r.URL)
	}))
	t.Cleanup(github.Close)
	loom, artifact, upload, temp := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	write(t, loom, map[string]string{"config/sandbox/discuss.yaml": "instructions: Answer it.\ndiscussion: true\nresult: answer\n"})
	files := map[string]string{"answer.sealed": seal(handed)}
	if readTo != nil {
		files["read-to.md.sealed"] = seal(*readTo)
	}
	write(t, artifact, files)
	env := map[string]string{
		"STEP": "discuss", "REPOSITORY": "tunnel49/loom", "COMMIT": "c0ff33", "ISSUE": "7", "ARTIFACT_DIR": artifact, "UPLOAD_DIR": upload,
		"COMMIT_DIR": t.TempDir(), "GITHUB_OUTPUT": filepath.Join(t.TempDir(), "outputs"), "RUNNER_TEMP": temp, "GITHUB_API_URL": github.URL,
		"ARTIFACT_KEY": kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	var log bytes.Buffer
	code := finalize.Main(loom, func(name string) string { return env[name] }, &log)
	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return string(data)
	}
	if left, err := os.ReadDir(temp); err != nil || len(left) > 0 {
		t.Errorf("the job left %v in RUNNER_TEMP, %v", left, err)
	}
	return job{code, log.String(), read(env["GITHUB_OUTPUT"])}, read(filepath.Join(upload, "answer.json"))
}

// Scenario: An answer on the run page (spec step-result).
func TestAnAnswerOnTheRunPage(t *testing.T) {
	j, _ := runAnswer(t, answerHanded, &[]string{newest}[0])
	got := j.onRunPage(t, "notice")
	for _, want := range []string{"Does it count empty lines?", "Yes, as wc does.", "Only words count.", "What about a missing file?",
		"Fail and name it.", "Whether it reads standard input."} {
		if !strings.Contains(got, want) {
			t.Errorf("the run page lacks %q:\n%s", want, got)
		}
	}
	if j.code != 0 || j.outputs != "result=answer\n" {
		t.Errorf("exit code %d, job outputs %q", j.code, j.outputs)
	}
}

// Scenario: Nothing to answer (spec step-result).
func TestNothingToAnswer(t *testing.T) {
	j, _ := runAnswer(t, allEmpty, &[]string{""}[0])
	if got := j.onRunPage(t, "notice"); j.code != 0 || got != "Nothing needs an answer." {
		t.Errorf("exit code %d, run page %q", j.code, got)
	}
}

// Scenario: An answer in the wrong form (spec step-result), for each of the three.
func TestAnAnswerInTheWrongForm(t *testing.T) {
	for name, c := range map[string]struct{ handed, says string }{
		"not an answer":             {`{"findings":[]}`, "isn't in the right form"},
		"not json":                  {`--- a patch`, "isn't in the right form"},
		"one part lacking":          {`{"replies":[],"understood":[],"questions":[]}`, "no list open"},
		"a question, no suggestion": {`{"replies":[],"understood":[],"questions":[{"question":"A file?"}],"open":[]}`, "question 1 has no suggestion"},
		"a blank suggestion":        {`{"replies":[],"understood":[],"questions":[{"question":"A file?","suggestion":" "}],"open":[]}`, "question 1 has no suggestion"},
		"an empty text":             {`{"replies":[],"understood":[""],"questions":[],"open":[]}`, "understood 1 is empty"},
		"another name":              {`{"replies":[],"understood":[],"questions":[],"open":[],"note":"x"}`, "isn't in the right form"},
	} {
		t.Run(name, func(t *testing.T) {
			j, handedOn := runAnswer(t, c.handed, &[]string{newest}[0])
			if got := j.onRunPage(t, "error"); j.code == 0 || !strings.Contains(got, c.says) {
				t.Errorf("exit code %d, run page %q; want a failure that says %q", j.code, got, c.says)
			}
			if handedOn != "" || j.outputs != "" {
				t.Errorf("answer.json = %q, job outputs %q; want none", handedOn, j.outputs)
			}
		})
	}
}

// Scenario: An answer that holds a workflow command (spec step-result).
func TestAnAnswerThatHoldsAWorkflowCommand(t *testing.T) {
	handed := `{"replies":[{"asked":"A?","reply":"Yes.\n::error::fake\n::stop-commands::x"}],"understood":[],"questions":[],"open":[]}`
	j, _ := runAnswer(t, handed, &[]string{newest}[0])
	// onRunPage fails unless the log is a single notice: no line of it starts a command of its own.
	if got := j.onRunPage(t, "notice"); j.code != 0 || !strings.Contains(got, "\n::error::fake\n") {
		t.Errorf("exit code %d, run page %q; want the line shown", j.code, got)
	}
	if strings.Count(j.log, "\n") != 1 {
		t.Errorf("the log has more than one line:\n%s", j.log)
	}
}

// Scenario: No right to write (spec step-result): the job calls no GitHub (runAnswer's server fails the test at a call) and
// has no token to do it with. The sign-ins in finalize.yaml are checked in internal/settings.
func TestNoRightToWrite(t *testing.T) {
	j, _ := runAnswer(t, answerHanded, &[]string{newest}[0])
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
}

// Scenario: An answer that is handed on (spec step-result), for the answer with one question, and for the empty one.
func TestAnAnswerThatIsHandedOn(t *testing.T) {
	for name, c := range map[string]struct {
		handed string
		needed bool
	}{"one question": {oneQuestion, true}, "all four empty": {allEmpty, false}} {
		t.Run(name, func(t *testing.T) {
			j, handedOn := runAnswer(t, c.handed, &[]string{newest}[0])
			if j.code != 0 {
				t.Fatalf("exit code %d:\n%s", j.code, j.log)
			}
			var got map[string]json.RawMessage
			if err := json.Unmarshal([]byte(handedOn), &got); err != nil {
				t.Fatalf("answer.json = %q: %v", handedOn, err)
			}
			var want map[string]json.RawMessage
			if err := json.Unmarshal([]byte(c.handed), &want); err != nil {
				t.Fatal(err)
			}
			for part, text := range want {
				if string(got[part]) != string(text) {
					t.Errorf("%s = %s, want %s", part, got[part], text)
				}
			}
			if needed := string(got["needed"]); needed != map[bool]string{true: "true", false: "false"}[c.needed] {
				t.Errorf("needed = %s", needed)
			}
			if string(got["read_to"]) != `"`+newest+`"` || len(got) != 6 {
				t.Errorf("answer.json = %q; want the four lists, needed and read_to", handedOn)
			}
		})
	}
}

// Scenarios: A comment that comes later, A comment that was left out (spec step-result): what finalize names is what the
// prepare job handed on, which it opens and nothing else.
func TestTheArtifactNamesWhatPrepareRead(t *testing.T) {
	_, handedOn := runAnswer(t, allEmpty, &[]string{"https://example.test/the-one-before"}[0])
	if !strings.Contains(handedOn, `"read_to":"https://example.test/the-one-before"`) {
		t.Errorf("answer.json = %q", handedOn)
	}
}

// Scenario: No comment to name (spec step-result).
func TestNoCommentToName(t *testing.T) {
	j, handedOn := runAnswer(t, oneQuestion, &[]string{""}[0])
	if j.code != 0 || !strings.Contains(handedOn, `"read_to":""`) || !strings.Contains(handedOn, `"A file?"`) {
		t.Errorf("exit code %d, answer.json = %q", j.code, handedOn)
	}
}

// The prepare job always hands on what it read, so an artifact without it is refused, and not given an address.
func TestNoAddressHandedOn(t *testing.T) {
	j, handedOn := runAnswer(t, oneQuestion, nil)
	if j.code == 0 || handedOn != "" {
		t.Errorf("exit code %d, answer.json = %q", j.code, handedOn)
	}
}
