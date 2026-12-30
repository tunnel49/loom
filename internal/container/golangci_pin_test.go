package container_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/container/containertest"
)

// Scenario: The image and the list name another version (spec agent-sandbox): the version of golangci-lint in the image's
// Containerfile is the one that the first lines of config/golangci.yaml name. The failure names both files and both versions.
func TestImageAndListNameTheSameGolangciLint(t *testing.T) {
	image := filepath.Join(containertest.AgentImageFolder, "Containerfile")
	list := filepath.Join("..", "..", "config", "golangci.yaml")
	a := pinned(t, image, regexp.MustCompile(`(?m)^ARG GOLANGCI_LINT_VERSION=(\S+)$`))
	b := pinned(t, list, regexp.MustCompile(`(?m)^# .*run by golangci-lint (\d+\.\d+\.\d+)\.`))
	if a != b {
		t.Errorf("golangci-lint is pinned differently: %s has %s, %s has %s. Change both in one pull request.", image, a, list, b)
	}
}

// Case: the pinned release is the one of the proposal, by its SHA-256, for the download of the release's file.
func TestImagePinsTheGolangciLintRelease(t *testing.T) {
	image := filepath.Join(containertest.AgentImageFolder, "Containerfile")
	sum := pinned(t, image, regexp.MustCompile(`(?m)^ARG GOLANGCI_LINT_SHA256=(\S+)$`))
	if !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(sum) {
		t.Errorf("%s pins the SHA-256 %q", image, sum)
	}
	url := pinned(t, image, regexp.MustCompile(`(?m)^ARG GOLANGCI_LINT_URL=(\S+)$`))
	if want := "https://github.com/golangci/golangci-lint/releases/download/v${GOLANGCI_LINT_VERSION}/golangci-lint-${GOLANGCI_LINT_VERSION}-linux-amd64.tar.gz"; url != want {
		t.Errorf("the download is %s, want %s", url, want)
	}
}

// Scenario: Another file in the place of golangci-lint (spec agent-sandbox): with another release got as golangci-lint, the
// build fails at the checksum and there is no image.
func TestAgentImageBuildRefusesOtherGolangciLint(t *testing.T) {
	skipWithoutPodman(t)
	id, out, err := containertest.BuildAgentImage("--build-arg", "GOLANGCI_LINT_URL=https://github.com/golangci/golangci-lint/releases/download/v2.15.0/golangci-lint-2.15.0-linux-amd64.tar.gz")
	if err == nil || id != "" {
		t.Fatalf("the build with another file as golangci-lint gave image %q, error %v:\n%s", id, err, out)
	}
	if !strings.Contains(out, "FAILED") && !strings.Contains(out, "did NOT match") {
		t.Errorf("the build failed, but not at the checksum:\n%s", out)
	}
}

// Scenario: The linters' tests in the agent's container (spec agent-sandbox): go test ./internal/golangci in the container under
// gVisor, with loom's repository in the workspace as the step implement opens it, passes and skips no test; and
// golangci-lint version there names the version of config/golangci.yaml.
func TestAgentImageRunsTheLintersTests(t *testing.T) {
	step, err := readFile(filepath.Join("..", "..", "config", "sandbox", "implement.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	a := agentFrom(t, filepath.Join("..", ".."), step)
	a.Image = containertest.AgentImage(t)
	var out bytes.Buffer
	version := pinned(t, filepath.Join("..", "..", "config", "golangci.yaml"), regexp.MustCompile(`(?m)^# .*run by golangci-lint (\d+\.\d+\.\d+)\.`))
	if err := a.Run(&out, &out, "sh", "-c", "golangci-lint version && go test -count=1 -v ./internal/golangci"); err != nil {
		t.Fatalf("the linters' tests in the agent's container: %v\n%s", err, out.String())
	}
	if !regexp.MustCompile(fmt.Sprintf(`golangci-lint has version %s `, regexp.QuoteMeta(version))).MatchString(out.String()) {
		t.Errorf("golangci-lint version doesn't name %s:\n%s", version, out.String())
	}
	if strings.Contains(out.String(), "--- SKIP") || !strings.Contains(out.String(), "--- PASS: TestIgnoredError") {
		t.Errorf("a test skipped itself, or none ran:\n%s", out.String())
	}
}

func readFile(name string) (string, error) {
	b, err := os.ReadFile(name)
	return string(b), err
}
