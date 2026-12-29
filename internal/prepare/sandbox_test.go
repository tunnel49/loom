package prepare_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
)

// Scenario: A step in a sandbox (spec sandbox-definition).
func TestAStepInASandbox(t *testing.T) {
	kms := envelopetest.CloudKMS(t, "", 0)
	files := map[string]string{
		"s.yaml":       "instructions: Write it.\npermissions:\n  readable: [\"/internal/\"]\n",
		"s-other.yaml": "instructions: Write it in other.\npermissions:\n  readable: [\"/docs/\"]\n",
	}
	j := runOn(t, kms, "", map[string]string{"internal/run.go": "package run\n", "docs/a.md": "a\n"},
		map[string]string{"SANDBOX": "other", "STEP": "s"}, files)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if got := string(open(t, kms, j, "definition.yaml.sealed")); got != files["s-other.yaml"] {
		t.Errorf("definition handed on = %q, want that of s-other.yaml", got)
	}
}

// Scenario: A sandbox that has no definition (spec sandbox-definition), and a name that is a path.
func TestASandboxThatHasNoDefinition(t *testing.T) {
	for _, sandbox := range []string{"missing", "../s", "a/b", "Other", "-x"} {
		t.Run(sandbox, func(t *testing.T) {
			kms := envelopetest.CloudKMS(t, "", 0)
			j := runOn(t, kms, "", map[string]string{"internal/run.go": "package run\n"},
				map[string]string{"SANDBOX": sandbox, "STEP": "s"}, map[string]string{"s.yaml": stepsFile})
			if j.code == 0 || len(j.upload) != 0 {
				t.Errorf("exit code %d, uploaded %d files; want a failure and nothing uploaded", j.code, len(j.upload))
			}
			if want := "s-" + sandbox + ".yaml"; sandbox == "missing" && !strings.Contains(j.log, want) {
				t.Errorf("the log doesn't name %s:\n%s", want, j.log)
			}
		})
	}
}

// Scenario: An image that isn't there (spec sandbox-definition), and a name that is a path.
func TestAnImageThatIsNotThere(t *testing.T) {
	for _, image := range []string{"agent-image-missing", "../agent-image", "a/b"} {
		t.Run(image, func(t *testing.T) {
			kms := envelopetest.CloudKMS(t, "", 0)
			j := runOn(t, kms, "", map[string]string{"internal/run.go": "package run\n"},
				map[string]string{"STEP": "s"}, map[string]string{"s.yaml": "image: " + image + "\n" + stepsFile})
			if j.code == 0 || len(j.upload) != 0 {
				t.Errorf("exit code %d, uploaded %d files; want a failure and nothing uploaded", j.code, len(j.upload))
			}
			if image == "agent-image-missing" && !strings.Contains(j.log, "config/sandbox/"+image) {
				t.Errorf("the log doesn't name the file:\n%s", j.log)
			}
		})
	}
}

// A definition that names an image that is there is read as it is.
func TestAnImageThatIsThere(t *testing.T) {
	kms := envelopetest.CloudKMS(t, "", 0)
	j := runOn(t, kms, "", map[string]string{"internal/run.go": "package run\n"},
		map[string]string{"STEP": "s"}, map[string]string{"s.yaml": "image: agent-image-other\n" + stepsFile, "agent-image-other": "x@sha256:1\n"})
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
}
