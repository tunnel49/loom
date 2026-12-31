package signedbuilds_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

type step struct {
	ID, Name, If, Uses, Run string
	With, Env               map[string]string
	WorkingDirectory        string `yaml:"working-directory"`
	ContinueOnError         string `yaml:"continue-on-error"`
}

type job struct {
	Permissions map[string]string
	Env         map[string]string
	Steps       []step
}

func readJob(t *testing.T, workflow, name string) job {
	t.Helper()
	data, err := os.ReadFile(loom + "/.github/workflows/" + workflow)
	if err != nil {
		t.Fatal(err)
	}
	var w struct{ Jobs map[string]job }
	if err := yaml.Unmarshal(data, &w); err != nil {
		t.Fatal(err)
	}
	return w.Jobs[name]
}

var expression = regexp.MustCompile(`\$\{\{ inputs\.([a-z]+)(?: \|\| '([a-z]+)')? \}\}`)

// started is what a job did: the steps that ran before one failed, by their ids, names or actions, and the inputs that the
// stand-in for the action signed-task got.
type started struct {
	steps  []string
	asked  map[string]string
	failed bool
}

// start goes through the steps of a job as GitHub does, up to and with the last, the one that starts the work. It runs
// needs-signature in-process with the catalogues of c, and takes for signed-task a stand-in that finds a copy when signed is true.
// Every other step succeeds.
func start(t *testing.T, j job, c catalogs, inputs map[string]string, signed bool) (s started) {
	t.Helper()
	fill := func(text string) string {
		return expression.ReplaceAllStringFunc(text, func(e string) string {
			m := expression.FindStringSubmatch(e)
			if inputs[m[1]] == "" {
				return m[2]
			}
			return inputs[m[1]]
		})
	}
	needed := ""
	for _, step := range j.Steps {
		name := step.ID
		if name == "" {
			name, _, _ = strings.Cut(step.Uses, "@")
		}
		if name == "" {
			name = step.Name
		}
		switch {
		case step.ID == "signature":
			if step.Run != "go run ./cmd/needs-signature" || step.If != "" || step.ContinueOnError != "" {
				t.Fatalf("the step that sees whether a signature is needed is %+v", step)
			}
			if step.Env["GH_TOKEN"] != "${{ github.token }}" {
				t.Fatalf("the step that sees whether a signature is needed has the token %q", step.Env["GH_TOKEN"])
			}
			repository, ok := step.Env["REPOSITORY"]
			if !ok {
				repository = j.Env["REPOSITORY"]
			}
			got, _, code := c.decide(t, fill(step.Env["WORK"]), fill(repository))
			if code != 0 {
				s.failed = true
				return s
			}
			needed = strings.TrimSuffix(strings.TrimPrefix(got, "needed="), "\n")
		case step.ID == "signed":
			if step.If != "steps.signature.outputs.needed == 'true'" || !strings.HasSuffix(step.Uses, "/.github/actions/signed-task") {
				t.Fatalf("the step that gets the copy is %+v", step)
			}
			if needed != "true" {
				continue
			}
			s.asked = map[string]string{}
			for k, v := range step.With {
				s.asked[k] = fill(v)
			}
			goesOn := false
			switch step.ContinueOnError {
			case "":
			case "${{ inputs.flow == 'task' }}":
				goesOn = inputs["flow"] == "task"
			default:
				t.Fatalf("continue-on-error is %s", step.ContinueOnError)
			}
			if !signed && !goesOn {
				s.failed = true
				return s
			}
		case step.ID == "seal":
			for name, output := range map[string]string{"SIGNATURE_NEEDED": "signature.outputs.needed", "SIGNED_FILE": "signed.outputs.file",
				"SIGNED_CHANGE": "signed.outputs.change", "SIGNED_TITLE": "signed.outputs.title"} {
				if got := step.Env[name]; got != "${{ steps."+output+" }}" {
					t.Fatalf("the step that packs what the agent is told has %s: %q", name, got)
				}
			}
		}
		s.steps = append(s.steps, name)
	}
	return s
}

func reviewers(t *testing.T) (steps []string) {
	files, err := filepath.Glob(loom + "/config/sandbox/review*.yaml")
	if err != nil || len(files) < 3 {
		t.Fatal(files, err)
	}
	for _, f := range files {
		steps = append(steps, strings.TrimSuffix(filepath.Base(f), ".yaml"))
	}
	return steps
}

