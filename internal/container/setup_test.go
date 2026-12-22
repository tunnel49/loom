package container_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// setupStandIn stands in for each program of the setup that unpacks, runs or changes something. It
// records its call.
const setupStandIn = `#!/bin/sh
echo "$(basename "$0") $*" >> "$CALLS"
`

// curlStandIn downloads a release that isn't the pinned one.
const curlStandIn = `#!/bin/sh
while [ $# -gt 0 ]; do
	[ "$1" != -o ] || echo "another release" > "$2"
	shift
done
`

// Scenario: Not the pinned gVisor release (spec agent-sandbox). It runs the setup's own script, as
// the runner does.
func TestNotThePinnedGVisorRelease(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", ".github", "actions", "sandbox-setup", "action.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var action struct {
		Runs struct {
			Steps []struct {
				Run string
				Env map[string]string
			}
		}
	}
	if err := yaml.Unmarshal(content, &action); err != nil {
		t.Fatal(err)
	}
	if len(action.Runs.Steps) != 1 {
		t.Fatalf("the setup has %d steps, want 1", len(action.Runs.Steps))
	}
	step := action.Runs.Steps[0]
	bin, temp := t.TempDir(), t.TempDir()
	calls := filepath.Join(t.TempDir(), "calls")
	for name, script := range map[string]string{
		"curl": curlStandIn, "tar": setupStandIn, "sudo": setupStandIn, "podman": setupStandIn,
	} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", step.Run)
	cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"CALLS="+calls, "RUNNER_TEMP="+temp, "GITHUB_OUTPUT="+filepath.Join(temp, "outputs"))
	for name, value := range step.Env {
		cmd.Env = append(cmd.Env, name+"="+value)
	}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Errorf("the setup succeeded:\n%s", out)
	}
	if !strings.Contains(string(out), "checksum did NOT match") {
		t.Errorf("the log doesn't say that the checksum didn't match:\n%s", out)
	}
	if got, err := os.ReadFile(calls); !os.IsNotExist(err) {
		t.Errorf("the setup went on (%v):\n%s", err, got)
	}
}
