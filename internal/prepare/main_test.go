package prepare_test

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare"
	"github.com/tunnel49/loom/internal/prepare/cargotest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
	"github.com/tunnel49/loom/internal/prepare/gittest"
)

const stepsFile = "instructions: Write it.\npermissions:\n  readable: [\"/internal/\"]\n"

// job is what a run of the prepare job left behind.
type job struct {
	code    int
	log     string
	outputs string            // the job outputs it set
	upload  map[string][]byte // the files in the folder that is uploaded
}

// run runs the prepare job for step "s", which definition defines, and a commit with one file,
// internal/run.go. more is added to the job's environment.
func run(t *testing.T, kms envelope.CloudKMS, definition string, more map[string]string) job {
	t.Helper()
	return runOn(t, kms, definition, map[string]string{"internal/run.go": "package run\n"}, more)
}

// runOn is run for a commit with commitFiles.
func runOn(t *testing.T, kms envelope.CloudKMS, definition string, commitFiles, more map[string]string) job {
	t.Helper()
	step := "s"
	if s := more["STEP"]; s != "" {
		step = s
	}
	loom := tree(t, map[string]string{
		"config/sandbox/" + step + ".yaml": definition,
	})
	commit := tree(t, commitFiles)
	if more["PUT_CHANGE"] != "" {
		gittest.Commit(t, commit, nil) // an implement step's commit is a checkout
	}
	upload, temp := t.TempDir(), t.TempDir()
	outputs := filepath.Join(t.TempDir(), "outputs")
	t.Setenv("TMPDIR", temp)
	env := map[string]string{
		"STEP": "s", "COMMIT_DIR": commit, "UPLOAD_DIR": upload, "GOOGLE_TOKEN": kms.Token,
		"ARTIFACT_KEY": kms.Key, "CLOUDKMS_API_URL": kms.URL, "GITHUB_OUTPUT": outputs, "SIGNATURE_NEEDED": "false",
	}
	maps.Copy(env, more)
	var log bytes.Buffer
	j := job{upload: map[string][]byte{}}
	j.code = prepare.Main(loom, func(name string) string { return env[name] }, &log)
	j.log = log.String()
	set, err := os.ReadFile(outputs)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	j.outputs = string(set)
	files, err := os.ReadDir(upload)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if j.upload[f.Name()], err = os.ReadFile(filepath.Join(upload, f.Name())); err != nil {
			t.Fatal(err)
		}
	}
	if left, err := os.ReadDir(temp); err != nil || len(left) > 0 {
		t.Errorf("the job left %v in its temporary folder, %v", left, err)
	}
	return j
}

// open decrypts an uploaded file.
func open(t *testing.T, kms envelope.KMS, j job, name string) []byte {
	t.Helper()
	plain, err := envelope.Open(context.Background(), kms, j.upload[name])
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return plain
}

