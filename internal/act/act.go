// Package act is the job of a sandboxed step that the agent runs in (docs/sandbox.md, "Inside
// the act job"). So far it only gets the agent's image ready; no agent starts yet.
package act

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/container"
)

// Main runs the job from loom, a checkout of loom's main, and gives its exit code. Its messages
// and those of the programs it runs go to out.
func Main(loom string, getenv func(string) string, out io.Writer) int {
	if err := pullImage(loom, getenv("PACKAGES_READ_TOKEN"), out); err != nil {
		fmt.Fprintf(out, "::error::%v\n", err)
		return 1
	}
	return 0
}

// pullImage checks and pulls the agent's image that loom pins. The registry login it needs, with
// token, is in a folder of its own that is removed before it returns.
func pullImage(loom, token string, out io.Writer) error {
	if token == "" {
		return errors.New("PACKAGES_READ_TOKEN is empty: the organization secret of that name, which can read packages, isn't given to this job")
	}
	pin, err := os.ReadFile(filepath.Join(loom, "config", "sandbox", "agent-image"))
	if err != nil {
		return err
	}
	login, err := os.MkdirTemp("", "registry-login-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(login)
	image := strings.TrimSpace(string(pin))
	registry, _, _ := strings.Cut(image, "/")
	// The registry goes by the token alone; the user name only has to be there.
	cmd := exec.Command("podman", "login", "--authfile", filepath.Join(login, "config.json"),
		"--username", "loom", "--password-stdin", registry)
	cmd.Stdin = strings.NewReader(token)
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("logging in to %s: %w", registry, err)
	}
	return container.Agent{Image: image, RegistryLogin: login}.Pull(out)
}
