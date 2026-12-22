// Package act is the job of a sandboxed step that the agent runs in (docs/sandbox.md, "Inside
// the act job"). So far it opens the workspace that prepare packed and gets the agent's image
// ready; no agent starts yet.
package act

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/tunnel49/loom/internal/container"
	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/workspace"
)

// Main runs the job from loom, a checkout of loom's main, and gives its exit code. Its messages
// and those of the programs it runs go to out.
func Main(loom string, getenv func(string) string, out io.Writer) int {
	err := openWorkspace(loom, getenv)
	if err == nil {
		err = pullImage(loom, getenv("PACKAGES_READ_TOKEN"), out)
	}
	if err != nil {
		fmt.Fprintf(out, "::error::%v\n", err)
		return 1
	}
	return 0
}

// openWorkspace decrypts the workspace in ARTIFACT_DIR, the prepare job's artifact, and unpacks it
// in COMMIT_DIR if its SHA-256 is WORKSPACE_SHA256, the prepare job's output. The
// decrypted archive is never written to disk.
func openWorkspace(loom string, getenv func(string) string) error {
	kms, err := envelope.LoomKey(loom, getenv)
	if err != nil {
		return err
	}
	sealed, err := os.ReadFile(filepath.Join(getenv("ARTIFACT_DIR"), "workspace.tar.sealed"))
	if err != nil {
		return err
	}
	packed, err := envelope.Open(context.Background(), kms, sealed)
	if err != nil {
		return fmt.Errorf("act: decrypting the workspace: %w", err)
	}
	if got, want := fmt.Sprintf("%x", sha256.Sum256(packed)), getenv("WORKSPACE_SHA256"); got != want {
		return fmt.Errorf("act: the workspace's SHA-256 is %s, but the prepare job packed %s", got, want)
	}
	if err := workspace.Unpack(bytes.NewReader(packed), getenv("COMMIT_DIR")); err != nil {
		return fmt.Errorf("act: unpacking the workspace: %w", err)
	}
	return nil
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