// Scenario: A step's commit (spec step-artifacts).
func TestAStepsCommit(t *testing.T) {
	kms := envelopetest.CloudKMS(t, "", 0)
	j := run(t, kms, stepsFile, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := string(open(t, kms, j, "definition.yaml.sealed")); got != stepsFile {
		t.Errorf("definition = %q, want main's %q", got, stepsFile)
	}
	packed := open(t, kms, j, "workspace.tar.sealed")
	r := tar.NewReader(bytes.NewReader(packed))
	h, err := r.Next()
	if err != nil {
		t.Fatal(err)
	}
	content, err := io.ReadAll(r)
	if err != nil || h.Name != "internal/run.go" || string(content) != "package run\n" {
		t.Errorf("workspace holds %s %q, %v; want the commit's internal/run.go", h.Name, content, err)
	}
	if want := fmt.Sprintf("workspace-sha256=%x\n", sha256.Sum256(packed)); j.outputs != want {
		t.Errorf("job outputs = %q, want %q", j.outputs, want)
	}
}

// Scenario: Downloading a run's artifacts (spec step-artifacts): no uploaded file holds any of what
// the job packed.
func TestDownloadingARunsArtifacts(t *testing.T) {
	j := run(t, envelopetest.CloudKMS(t, "", 0), stepsFile, nil)
	if len(j.upload) != 4 {
		t.Errorf("%d files to upload, want 4", len(j.upload))
	}
	for name, data := range j.upload {
		for _, plain := range []string{"package run", "internal/run.go", "permissions", "readable", "Write it"} {
			if bytes.Contains(data, []byte(plain)) {
				t.Errorf("%s holds the plaintext %q", name, plain)
			}
		}
	}
}

// Scenario: A step without instructions (spec agent-sandbox).
func TestStepWithoutInstructions(t *testing.T) {
	for name, line := range map[string]string{"none": "", "blank": "instructions: \" \"\n"} {
		t.Run(name, func(t *testing.T) {
			j := run(t, envelopetest.CloudKMS(t, "", 0), line+"permissions:\n  readable: [\"/internal/\"]\n", nil)
			if j.code == 0 {
				t.Error("the job succeeded")
			}
			if want := `::error::prepare: step "s": the definition has no instructions`; !strings.Contains(j.log, want) {
				t.Errorf("the log lacks the error %q:\n%s", want, j.log)
			}
			if len(j.upload) > 0 || j.outputs != "" {
				t.Errorf("%d files to upload, job outputs %q; want none", len(j.upload), j.outputs)
			}
		})
	}
}

// Scenario: A level that doesn't exist (spec agent-sandbox).
func TestEffortThatDoesNotExist(t *testing.T) {
	j := run(t, envelopetest.CloudKMS(t, "", 0), "effort: hgih\n"+stepsFile, nil)
	wantRefused(t, j, "hgih")
	if !strings.Contains(j.log, "xhigh") {
		t.Errorf("the log lacks the levels there are:\n%s", j.log)
	}
}

// Scenario: Cloud KMS refuses (spec step-artifacts), from the first file or only after it.
func TestCloudKMSRefuses(t *testing.T) {
	const refusal = "Permission 'cloudkms.cryptoKeyVersions.useToEncrypt' denied on resource"
	for allowed := range int32(3) {
		j := run(t, envelopetest.CloudKMS(t, refusal, allowed), stepsFile, nil)
		if j.code == 0 {
			t.Errorf("after %d files: the job succeeded", allowed)
		}
		if !strings.Contains(j.log, refusal) || strings.Contains(j.log, envelopetest.Token) {
			t.Errorf("after %d files: want Cloud KMS's message and no token in the log:\n%s", allowed, j.log)
		}
		if len(j.upload) > 0 || j.outputs != "" {
			t.Errorf("after %d files: %d files to upload, job outputs %q; want none", allowed, len(j.upload), j.outputs)
		}
	}
}

// onIssue runs the prepare job for number, an issue in loom-e2e, with a stand-in GitHub that has issue
// as its number 7. In loom, ada has the role Admin, mai Maintain, wren Write and tim Triage; the rest of
// the world can read it.
func onIssue(t *testing.T, number string, issue githubtest.Issue) (job, envelope.KMS) {
	t.Helper()
	return onIssueIn(t, map[string]string{"internal/run.go": "package run\n"}, number, issue)
}

// onIssueIn is onIssue for a commit with commitFiles.
func onIssueIn(t *testing.T, commitFiles map[string]string, number string, issue githubtest.Issue) (job, envelope.KMS) {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 0)
	return runOn(t, kms, stepsFile, commitFiles, map[string]string{
		"REPOSITORY": "tunnel49/loom-e2e", "ISSUE": number, "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, issue, map[string]string{"ada": "admin", "mai": "maintain", "wren": "write", "tim": "triage", "eve": "read"}),
	}), kms
}

// Scenario: A step on an issue in another repo (spec agent-sandbox): what the job hands on.
func TestIssueInAnotherRepo(t *testing.T) {
	j, kms := onIssue(t, "7", githubtest.Issue{Title: "Count words", Body: "With `-w`.\n\nAs wc does.", Author: "ada"})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := string(open(t, kms, j, "issue.md.sealed"))
	if want := "The issue to work on, tunnel49/loom-e2e#7:\n\n# Count words\n\nWith `-w`.\n\nAs wc does.\n"; got != want {
		t.Errorf("issue = %q, want %q", got, want)
	}
	if bytes.Contains(j.upload["issue.md.sealed"], []byte("Count words")) {
		t.Error("the uploaded issue is plaintext")
	}
	// For the pull request's title (spec step-result, "An issue becomes a pull request").
	if want := "issue-title=Count words\n"; !strings.Contains(j.outputs, want) {
		t.Errorf("job outputs = %q, want one that is %q", j.outputs, want)
	}
}

// wantRefused checks that the job failed with an error that holds want, and handed nothing on.
func wantRefused(t *testing.T, j job, want string) {
	t.Helper()
	if j.code == 0 {
		t.Error("the job succeeded")
	}
	if !strings.HasPrefix(j.log, "::error::prepare: ") || !strings.Contains(j.log, want) {
		t.Errorf("the log lacks the error %q:\n%s", want, j.log)
	}
	if strings.Contains(j.log, githubtest.Token) {
		t.Errorf("the job's token is in the log:\n%s", j.log)
	}
	if len(j.upload) > 0 || j.outputs != "" {
		t.Errorf("%d files to upload, job outputs %q; want none", len(j.upload), j.outputs)
	}
}

