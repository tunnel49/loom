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
func AgentImage(t testing.TB) string {
	t.Helper()
	id, out, err := BuildAgentImage()
	if err != nil {
		t.Fatalf("building the agent's image: %v\n%s", err, out)
	}
	return id
}

// RustImage builds the agent's image for Rust, the target `rust` of the same Containerfile, and
// gives its ID.
func RustImage(t testing.TB) string {
	t.Helper()
	id, out, err := BuildAgentImage("--target", "rust")
	if err != nil {
		t.Fatalf("building the agent's image for Rust: %v\n%s", err, out)
	}
	return id
}

// BuildAgentImage builds the agent's image with the given extra arguments to podman build. It
// gives the image's ID (empty if there is none), and the build's output.
func BuildAgentImage(args ...string) (id, output string, err error) {
	dir, err := os.MkdirTemp("", "iid")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(dir)
	iid := filepath.Join(dir, "iid")
	var out bytes.Buffer
	cmd := exec.Command("podman", append([]string{"build", "--iidfile", iid}, append(args, "--file", filepath.Join(AgentImageFolder, "Containerfile"), AgentImageFolder)...)...)
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		return "", out.String(), err
	}
	b, err := os.ReadFile(iid)
	if err != nil {
		return "", out.String(), err
	}
	return strings.TrimSpace(string(b)), out.String(), nil
}
