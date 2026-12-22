// Package containertest builds the agent's image, for tests that run it.
package containertest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// AgentImageFolder is the folder that defines the agent's image, from the folder of a package
// internal/<name>, where its tests run.
var AgentImageFolder = filepath.Join("..", "..", "images", "agent")

// AgentImage builds the agent's image from its folder with rootless Podman, as the caller, and
// gives its ID.
func AgentImage(t *testing.T) string {
	t.Helper()
	iid := filepath.Join(t.TempDir(), "iid")
	var out bytes.Buffer
	cmd := exec.Command("podman", "build", "--iidfile", iid, "--file", filepath.Join(AgentImageFolder, "Containerfile"), AgentImageFolder)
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
