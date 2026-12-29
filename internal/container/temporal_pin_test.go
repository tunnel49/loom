package container_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/container/containertest"
)

// pinned reads the first match of re (one group) in the file.
func pinned(t *testing.T, file string, re *regexp.Regexp) string {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	m := re.FindSubmatch(b)
	if m == nil {
		t.Fatalf("%s pins no value matching %s", file, re)
	}
	return string(m[1])
}

// Scenario: The image and ci pin another Temporal (spec agent-sandbox), for the version and for
// the SHA-256.
func TestImageAndCiPinTheSameTemporal(t *testing.T) {
	image := filepath.Join(containertest.AgentImageFolder, "Containerfile")
	ci := filepath.Join("..", "..", ".github", "workflows", "ci.yaml")
	var diffs []string
	for _, p := range []struct {
		what    string
		inImage *regexp.Regexp
		inCi    *regexp.Regexp
	}{
		{"version", regexp.MustCompile(`(?m)^ARG TEMPORAL_VERSION=(\S+)$`), regexp.MustCompile(`(?m)^\s*TEMPORAL_VERSION:\s*(\S+)\s*$`)},
		{"SHA-256", regexp.MustCompile(`(?m)^ARG TEMPORAL_SHA256=(\S+)$`), regexp.MustCompile(`(?m)^\s*TEMPORAL_SHA256:\s*(\S+)\s*$`)},
	} {
		a, b := pinned(t, image, p.inImage), pinned(t, ci, p.inCi)
		if a != b {
			diffs = append(diffs, fmt.Sprintf("the %s differs: %s has %s, %s has %s", p.what, image, a, ci, b))
		}
	}
	if len(diffs) > 0 {
		t.Errorf("Temporal's server is pinned differently:\n%s\nChange both in one pull request.", strings.Join(diffs, "\n"))
	}
}

// Scenario: Another file in the place of Temporal's server (spec agent-sandbox): with another
// download, the build fails and there is no image.
func TestAgentImageBuildRefusesOtherTemporal(t *testing.T) {
	skipWithoutPodman(t)
	id, out, err := containertest.BuildAgentImage("--build-arg", "TEMPORAL_URL=https://github.com/temporalio/cli/releases/download/v1.10.0/temporal_cli_1.10.0_linux_amd64.tar.gz")
	if err == nil || id != "" {
		t.Fatalf("the build with another file as Temporal gave image %q, error %v:\n%s", id, err, out)
	}
	if !strings.Contains(out, "FAILED") && !strings.Contains(out, "did NOT match") {
		t.Errorf("the build failed, but not at the checksum:\n%s", out)
	}
}

// Scenario: Loom's tests in build/ in the agent's container (spec agent-sandbox), the image's side:
// LOOM_TEMPORAL names a program there for every Step.
func TestAgentImageSetsLoomTemporal(t *testing.T) {
	a := agent(t, map[string]string{"README.md": "read me\n"}, def)
	a.Image = containertest.AgentImage(t)
	var out strings.Builder
	if err := a.Run(&out, &out, "sh", "-c", `"$LOOM_TEMPORAL" --version`); err != nil || !strings.Contains(out.String(), "temporal") {
		t.Errorf("LOOM_TEMPORAL doesn't run in the agent's container: %v\n%s", err, out.String())
	}
}

func skipWithoutPodman(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("podman"); err != nil {
		if os.Getenv("LOOM_CONTAINER_TESTS") != "" {
			t.Fatal("LOOM_CONTAINER_TESTS is set but there is no podman")
		}
		t.Skip("no podman")
	}
}
