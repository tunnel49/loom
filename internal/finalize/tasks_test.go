package finalize_test

import (
	"bytes"
	"context"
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
	firstTask = `{"title":"Words in a file are counted","gives":"Writers see how long a text is.",` +
		`"assumes":["A missing file is an error, since the other commands treat it so."],"must_hold":["Empty lines don't count."],` +
		`"done_when":["Counting a file of three words prints 3."],"change":"count-words","after":[]}`
	secondTask = `{"title":"Words are counted in many files","gives":"Writers count a folder.","assumes":[],"must_hold":[],` +
		`"done_when":["A folder of two files prints both counts."],"change":"count-folder","after":["count-words"]}`
	oneUnclear = `{"question":"What about a missing file?","suggestion":"Fail and name it."}`
	twoTasks   = `{"tasks":[` + firstTask + `,` + secondTask + `],"unclear":[` + oneUnclear + `]}`
	noTasks    = `{"tasks":[],"unclear":[]}`
)

// runTasks runs the finalize job for the step split, whose act job handed back handed. GitHub is a server that fails the test
// at any call. It gives the job and the tasks.json it left to upload, empty when there is none.
func runTasks(t *testing.T, handed string) (j job, handedOn string) {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 0)
	sealed, err := envelope.Seal(context.Background(), kms, []byte(handed))
	if err != nil {
		t.Fatal(err)
	}
	github := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("the job called GitHub: %s %s", r.Method, r.URL)
	}))
	t.Cleanup(github.Close)
	loom, artifact, upload, temp := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	write(t, loom, map[string]string{"config/sandbox/split.yaml": "instructions: Split it.\nsub-issues: true\nresult: tasks\n"})
	write(t, artifact, map[string]string{"tasks.sealed": string(sealed)})
	env := map[string]string{
		"STEP": "split", "REPOSITORY": "tunnel49/loom", "COMMIT": "c0ff33", "ISSUE": "471", "ARTIFACT_DIR": artifact, "UPLOAD_DIR": upload,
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
	if files, err := os.ReadDir(upload); err != nil || len(files) > 1 {
		t.Errorf("the job uploads %v, %v", files, err)
	}
	return job{code, log.String(), read(env["GITHUB_OUTPUT"])}, read(filepath.Join(upload, "tasks.json"))
}

// Scenario: Tasks and a question (spec step-result). The job signs in as no App: it has no token and its GitHub fails the test
// at a call, and the sign-ins in finalize.yaml are checked in internal/settings.
func TestTasksAndAQuestion(t *testing.T) {
	j, handedOn := runTasks(t, twoTasks)
	got := j.onRunPage(t, "notice")
	for _, want := range []string{"Words in a file are counted", "count-words", "Words are counted in many files", "count-folder",
		"What about a missing file?", "Fail and name it."} {
		if !strings.Contains(got, want) {
			t.Errorf("the run page lacks %q:\n%s", want, got)
		}
	}
	if j.code != 0 || j.outputs != "result=tasks\n" {
		t.Errorf("exit code %d, job outputs %q", j.code, j.outputs)
	}
	if want := twoTasks + "\n"; handedOn != want {
		t.Errorf("tasks.json = %q, want %q", handedOn, want)
	}
}

// Scenario: Two empty lists (spec step-result).
func TestTwoEmptyLists(t *testing.T) {
	j, handedOn := runTasks(t, noTasks)
	if got := j.onRunPage(t, "notice"); j.code != 0 || !strings.Contains(got, "nothing to file") {
		t.Errorf("exit code %d, run page %q", j.code, got)
	}
	if handedOn != noTasks+"\n" {
		t.Errorf("tasks.json = %q", handedOn)
	}
}

// Scenario: Tasks in the wrong form (spec step-result), for each of its cases and some more.
func TestTasksInTheWrongForm(t *testing.T) {
	with := func(task string) string { return `{"tasks":[` + task + `],"unclear":[]}` }
	for name, c := range map[string]struct{ handed, says string }{
		"a part lacking":                     {with(`{"title":"T","gives":"G","assumes":[],"must_hold":[],"change":"a-b","after":[]}`), "Task 1 lacks done_when"},
		"assumes lacking":                    {with(`{"title":"T","gives":"G","must_hold":[],"done_when":[],"change":"a-b","after":[]}`), "Task 1 lacks assumes"},
		"an empty text in assumes":           {with(strings.Replace(firstTask, `"A missing file is an error, since the other commands treat it so."`, `""`, 1)), "empty line"},
		"a name that OpenSpec wouldn't take": {with(strings.Replace(firstTask, `"count-words"`, `"Count Words"`, 1)), `"Count Words"`},
		"the same change twice":              {`{"tasks":[` + firstTask + `,` + firstTask + `],"unclear":[]}`, "which an earlier Task has"},
		"after a later one": {`{"tasks":[` + strings.Replace(firstTask, `"after":[]`, `"after":["count-folder"]`, 1) + `,` +
			strings.Replace(secondTask, `"after":["count-words"]`, `"after":[]`, 1) + `],"unclear":[]}`, "Task 1 (count-words) comes after count-folder"},
		"after itself":               {with(strings.Replace(firstTask, `"after":[]`, `"after":["count-words"]`, 1)), "comes after count-words"},
		"a question, no suggestion":  {`{"tasks":[],"unclear":[{"question":"A?"}]}`, "unclear 1 has no suggestion"},
		"a blank suggestion":         {`{"tasks":[],"unclear":[{"question":"A?","suggestion":" "}]}`, "unclear 1 has no suggestion"},
		"a list lacking":             {`{"tasks":[]}`, "no list unclear"},
		"another name":               {`{"tasks":[],"unclear":[],"note":"x"}`, "aren't in the right form"},
		"not tasks":                  {`{"findings":[]}`, "aren't in the right form"},
		"not json":                   {`--- a patch`, "aren't in the right form"},
		"an empty line in must_hold": {with(strings.Replace(firstTask, `["Empty lines don't count."]`, `[""]`, 1)), "empty line"},
		"another name in a Task":     {with(strings.Replace(firstTask, `"after":[]`, `"after":[],"x":1`, 1)), "aren't in the right form"},
	} {
		t.Run(name, func(t *testing.T) {
			j, handedOn := runTasks(t, c.handed)
			if got := j.onRunPage(t, "error"); j.code == 0 || !strings.Contains(got, c.says) {
				t.Errorf("exit code %d, run page %q; want a failure that says %q", j.code, got, c.says)
			}
			if handedOn != "" || j.outputs != "" {
				t.Errorf("tasks.json = %q, job outputs %q; want none", handedOn, j.outputs)
			}
		})
	}
}
