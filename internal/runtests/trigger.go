package runtests

import (
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
)

// testsUID is the tests' user inside their container. It owns nothing in the view, which it can
// only read.
const testsUID = "64001"

// Trigger is the trigger service (docs/sandbox.md, "A build or test needs the whole repository"):
// on the host, outside the agent's container, it runs the build and tests when the agent asks
// through its socket, and hands back only their output.
type Trigger struct {
	// Checkout is the step's whole commit, unpacked; Workspace is the agent's workspace.
	Checkout, Workspace string
	// Runtime is the path of gVisor's runsc; Image is the agent's image, pinned by digest.
	Runtime, Image string
	// Command is the fixed command that runs the build and tests in the image.
	Command []string
}

// Pull pulls the image by its digest, before any run. Podman's output goes to out.
func (t Trigger) Pull(out io.Writer) error {
	cmd := exec.Command("podman", "pull", t.Image)
	cmd.Stdout, cmd.Stderr = out, out
	return cmd.Run()
}

// Args are podman's arguments that run the tests over view: read-only, no network but
// their own localhost, no sockets, no capabilities, writing only to their own tmpfs.
func (t Trigger) Args(view string) []string {
	args := []string{
		"run", "--rm",
		"--pull", "never",
		"--runtime", t.Runtime,
		// No limits until the caller has cgroup delegation (task 6.5), as for the agent.
		"--runtime-flag", "ignore-cgroups",
		// DirectFS off, as for the agent (design D2).
		"--runtime-flag", "directfs=false",
		"--user", testsUID + ":" + testsUID,
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--read-only",
		// Builds run what they compile from /tmp, so it allows exec, as the agent's does.
		"--tmpfs", "/tmp:rw,nosuid,size=1g",
		"--tmpfs", "/home/tests:rw,nosuid,size=500m",
		"--env", "HOME=/home/tests", "--env", "TMPDIR=/tmp", "--env", "GOCACHE=/tmp/go-cache",
		// No network but a loopback of the container's own, made by gVisor for tests that start a
		// local server: Podman's none alone leaves it without a usable one.
		"--network", "none", "--runtime-flag", "network=none",
		"--mount", "type=bind,src=" + view + ",dst=/workspace,ro",
		"--workdir", "/workspace",
		t.Image,
	}
	return append(args, t.Command...)
}

// Serve answers each connection on ln in turn, until ln is closed: it reads nothing from it,
// runs the tests over a full view built afresh, writes their output to it (Podman's messages and
// any failure to build the view included) and closes it. Asking again while a run is under way
// only waits.
func (t Trigger) Serve(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		if err := t.run(conn); err != nil {
			fmt.Fprintf(conn, "run-tests: %v\n", err)
		}
		conn.Close()
	}
}

// run runs the tests once, over a fresh full view that is removed afterwards.
func (t Trigger) run(out io.Writer) error {
	dir, err := os.MkdirTemp("", "run-tests-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	view := filepath.Join(dir, "view")
	if err := View(t.Checkout, t.Workspace, view); err != nil {
		return err
	}
	cmd := exec.Command("podman", t.Args(view)...)
	cmd.Stdout, cmd.Stderr = out, out
	return cmd.Run()
}

// Listen makes the trigger socket at path, for Serve. Mounted into the agent's container, the
// socket's owner shows as nobody there, so anyone may connect to it; on the host, path's folder
// keeps others out.
func Listen(path string) (net.Listener, error) {
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(path, 0o666); err != nil {
		ln.Close()
		return nil, err
	}
	return ln, nil
}
