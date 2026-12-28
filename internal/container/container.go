// Package container runs the agent in its container (docs/sandbox.md, "The agent's container"):
// rootless Podman, run by the job's unprivileged user, with gVisor's runsc as the runtime.
package container

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// agentUID is the agent's user inside the container. It and the agent's own group are mapped to
// subordinate ids of the caller that no account on the VM has, so the agent owns nothing there.
const agentUID = "64000"

// Agent is the agent's container.
type Agent struct {
	// Runtime is the path of gVisor's runsc.
	Runtime string
	// Image is the agent's image, pinned by digest.
	Image string
	// Workspace is the agent's workspace on the host, bound at /workspace.
	Workspace string
	// WorkspaceGID is the workspace group: the group of the workspace's files, mapped into the
	// container as its group 0 (the caller needs a subordinate gid entry for it) and given to the
	// agent, so it can change the writable files.
	WorkspaceGID int
	// Sockets are the host sockets the agent may connect to, each mounted into the container on
	// its own.
	Sockets []Socket
	// ReadOnly are host files or folders mounted into the container that the agent can't change.
	ReadOnly []Mount
	// Env are environment variables for the agent, each as NAME=value. It can read them, so none
	// may be a secret.
	Env []string
	// Stdin is what the command reads on its standard input; nothing if empty.
	Stdin string
	// RegistryLogin is a folder whose config.json, in Docker's format, holds the login to the
	// image's registry, for Pull. Empty means the caller's own logins, if any.
	RegistryLogin string
}

// Socket is a host socket file mounted into the agent's container.
type Socket struct {
	// Host is the socket's path on the host; Path is where the agent finds it.
	Host, Path string
}

// Mount is a host file or folder mounted into the agent's container.
type Mount struct {
	// Host is its path on the host; Path is where the agent finds it.
	Host, Path string
}

// Args are podman's arguments that run command in the agent's container.
func (a Agent) Args(command ...string) []string {
	gid := strconv.Itoa(a.WorkspaceGID)
	args := []string{
		"run", "--rm",
		// The image is pulled beforehand (Pull): pulled under the agent's maps, a layer with an
		// owner they don't map (alpine's shadow group, 42) can't be unpacked.
		"--pull", "never",
		"--runtime", a.Runtime,
		// Rootless runsc can't set up cgroups without delegation to the caller; until it has it
		// (CPU, memory and process limits, task 6.5), runsc leaves them alone.
		"--runtime-flag", "ignore-cgroups",
		// DirectFS off: the sentry opens no host file itself, every file goes through the gofer.
		// A lasting default (design D2): the agent's tools are not where its time goes.
		"--runtime-flag", "directfs=false",
		// Inside, uid 0 and the agent are the caller's first two subordinate uids. The workspace
		// group, which the caller has a subordinate gid entry for, is group 0 there; every other
		// owner shows as nobody. It is group 0 because that is the gofer's own group, which opens
		// the agent's files: runsc drops the gofer's other groups when it may connect to host
		// sockets, and it could then no longer write the workspace.
		"--uidmap", "0:1:1", "--uidmap", agentUID + ":2:1",
		"--gidmap", "0:@" + gid + ":1", "--gidmap", agentUID + ":2:1",
		"--group-add", "0",
		"--user", agentUID + ":" + agentUID,
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--read-only",
		// Both allow exec: go test runs what it builds in /tmp, and go run what it kept in its cache in
		// the home folder. The agent can run what it puts in the workspace anyway.
		"--tmpfs", "/tmp:rw,nosuid,size=1g",
		"--tmpfs", "/home/agent:rw,nosuid,size=2g",
		"--env", "HOME=/home/agent",
		// No network but a loopback of the container's own, made by gVisor: Podman's none alone
		// leaves it without a usable one.
		"--network", "none", "--runtime-flag", "network=none",
		"--mount", "type=bind,src=" + a.Workspace + ",dst=/workspace",
		"--workdir", "/workspace",
	}
	if len(a.Sockets) > 0 {
		// runsc connects to host sockets only when told to; open lets the agent connect to the
		// sockets it can see, which are only the ones mounted here, never create or bind one.
		args = append(args, "--runtime-flag", "host-uds=open")
	}
	for _, s := range a.Sockets {
		args = append(args, "--mount", "type=bind,src="+s.Host+",dst="+s.Path)
	}
	for _, m := range a.ReadOnly {
		args = append(args, "--mount", "type=bind,src="+m.Host+",dst="+m.Path+",ro")
	}
	for _, v := range a.Env {
		args = append(args, "--env", v)
	}
	if a.Stdin != "" {
		args = append(args, "--interactive")
	}
	args = append(args, a.Image)
	return append(args, command...)
}

// Pull pulls the agent's image by its digest, before the container is run, once its build
// provenance shows that loom's image workflow built it on main. An image that fails the check, or
// can't be checked, is not pulled, and Run never pulls one, so no agent starts from it. The
// output of gh and Podman goes to out.
func (a Agent) Pull(out io.Writer) error {
	// The same check agent-image.yaml makes on the image it publishes.
	check := exec.Command("gh", "attestation", "verify", "oci://"+a.Image,
		"--repo", "tunnel49/loom",
		"--signer-workflow", "tunnel49/loom/.github/workflows/agent-image.yaml",
		"--source-ref", "refs/heads/main")
	pull := []string{"pull"}
	if a.RegistryLogin != "" {
		check.Env = append(os.Environ(), "DOCKER_CONFIG="+a.RegistryLogin)
		pull = append(pull, "--authfile", filepath.Join(a.RegistryLogin, "config.json"))
	}
	check.Stdout, check.Stderr = out, out
	if err := check.Run(); err != nil {
		return fmt.Errorf("checking that loom's main built %s: %w", a.Image, err)
	}
	cmd := exec.Command("podman", append(pull, a.Image)...)
	cmd.Stdout, cmd.Stderr = out, out
	return cmd.Run()
}

// Run runs command in the agent's container and waits for it to stop. Its output goes to stdout
// and stderr, Podman's own messages included.
func (a Agent) Run(stdout, stderr io.Writer, command ...string) error {
	cmd := exec.Command("podman", a.Args(command...)...)
	if a.Stdin != "" {
		cmd.Stdin = strings.NewReader(a.Stdin)
	}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return cmd.Run()
}
