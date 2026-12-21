package container_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// agentImage is the folder that defines the agent's image.
var agentImage = filepath.Join("..", "..", "images", "agent")

// buildAgentImage builds the agent's image from its folder with rootless Podman, as the caller,
// and gives its ID.
func buildAgentImage(t *testing.T) string {
	t.Helper()
	iid := filepath.Join(t.TempDir(), "iid")
	var out bytes.Buffer
	cmd := exec.Command("podman", "build", "--iidfile", iid, "--file", filepath.Join(agentImage, "Containerfile"), agentImage)
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("building the agent's image: %v\n%s", err, out.String())
	}
	id, err := os.ReadFile(iid)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(id))
}

// Case 2.10a (spec agent-sandbox, the image that "The agent adds a hook" and "Editing outside the
// policy" run in): the agent's image, built from loom's lockfile, runs the pinned Claude Code as
// the agent, in its container under gVisor, read-only and with no network.
func TestAgentImageRunsClaudeCode(t *testing.T) {
	a := agent(t, map[string]string{"README.md": "read me\n"}, def)
	var pkg struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	b, err := os.ReadFile(filepath.Join(agentImage, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &pkg); err != nil {
		t.Fatal(err)
	}
	version := pkg.Dependencies["@anthropic-ai/claude-code"]
	if version == "" {
		t.Fatal("package.json pins no @anthropic-ai/claude-code")
	}
	a.Image = buildAgentImage(t)
	var out bytes.Buffer
	if err := a.Run(&out, &out, "claude", "--version"); err != nil {
		t.Fatalf("claude --version in the agent's container: %v\n%s", err, out.String())
	}
	if want := version + " (Claude Code)"; !strings.Contains(out.String(), want) {
		t.Errorf("the agent's container ran no Claude Code %s (want %q):\n%s", version, want, out.String())
	}
}
