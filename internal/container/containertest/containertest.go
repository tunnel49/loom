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

// built holds the images that this process has built, by target. Podman takes 7 seconds to find out that nothing of an
// image has changed, too long to do so for every test.
var built = map[string]string{}

// AgentImage builds the agent's image from its folder with rootless Podman, as the caller, and
// gives its ID. It builds it once per process.
func AgentImage(t testing.TB) string {
	t.Helper()
	return image(t, "")
}

// RustImage is AgentImage for the image for Rust, the target `rust` of the same Containerfile.
func RustImage(t testing.TB) string {
	t.Helper()
	return image(t, "rust")
}

func image(t testing.TB, target string) string {
	t.Helper()
	if id := built[target]; id != "" {
		return id
	}
	var args []string
	if target != "" {
		args = []string{"--target", target}
	}
	id, out, err := BuildAgentImage(args...)
	if err != nil {
		t.Fatalf("building the agent's image %s: %v\n%s", target, err, out)
	}
	built[target] = id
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
