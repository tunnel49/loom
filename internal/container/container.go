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
	// container (the caller needs a subordinate gid entry for it) and given to the agent, so it
	// can change the writable files.
	WorkspaceGID int
	// Sockets are the host sockets the agent may connect to, each mounted into the container on
	// its own.
	Sockets []Socket
	// RegistryLogin is a folder whose config.json, in Docker's format, holds the login to the
	// image's registry, for Pull. Empty means the caller's own logins, if any.
	RegistryLogin string
}

// Socket is a host socket file mounted into the agent's container.
type Socket struct {
	// Host is the socket's path on the host; Path is where the agent finds it.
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
		// group is the caller's own group, mapped in by its subordinate gid entry; every other
		// owner shows as nobody.
		"--uidmap", "0:1:1", "--uidmap", agentUID + ":2:1",
		"--gidmap", gid + ":1:1", "--gidmap", "0:2:1", "--gidmap", agentUID + ":3:1",
		"--group-add", gid,
		"--user", agentUID + ":" + agentUID,
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--read-only",
		"--tmpfs", "/tmp:rw,noexec,nosuid,size=100m",
		"--tmpfs", "/home/agent:rw,noexec,nosuid,size=500m",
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
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return cmd.Run()
}