// Scenario: An issue that can't be read (spec agent-sandbox).
func TestIssueThatCantBeRead(t *testing.T) {
	t.Run("GitHub has none", func(t *testing.T) {
		j, _ := onIssue(t, "8", githubtest.Issue{Author: "ada"})
		wantRefused(t, j, githubtest.NoSuchIssue)
	})
	t.Run("GitHub refuses", func(t *testing.T) {
		j := run(t, envelopetest.CloudKMS(t, "", 0), stepsFile, map[string]string{
			"REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": "an-old-token",
			"GITHUB_API_URL": githubtest.GitHub(t, githubtest.Issue{Author: "ada"}, map[string]string{"ada": "admin"}),
		})
		wantRefused(t, j, githubtest.BadToken)
	})
	t.Run("not a number", func(t *testing.T) {
		j, _ := onIssue(t, "seven", githubtest.Issue{Author: "ada"})
		wantRefused(t, j, `"seven"`)
	})
}

// Scenario: An issue from someone with Write (spec agent-sandbox).
func TestIssueFromSomeoneWithWrite(t *testing.T) {
	for _, author := range []string{"wren", "mai", "ada"} {
		t.Run(author, func(t *testing.T) {
			j, _ := onIssue(t, "7", githubtest.Issue{Title: "Count words", Author: author})
			if j.code != 0 || len(j.upload) != 4 {
				t.Errorf("exit code %d, %d files to upload; want the issue handed on:\n%s", j.code, len(j.upload), j.log)
			}
		})
	}
}

// Scenario: An issue someone else wrote (spec agent-sandbox).
func TestIssueSomeoneElseWrote(t *testing.T) {
	for author, role := range map[string]string{"tim": "triage", "eve": "read"} {
		t.Run(role, func(t *testing.T) {
			j, _ := onIssue(t, "7", githubtest.Issue{Title: "Count words", Author: author})
			wantRefused(t, j, "tunnel49/loom-e2e#7 was last written by "+author+", who lacks Write in tunnel49/loom (role: "+role+")")
		})
	}
}

// Scenarios: Someone with Write edits someone else's issue, Someone else changes the issue (spec
// agent-sandbox).
func TestWhoLastWroteTheIssue(t *testing.T) {
	for name, c := range map[string]struct {
		issue   githubtest.Issue
		refused string // who the log says wrote it last; empty: the step works on it
	}{
		"someone with Write edits its text": {issue: githubtest.Issue{Author: "eve", Editor: "wren", EditedOn: "2026-12-02"}},
		"someone with Write renames it":     {issue: githubtest.Issue{Author: "eve", Renamer: "wren", RenamedOn: "2026-12-02"}},
		"someone with Write edits its text after a rename": {issue: githubtest.Issue{
			Author: "eve", Renamer: "eve", RenamedOn: "2026-12-02", Editor: "wren", EditedOn: "2026-12-03"}},
		"someone else edits its text": {
			issue: githubtest.Issue{Author: "wren", Editor: "eve", EditedOn: "2026-12-02"}, refused: "eve, who lacks Write"},
		"someone else renames it": {
			issue: githubtest.Issue{Author: "wren", Renamer: "eve", RenamedOn: "2026-12-02"}, refused: "eve, who lacks Write"},
		"someone else renames it after an edit by someone with Write": {
			issue:   githubtest.Issue{Author: "wren", Editor: "wren", EditedOn: "2026-12-02", Renamer: "eve", RenamedOn: "2026-12-03"},
			refused: "eve, who lacks Write"},
		"someone GitHub no longer knows edits its text": {
			issue: githubtest.Issue{Author: "wren", EditedOn: "2026-12-02"}, refused: "a user GitHub no longer knows"},
	} {
		t.Run(name, func(t *testing.T) {
			j, _ := onIssue(t, "7", c.issue)
			if c.refused != "" {
				wantRefused(t, j, "tunnel49/loom-e2e#7 was last written by "+c.refused)
			} else if j.code != 0 || len(j.upload) != 4 {
				t.Errorf("exit code %d, %d files to upload; want the issue handed on:\n%s", j.code, len(j.upload), j.log)
			}
		})
	}
}

// Scenario: A role that can't be read (spec agent-sandbox).
func TestRoleThatCantBeRead(t *testing.T) {
	j, _ := onIssue(t, "7", githubtest.Issue{Author: "nobody"})
	wantRefused(t, j, "nobody is not a user")
}

