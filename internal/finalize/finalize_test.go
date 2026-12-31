package finalize_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/finalize"
)

const onlyTests = `
instructions: Change the tests.
policy:
  allow: ["/internal/**/*_test.go"]
`

// commit is the files of the step's commit.
var commit = map[string]string{
	"internal/run/a_test.go": "a\n", "internal/run/b_test.go": "b\n", "internal/run/helper.go": "h\n",
}

// write writes files under dir, making their folders.
func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// git runs git in dir and gives its output.
func git(t *testing.T, dir string, args ...string) []byte {
	t.Helper()
	args = append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@t"}, args...)
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		t.Fatalf("git %q: %v", args, err)
	}
	return out
}

// checkout makes a checkout of the step's commit.
func checkout(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, commit)
	git(t, dir, "init", "--quiet")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "--quiet", "-m", "the step's commit")
	return dir
}

// job is what a run of the finalize job left behind.
type job struct {
	code    int
	log     string
	outputs string // the job outputs it set
}

// run is runPatch with the act job's patch for changes, new content by path.
func run(t *testing.T, changes map[string]string, refusal string) job {
	t.Helper()
	agent := checkout(t)
	write(t, agent, changes)
	git(t, agent, "add", "--all")
	patch := git(t, agent, "diff", "--cached", "--binary", "--no-renames", "--full-index")
	return runPatch(t, patch, refusal)
}

// runPatch runs the finalize job for a step that allows only tests, with the act job's patch. With a
// refusal, Cloud KMS decrypts nothing.
func runPatch(t *testing.T, patch []byte, refusal string) job {
	t.Helper()
	return runPatchOn(t, func(string) {}, patch, refusal)
}

// runPatchOn is runPatch once change has changed the job's checkout of the step's commit.
func runPatchOn(t *testing.T, change func(checkout string), patch []byte, refusal string) job {
	t.Helper()
	return runPatchIn(t, change, patch, refusal, nil)
}