// Scenario: A Step for a Task that nobody approved (spec signed-builds).
// Scenario: A copy that doesn't count (spec signed-builds): the action refuses it as it refuses a Task without one.
// Scenario: A Step for an approved Task (spec signed-builds).
// Scenario: The Task was edited after its approval (spec signed-builds): the check is told only the Task's number.
// Scenario: The flow task finds that a build is due (spec signed-builds): its Step implement stops like any other. That the
// Flow then shows the job's own message is spec change-build's.
// Scenario: The Task was edited since (spec signed-builds), for the job prepare: the copy is an output of the step `signed`.
func TestAStepNeedsASignedTask(t *testing.T) {
	prepare := readJob(t, "sandbox.yaml", "prepare")
	for _, name := range append(reviewers(t), "implement", "fix", "review-two") {
		inputs := map[string]string{"step": name, "repository": "dialekt", "issue": "94"}
		got := start(t, prepare, world(t), inputs, false)
		if !got.failed || slices.Contains(got.steps, "google") || slices.Contains(got.steps, "seal") {
			t.Errorf("%s without a copy: %+v, want it to stop before it signs in to Google Cloud", name, got)
		}
		if got.asked["repository"] != "tunnel49/dialekt" || got.asked["number"] != "94" || len(got.asked) != 2 {
			t.Errorf("%s: the action was asked for %v", name, got.asked)
		}
		if got := start(t, prepare, world(t), inputs, true); got.failed || !slices.Contains(got.steps, "signed") || !slices.Contains(got.steps, "seal") {
			t.Errorf("%s with a copy: %+v, want it to go on with the copy", name, got)
		}
	}
}

// Scenario: A Step that needs no signature (spec signed-builds), and trial, which a push starts without any input.
// Scenario: The label allows it (spec signed-builds), for the job prepare.
// Scenario: No copy where none is needed (spec signed-builds), for the job prepare.
func TestAStepGoesOnWithoutACopy(t *testing.T) {
	prepare := readJob(t, "sandbox.yaml", "prepare")
	for _, inputs := range []map[string]string{
		{"step": "propose", "repository": "dialekt", "issue": "94"},
		{"step": "record", "repository": "dialekt", "issue": "94"},
		{"step": "discuss", "repository": "dialekt", "issue": "94"},
		{"step": "split", "repository": "dialekt", "issue": "94"},
		{},
		{"step": "implement", "repository": "loom-e2e", "issue": "41"},
	} {
		got := start(t, prepare, world(t), inputs, false)
		if got.failed || got.asked != nil || slices.Contains(got.steps, "signed") || !slices.Contains(got.steps, "seal") {
			t.Errorf("%v: %+v, want it to go on and to look for no copy", inputs, got)
		}
	}
}

// Scenario: A build of a Task that nobody approved (spec signed-builds).
// Scenario: The next job is for a Task that isn't signed (spec change-build): the job never comes to the step that goes on
// with the build that was left.
// Scenario: The flow task finds that the design is due (spec signed-builds).
// Scenario: The Task was edited since (spec signed-builds), for the job that runs the Flow.
func TestAFlowNeedsASignedTask(t *testing.T) {
	build := readJob(t, "build.yaml", "build")
	const run = "Run the flow"
	for _, c := range []struct {
		flow           string
		signed, starts bool
	}{{"build", false, false}, {"fix", false, false}, {"review", false, false}, {"task", false, true},
		{"build", true, true}, {"fix", true, true}, {"review", true, true}, {"task", true, true}} {
		got := start(t, build, world(t), map[string]string{"flow": c.flow, "repository": "dialekt", "issue": "94"}, c.signed)
		if got.failed == c.starts || slices.Contains(got.steps, run) != c.starts || !c.starts && slices.Contains(got.steps, "google") {
			t.Errorf("%s, signed %t: %+v", c.flow, c.signed, got)
		}
		if got.asked["repository"] != "tunnel49/dialekt" || got.asked["number"] != "94" || len(got.asked) != 2 {
			t.Errorf("%s: the action was asked for %v", c.flow, got.asked)
		}
	}
	for _, inputs := range []map[string]string{
		{"flow": "propose", "repository": "dialekt", "issue": "94"},
		{"flow": "record", "repository": "dialekt", "issue": "94"},
		{"flow": "discuss", "repository": "dialekt", "issue": "94"},
		{"flow": "split", "repository": "dialekt", "issue": "94"},
		{"flow": "build", "repository": "loom-e2e", "issue": "41"},
		{"flow": "task", "repository": "loom-e2e", "issue": "41"},
	} {
		if got := start(t, build, world(t), inputs, false); got.failed || got.asked != nil || !slices.Contains(got.steps, run) {
			t.Errorf("%v: %+v, want it to go on and to look for no copy", inputs, got)
		}
	}
}

// Scenario: Unreadable, and the Task is approved (spec signed-builds), in both workflows: the build goes on with the copy.
// Scenario: Unreadable, and nobody approved the Task (spec signed-builds), in both workflows: no agent starts.
func TestNoAgentStartsWithoutACopyWhenTheCatalogueIsUnreadable(t *testing.T) {
	broken := newCatalogs(t, map[string]string{"loom-e2e": refused})
	for _, c := range []struct {
		j      job
		inputs map[string]string
	}{
		{readJob(t, "build.yaml", "build"), map[string]string{"flow": "build", "repository": "loom-e2e", "issue": "41"}},
		{readJob(t, "sandbox.yaml", "prepare"), map[string]string{"step": "implement", "repository": "loom-e2e", "issue": "41"}},
	} {
		if got := start(t, c.j, broken, c.inputs, false); !got.failed || slices.Contains(got.steps, "google") {
			t.Errorf("%v without a copy: %+v", c.inputs, got)
		}
		if got := start(t, c.j, broken, c.inputs, true); got.failed || got.asked["number"] != "41" || !slices.Contains(got.steps, "signed") {
			t.Errorf("%v with a copy: %+v", c.inputs, got)
		}
	}
}