// Scenario: No key in the settings (spec organization-settings).
func TestNoKeyInTheSettings(t *testing.T) {
	j := run(t, envelopetest.CloudKMS(t, "", 0), stepsFile, map[string]string{"ARTIFACT_KEY": ""})
	if j.code == 0 || !strings.Contains(j.log, "ARTIFACT_KEY") || len(j.upload) > 0 {
		t.Errorf("exit code %d, %d files to upload; want a failure that names ARTIFACT_KEY:\n%s", j.code, len(j.upload), j.log)
	}
}

// Case 1.4 (spec step-artifacts, "A step's commit"): every step definition on loom's main is one
// prepare takes.
func TestDefinitionsOnMain(t *testing.T) {
	loom := filepath.Join("..", "..")
	steps, err := filepath.Glob(filepath.Join(loom, "config", "sandbox", "*.yaml"))
	if err != nil || len(steps) == 0 {
		t.Fatalf("no step definitions, %v", err)
	}
	commit := t.TempDir()
	gittest.Commit(t, commit, nil)
	gittest.Commit(t, commit, nil)
	// The definitions that ask for Rust packages need a Cargo.lock, and a stand-in for Cargo.
	install(t, nil, "")
	if err := os.WriteFile(filepath.Join(commit, "Cargo.lock"), []byte(cargotest.OwnLock), 0o644); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"REPOSITORY": "tunnel49/loom-e2e", "GH_TOKEN": githubtest.Token, "GITHUB_API_URL": githubtest.GitHub(t,
		githubtest.Issue{Compare: &githubtest.Compare{MergeBase: func(commit string) string { return commit }}}, nil)}
	for _, path := range steps {
		step := strings.TrimSuffix(filepath.Base(path), ".yaml")
		if _, err := prepare.Run(loom, step, commit, t.TempDir(), "", func(name string) string { return env[name] }); err != nil {
			t.Error(err)
		}
	}
}

// onLoomIssue runs the prepare job on tunnel49/loom#7, the repository of the run, with the shared roles.
func onLoomIssue(t *testing.T, issue githubtest.Issue) job {
	t.Helper()
	issue.InLoom = true
	kms := envelopetest.CloudKMS(t, "", 0)
	return runOn(t, kms, stepsFile, map[string]string{"internal/run.go": "package run\n"}, map[string]string{
		"REPOSITORY": "tunnel49/loom", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, issue, roles),
	})
}

// Scenario: An issue that the factory filed (spec agent-sandbox).
func TestIssueTheFactoryFiled(t *testing.T) {
	j := onLoomIssue(t, githubtest.Issue{Title: "Count words", Author: "github-actions[bot]"})
	if j.code != 0 || len(j.upload) != 4 {
		t.Errorf("exit code %d, %d files to upload; want the issue handed on:\n%s", j.code, len(j.upload), j.log)
	}
}

// Scenarios: A stranger's text that a job changed afterwards, A workflow's issue in another repository (spec
// agent-sandbox), and case 1.4: another App, or a user named github-actions, is refused.
func TestIssueTheFactoryDidNotFile(t *testing.T) {
	roles["github-actions"] = "none"
	defer delete(roles, "github-actions")
	for name, c := range map[string]struct {
		issue   githubtest.Issue
		refused string
	}{
		"the stranger opened it, the job edited it": {
			githubtest.Issue{Author: "eve", Editor: "github-actions[bot]", EditedOn: "2026-12-02"}, "github-actions[bot], who lacks Write"},
		"the job renamed the stranger's issue": {
			githubtest.Issue{Author: "eve", Renamer: "github-actions[bot]", RenamedOn: "2026-12-02"}, "github-actions[bot], who lacks Write"},
		"the job opened it and a stranger edited it": {
			githubtest.Issue{Author: "github-actions[bot]", Editor: "eve", EditedOn: "2026-12-02"}, "eve, who lacks Write"},
		"the job opened it and edited it": {
			githubtest.Issue{Author: "github-actions[bot]", Editor: "github-actions[bot]", EditedOn: "2026-12-02"}, "github-actions[bot], who lacks Write"},
		"another App":                 {githubtest.Issue{Author: "tunnel49-bot[bot]"}, "tunnel49-bot[bot], who lacks Write"},
		"a user named github-actions": {githubtest.Issue{Author: "github-actions"}, "github-actions, who lacks Write"},
	} {
		t.Run(name, func(t *testing.T) {
			wantRefused(t, onLoomIssue(t, c.issue), "tunnel49/loom#7 was last written by "+c.refused)
		})
	}
	t.Run("in another repository", func(t *testing.T) {
		j, _ := onIssue(t, "7", githubtest.Issue{Title: "Count words", Author: "github-actions[bot]"})
		wantRefused(t, j, "tunnel49/loom-e2e#7 was last written by github-actions[bot]")
	})
}