// runPatchIn is runPatchOn with more files in loom, and more in the job's environment.
func runPatchIn(t *testing.T, change func(checkout string), patch []byte, refusal string, more map[string]map[string]string) job {
	t.Helper()
	kms := envelopetest.CloudKMS(t, refusal, 1) // the one call that encrypts
	sealed, err := envelope.Seal(context.Background(), kms, patch)
	if err != nil {
		t.Fatal(err)
	}
	loom, artifact := t.TempDir(), t.TempDir()
	write(t, loom, map[string]string{
		"config/sandbox/s.yaml": onlyTests,
	})
	write(t, loom, more["files"])
	write(t, artifact, map[string]string{"patch.sealed": string(sealed)})
	commit := checkout(t)
	change(commit)
	env := map[string]string{
		"STEP": "s", "COMMIT_DIR": commit, "ARTIFACT_DIR": artifact, "GITHUB_OUTPUT": filepath.Join(t.TempDir(), "outputs"),
		"ARTIFACT_KEY": kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	for k, v := range more["env"] {
		env[k] = v
	}
	var log bytes.Buffer
	code := finalize.Main(loom, func(name string) string { return env[name] }, &log)
	outputs, err := os.ReadFile(env["GITHUB_OUTPUT"])
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return job{code, log.String(), string(outputs)}
}

// onRunPage gives the one annotation in the job's log, by its command, as GitHub shows it on the
// run page. The log must hold nothing else, so nothing in it acts as another command.
func (j job) onRunPage(t *testing.T, command string) string {
	t.Helper()
	text, ok := strings.CutPrefix(strings.TrimSuffix(j.log, "\n"), "::"+command+"::")
	if !ok || strings.ContainsAny(text, "\r\n") {
		t.Fatalf("the log isn't one %s:\n%s", command, j.log)
	}
	return strings.NewReplacer("%25", "%", "%0D", "\r", "%0A", "\n").Replace(text)
}

// Scenario: A patch within the policy (spec step-result).
func TestPatchWithinPolicy(t *testing.T) {
	j := run(t, map[string]string{"internal/run/a_test.go": "a2\n", "internal/run/new_test.go": "n\n"}, "")
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	want := "The patch is within the policy of step s. It changes:\n" +
		`"internal/run/a_test.go"` + "\n" + `"internal/run/new_test.go"`
	if got := j.onRunPage(t, "notice"); got != want {
		t.Errorf("run page = %q, want %q", got, want)
	}
	// By which the workflow goes on to open the pull request.
	if j.outputs != "result=patch\n" {
		t.Errorf("job outputs = %q", j.outputs)
	}
}

// Scenario: One file outside the policy (spec step-result).
func TestOneFileOutsidePolicy(t *testing.T) {
	j := run(t, map[string]string{
		"internal/run/a_test.go": "a2\n", "internal/run/b_test.go": "b2\n", "internal/run/new_test.go": "n\n",
		"internal/run/helper.go": "h2\n",
	}, "")
	if j.code == 0 {
		t.Error("the job passed a patch that changes internal/run/helper.go")
	}
	want := "the patch is rejected: the policy of step s doesn't allow a change to:\n" + `"internal/run/helper.go"`
	if got := j.onRunPage(t, "error"); got != want {
		t.Errorf("run page = %q, want %q", got, want)
	}
}

// Scenario: A new file under a hidden file's name (spec step-result), case: git's own reason for
// refusing the patch is on the run page.
func TestRefusedPatch(t *testing.T) {
	j := runPatch(t, []byte("diff --git a/internal/run/a_test.go b/internal/run/a_test.go\nnew file mode 100644\n"+
		"--- /dev/null\n+++ b/internal/run/a_test.go\n@@ -0,0 +1 @@\n+mine\n"), "")
	if got := j.onRunPage(t, "error"); j.code == 0 || !strings.Contains(got, "internal/run/a_test.go: already exists") {
		t.Errorf("exit code %d, run page %q; want a failure with git's reason", j.code, got)
	}
}

// Scenario: A checkout git can't read (spec step-result).
func TestCheckoutGitCannotRead(t *testing.T) {
	for name, file := range map[string]string{"no repository": ".git", "a broken index": ".git/index"} {
		t.Run(name, func(t *testing.T) {
			patch := []byte("diff --git a/internal/run/new_test.go b/internal/run/new_test.go\nnew file mode 100644\n" +
				"--- /dev/null\n+++ b/internal/run/new_test.go\n@@ -0,0 +1 @@\n+mine\n")
			j := runPatchOn(t, func(checkout string) {
				if err := os.RemoveAll(filepath.Join(checkout, file)); err != nil {
					t.Fatal(err)
				}
				write(t, checkout, map[string]string{file: "not git's"})
			}, patch, "")
			got := j.onRunPage(t, "error")
			if j.code == 0 || !strings.Contains(got, "fatal: ") || strings.Contains(got, "the patch is rejected") {
				t.Errorf("exit code %d, run page %q; want a failure with git's own message that doesn't reject the patch", j.code, got)
			}
		})
	}
}

// Scenario: A patch that changes nothing (spec step-result).
func TestPatchThatChangesNothing(t *testing.T) {
	j := run(t, nil, "")
	if got := j.onRunPage(t, "error"); j.code == 0 || !strings.Contains(got, "the patch changes nothing") {
		t.Errorf("exit code %d, run page %q; want a failure saying that the patch changes nothing", j.code, got)
	}
}

// Scenario: A file named like a workflow command (spec step-result): a line of the name is one, and
// the name holds what GitHub reads as an escaped line break.
func TestFileNamedLikeWorkflowCommand(t *testing.T) {
	j := run(t, map[string]string{"internal/run/x\n::error::%0A::notice::hi\r_test.go": "x\n"}, "")
	if got, want := j.onRunPage(t, "notice"), `"internal/run/x\n::error::%0A::notice::hi\r_test.go"`; !strings.HasSuffix(got, "changes:\n"+want) {
		t.Errorf("run page = %q, want the file's name as %q", got, want)
	}
}

// Scenario: No key in the settings (spec organization-settings).
func TestNoKeyInTheSettings(t *testing.T) {
	loom := t.TempDir()
	write(t, loom, map[string]string{"config/sandbox/s.yaml": onlyTests})
	env := map[string]string{"STEP": "s", "COMMIT_DIR": checkout(t), "ARTIFACT_DIR": t.TempDir()}
	var log bytes.Buffer
	code := finalize.Main(loom, func(name string) string { return env[name] }, &log)
	if code == 0 || !strings.Contains(log.String(), "ARTIFACT_KEY") {
		t.Errorf("exit code %d; want a failure that names ARTIFACT_KEY:\n%s", code, log.String())
	}
}

// Scenario: Cloud KMS refuses to decrypt the patch (spec step-result).
func TestCloudKMSRefuses(t *testing.T) {
	const refusal = "Permission 'cloudkms.cryptoKeyVersions.useToDecrypt' denied"
	j := run(t, map[string]string{"internal/run/a_test.go": "a2\n"}, refusal)
	if got := j.onRunPage(t, "error"); j.code == 0 || !strings.Contains(got, "decrypting the patch") || !strings.Contains(got, refusal) {
		t.Errorf("exit code %d, run page %q; want a failure with Cloud KMS's message", j.code, got)
	}
}

// Scenario: A patch from a step in a sandbox (spec sandbox-definition): the patch is checked against s-other.yaml, which
// allows what s.yaml doesn't.
func TestPatchFromAStepInASandbox(t *testing.T) {
	agent := checkout(t)
	write(t, agent, map[string]string{"src/lib.rs": "fn main() {}\n"})
	git(t, agent, "add", "--all")
	patch := git(t, agent, "diff", "--cached", "--binary", "--no-renames", "--full-index")
	other := map[string]map[string]string{"files": {"config/sandbox/s-other.yaml": "instructions: Change the Rust.\npolicy:\n  allow: [\"/src/\"]\n"}}
	if j := runPatchIn(t, func(string) {}, patch, "", other); j.code == 0 {
		t.Fatalf("the patch passed without the sandbox:\n%s", j.log)
	}
	other["env"] = map[string]string{"SANDBOX": "other"}
	j := runPatchIn(t, func(string) {}, patch, "", other)
	if j.code != 0 || j.outputs != "result=patch\n" {
		t.Errorf("exit code %d, outputs %q:\n%s", j.code, j.outputs, j.log)
	}
}

// Scenario: A sandbox that has no definition (spec sandbox-definition), and the same for a name that is a path.
func TestSandboxWithoutDefinitionInFinalize(t *testing.T) {
	for _, sandbox := range []string{"missing", "../s"} {
		j := runPatchIn(t, func(string) {}, []byte("x"), "", map[string]map[string]string{"env": {"SANDBOX": sandbox}})
		if j.code == 0 {
			t.Errorf("sandbox %q: the job succeeded:\n%s", sandbox, j.log)
		}
		if sandbox == "missing" && !strings.Contains(j.log, "s-missing.yaml") {
			t.Errorf("the log doesn't name s-missing.yaml:\n%s", j.log)
		}
	}
}
