package finalize_test

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/finalize"
)

const (
	onlyDocs = "instructions: Change the docs.\npolicy:\n  allow: [\"/docs/**\"]\n"
)

// inSandbox runs the finalize job for step "s" in sandbox, with the definitions on loom's main, over the act job's patch
// for changes.
func inSandbox(t *testing.T, sandbox string, changes map[string]string) job {
	t.Helper()
	agent := checkout(t)
	write(t, agent, changes)
	git(t, agent, "add", "--all")
	patch := git(t, agent, "diff", "--cached", "--binary", "--no-renames", "--full-index")
	kms := envelopetest.CloudKMS(t, "", 1)
	sealed, err := envelope.Seal(context.Background(), kms, patch)
	if err != nil {
		t.Fatal(err)
	}
	loom, artifact := t.TempDir(), t.TempDir()
	write(t, loom, map[string]string{"config/sandbox/s.yaml": onlyTests, "config/sandbox/s-other.yaml": onlyDocs})
	write(t, artifact, map[string]string{"patch.sealed": string(sealed)})
	env := map[string]string{
		"STEP": "s", "SANDBOX": sandbox, "COMMIT_DIR": checkout(t), "ARTIFACT_DIR": artifact,
		"GITHUB_OUTPUT": filepath.Join(t.TempDir(), "outputs"),
		"ARTIFACT_KEY":  kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	var log bytes.Buffer
	code := finalize.Main(loom, func(name string) string { return env[name] }, &log)
	return job{code: code, log: log.String()}
}

// Scenario: A patch from a step in a sandbox (spec sandbox-definition).
func TestAPatchFromAStepInASandbox(t *testing.T) {
	change := map[string]string{"docs/new.md": "n\n"}
	if j := inSandbox(t, "other", change); j.code != 0 {
		t.Errorf("exit code %d, want the patch passed by s-other.yaml:\n%s", j.code, j.log)
	}
	if j := inSandbox(t, "", change); j.code == 0 {
		t.Error("the patch passed by s.yaml, which doesn't allow docs/")
	}
	if j := inSandbox(t, "other", map[string]string{"internal/run/a_test.go": "a2\n"}); j.code == 0 {
		t.Error("the patch passed by s-other.yaml, which doesn't allow a test")
	}
}

// Scenario: A sandbox that has no definition (spec sandbox-definition), and a name that is a path.
func TestFinalizeInASandboxThatHasNoDefinition(t *testing.T) {
	for _, sandbox := range []string{"missing", "../s"} {
		if j := inSandbox(t, sandbox, map[string]string{"docs/new.md": "n\n"}); j.code == 0 {
			t.Errorf("the job passed a patch in the sandbox %q", sandbox)
		}
	}
}
