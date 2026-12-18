// Package container runs the agent in its container (docs/sandbox.md, "The agent's container"):
// rootless Podman, run by the job's unprivileged user, with gVisor's runsc as the runtime.
package container

import (
	"io"
	"os/exec"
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
}

// Args are podman's arguments that run command in the agent's container.
func (a Agent) Args(command ...string) []string {
	gid := strconv.Itoa(a.WorkspaceGID)
	args := []string{
		"run", "--rm",
		"--runtime", a.Runtime,
		// Rootless runsc can't set up cgroups without delegation to the caller; until it has it
		// (CPU, memory and process limits, task 6.5), runsc leaves them alone.
		"--runtime-flag", "ignore-cgroups",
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
		"--network", "none",
		"--mount", "type=bind,src=" + a.Workspace + ",dst=/workspace",
		"--workdir", "/workspace",
		a.Image,
	}
	return append(args, command...)
}

// Run runs command in the agent's container and waits for it to stop. Its output goes to stdout
// and stderr, Podman's own messages included.
func (a Agent) Run(stdout, stderr io.Writer, command ...string) error {
	cmd := exec.Command("podman", a.Args(command...)...)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return cmd.Run()
}