// world is the stand-in for GitHub with the catalogues of loom-e2e, which has the label, and of dialekt, which has none.
func world(t *testing.T) catalogs {
	t.Helper()
	return newCatalogs(t, map[string]string{"loom-e2e": labelled("loom-e2e"), "dialekt": catalog("dialekt", "")})
}

// The jobs get the right to read signatures, and the rest of each runs with the Go version that it sets up for itself, since
// the action puts loom's own first on the PATH.
func TestTheRightsAndGoOfTheJobs(t *testing.T) {
	for _, c := range []struct{ workflow, job, goFile, dir string }{
		{"build.yaml", "build", "build/go.mod", "build"},
		{"sandbox.yaml", "prepare", "loom/go.mod", "loom"},
	} {
		j := readJob(t, c.workflow, c.job)
		if j.Permissions["attestations"] != "read" || j.Permissions["contents"] != "read" {
			t.Errorf("%s has the rights %v", c.workflow, j.Permissions)
		}
		version, after := "", false
		for _, s := range j.Steps {
			switch {
			case strings.HasPrefix(s.Uses, "actions/setup-go@"):
				version = s.With["go-version-file"]
			case s.ID == "signed":
				after = true
				version = filepath.Join(strings.TrimSuffix(s.Uses, ".github/actions/signed-task"), "go.mod")
			case after && strings.HasPrefix(s.Run, "go run"):
				if version != c.goFile || s.WorkingDirectory != c.dir {
					t.Errorf("%s runs %q in %s with the Go version of %s", c.workflow, s.Run, s.WorkingDirectory, version)
				}
			}
		}
		if !after {
			t.Errorf("%s doesn't get the copy", c.workflow)
		}
	}
}

// comment gives what approve-task.yaml writes on a Task whose checksum now is checksum, with the newest signed copy.
func comment(t *testing.T, checksum string, newest map[string]any) string {
	t.Helper()
	jq, err := exec.LookPath("jq")
	if err != nil {
		t.Skip("jq isn't here")
	}
	const first, last = "jq -r --slurpfile newest newest.json '", "' task.json"
	script := ""
	for _, s := range readJob(t, "approve-task.yaml", "show").Steps {
		if _, rest, found := strings.Cut(s.Run, first); found {
			script, _, _ = strings.Cut(rest, last)
		}
	}
	if script == "" || strings.Contains(script, "'") {
		t.Fatalf("no jq script between %q and %q:\n%s", first, last, script)
	}
	dir := t.TempDir()
	for name, value := range map[string]any{"newest.json": newest, "task.json": map[string]any{
		"checksum": checksum, "editedAt": "2026-12-30T10:00:00Z",
		"change": map[string]any{"url": "https://example.com/change", "version": 2, "editedAt": "2026-12-30T09:00:00Z", "checksum": "c1"},
	}} {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command(jq, "-r", "--slurpfile", "newest", "newest.json", script, "task.json")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return string(out)
}

const goesBy = "A build goes by the last approval from an admin or a maintainer, also after an edit."

var signedCopy = map[string]any{"checksum": "a1", "approvedBy": "ada", "role": "admin", "comment": "https://example.com/approval",
	"change": map[string]any{"checksum": "c1"}}

// Scenario: The comment on an approved Task (spec signed-builds).
func TestTheCommentOnAnApprovedTask(t *testing.T) {
	got := comment(t, "a1", signedCopy)
	for _, want := range []string{"approved and signed**, by ada", goesBy, "What is edited needs a new approval.", "/approve a1"} {
		if !strings.Contains(got, want) {
			t.Errorf("the comment lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "holds until") {
		t.Errorf("the comment says that the approval ends:\n%s", got)
	}
}

// Scenario: The comment after an edit (spec signed-builds).
func TestTheCommentAfterAnEdit(t *testing.T) {
	got := comment(t, "a2", signedCopy)
	for _, want := range []string{"[The last approval](https://example.com/approval)", goesBy, "To approve this Task, quote this comment", "/approve a2"} {
		if !strings.Contains(got, want) {
			t.Errorf("the comment lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "waits for a new one") {
		t.Errorf("the comment says that the Task waits:\n%s", got)
	}
}

// A Task that nobody has approved yet: the comment names no approval.
func TestTheCommentOnATaskThatNobodyApproved(t *testing.T) {
	if got := comment(t, "a1", map[string]any{}); strings.Contains(got, goesBy) || !strings.Contains(got, "/approve a1") {
		t.Errorf("the comment is:\n%s", got)
	}
}
