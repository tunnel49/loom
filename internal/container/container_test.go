package container_test

import (
	"bytes"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/loom/internal/container"
	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/patch"
	"github.com/tunnel49/loom/internal/runtests"
	"github.com/tunnel49/loom/internal/workspace"
)

// image is a small public image with a shell, pinned by digest, standing in for the agent's image
// until that is built.
const image = "docker.io/library/alpine@sha256:bc21487101ae47172509130ee1092cc273a831968d64b617776d1f69c81e42ab"

// agent gives an Agent for a workspace built from files (path: content) by d, as the act job
// builds it: a folder in the workspace group, setgid, so every file in it takes that group. It
// needs rootless Podman, gVisor's runsc and a workspace group mapped into the caller's containers
// (LOOM_WORKSPACE_GID; LOOM_RUNSC names runsc). Without them the test is skipped, unless
// LOOM_CONTAINER_TESTS is set, as in ci, where it fails.
func agent(t *testing.T, files map[string]string, def string) container.Agent {
	t.Helper()
	src := t.TempDir()
	for name, content := range files {
		p := filepath.Join(src, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return agentFrom(t, src, def)
}

// agentFrom is agent for a workspace built from the checkout src.
func agentFrom(t *testing.T, src string, def string) container.Agent {
	t.Helper()
	gid, err := strconv.Atoi(os.Getenv("LOOM_WORKSPACE_GID"))
	runsc := os.Getenv("LOOM_RUNSC")
	if err != nil || runsc == "" {
		if os.Getenv("LOOM_CONTAINER_TESTS") != "" {
			t.Fatal("LOOM_CONTAINER_TESTS is set but LOOM_WORKSPACE_GID or LOOM_RUNSC is not")
		}
		t.Skip("no gVisor set up: LOOM_WORKSPACE_GID and LOOM_RUNSC are not set")
	}
	d, err := definition.Parse([]byte(def))
	if err != nil {
		t.Fatal(err)
	}
	ws := filepath.Join(t.TempDir(), "workspace")
	if err := os.Mkdir(ws, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chown(ws, -1, gid); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ws, 0o755|os.ModeSetgid); err != nil {
		t.Fatal(err)
	}
	if err := workspace.Build(src, ws, d); err != nil {
		t.Fatal(err)
	}
	a := container.Agent{Runtime: runsc, Image: image, Workspace: ws, WorkspaceGID: gid}
	pull(t, image)
	return a
}

// pull pulls a public stand-in for the agent's image. Agent.Pull refuses it: loom didn't build it.
func pull(t *testing.T, image string) {
	t.Helper()
	if out, err := exec.Command("podman", "pull", image).CombinedOutput(); err != nil {
		t.Fatalf("podman pull %s: %v\n%s", image, err, out)
	}
}

const def = `
permissions:
  readable: ["/README.md"]
  writable: ["/internal/*.txt"]
`

// Scenario: Writing a readable file (spec agent-sandbox), the container's side.
func TestWritingReadableFile(t *testing.T) {
	a := agent(t, map[string]string{"README.md": "read me\n", "internal/a.txt": "a\n"}, def)
	var out bytes.Buffer
	err := a.Run(&out, &out, "sh", "-c", "echo changed >> /workspace/README.md")
	if err == nil {
		t.Fatalf("the write into a readable file succeeded:\n%s", out.String())
	}
	if !strings.Contains(out.String(), "Permission denied") {
		t.Errorf("the write failed, but not with permission denied: %v\n%s", err, out.String())
	}
	if got, _ := os.ReadFile(filepath.Join(a.Workspace, "README.md")); string(got) != "read me\n" {
		t.Errorf("README.md = %q, want it unchanged", got)
	}
}

// Scenario: After the setup (spec agent-sandbox), on a machine set up as the act job's is, whose
// sudo and Docker .github/actions/sandbox-setup/drop-root.sh removed before it started the tests.
func TestAfterTheSetup(t *testing.T) {
	a := agent(t, map[string]string{"README.md": "read me\n"}, def)
	for _, root := range [][]string{{"sudo", "-k", "-n", "true"}, {"docker", "version"}} {
		out, err := exec.Command(root[0], root[1:]...).CombinedOutput()
		var refused *exec.ExitError
		if !errors.As(err, &refused) {
			t.Errorf("%v: %v, want it refused:\n%s", root, err, out)
		}
	}
	var out bytes.Buffer
	if err := a.Run(&out, &out, "cat", "/workspace/README.md"); err != nil || !strings.Contains(out.String(), "read me") {
		t.Errorf("the agent's container: %v\n%s", err, out.String())
	}
}

// patchAfter gives the patch of what the shell command changes in the workspace, run in the agent's
// container.
func patchAfter(t *testing.T, a container.Agent, command string) string {
	t.Helper()
	view := t.TempDir()
	if err := os.CopyFS(view, os.DirFS(a.Workspace)); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := patch.Pull(&out); err != nil {
		t.Fatalf("Pull: %v\n%s", err, out.String())
	}
	if err := a.Run(&out, &out, "sh", "-ec", command); err != nil {
		t.Fatalf("the agent's command failed: %v\n%s", err, out.String())
	}
	p, err := patch.Diff(a.Runtime, "sha1", view, a.Workspace, &out)
	if err != nil {
		t.Fatalf("Diff: %v\n%s", err, out.String())
	}
	return string(p)
}

// Scenario: A file the agent made unreadable (spec step-artifacts).
func TestFileTheAgentMadeUnreadable(t *testing.T) {
	a := agent(t, map[string]string{"internal/a.txt": "a\n"}, def)
	t.Cleanup(func() { // so that the test's folder can be removed
		var out bytes.Buffer
		if err := a.Run(&out, &out, "sh", "-ec", "chmod 700 internal/own; rm -rf internal/own"); err != nil {
			t.Errorf("%v\n%s", err, out.String())
		}
	})
	p := patchAfter(t, a, "cd internal; mkdir own; echo unreadable > own/file; chmod 0 own/file own")
	if !strings.Contains(p, "+++ b/internal/own/file\n") || !strings.Contains(p, "\n+unreadable\n") {
		t.Errorf("patch lacks internal/own/file:\n%s", p)
	}
}

// Scenario: Writing a writable file (spec agent-sandbox), the container's side: the agent changes
// a writable file and adds a file beside it, and both are in the patch made once it has stopped.
func TestWritingWritableFile(t *testing.T) {
	a := agent(t, map[string]string{"README.md": "read me\n", "internal/a.txt": "a\n"}, def)
	p := patchAfter(t, a, "echo 'a changed' > /workspace/internal/a.txt && echo 'b added' > /workspace/internal/b.txt")
	for _, want := range []string{"+++ b/internal/a.txt", "+a changed", "+++ b/internal/b.txt", "+b added"} {
		if !strings.Contains(p, want) {
			t.Errorf("patch lacks %q:\n%s", want, p)
		}
	}
}

// node is a public image with Node.js, pinned by digest, standing in for the agent's image (whose
// hook will ask for the tests, task 2.10) to ask for the tests through the socket: busybox's nc in
// the alpine image has no Unix sockets.
const node = "docker.io/library/node@sha256:deb5d6677935319519001805859a80efb24b45a7e9e291f574809f3b938eba6f"

// ask is what the agent's hook does to ask for the tests: it connects to the trigger socket,
// sends nothing and prints what comes back until the service closes the connection.
const ask = `require("net").connect("/run/loom/run-tests.sock").on("data", d => process.stdout.write(d)).on("error", e => { console.error(e.message); process.exit(1) })`

// Scenario: Running the tests (spec agent-sandbox), the agent's side: from its container under
// gVisor, with no network, the agent asks for the tests through the trigger socket mounted alone
// into it, and gets the output of a run over the whole tree with its change.
func TestAgentAsksForTheTests(t *testing.T) {
	a := agent(t, map[string]string{"README.md": "read me\n", "internal/a.txt": "a\n"}, def)
	a.Image = node
	pull(t, node)
	var out bytes.Buffer
	if err := os.WriteFile(filepath.Join(a.Workspace, "internal", "a.txt"), []byte("changed by the agent\n"), 0o664); err != nil {
		t.Fatal(err)
	}
	checkout := t.TempDir()
	for name, content := range map[string]string{"README.md": "read me\n", "internal/a.txt": "a\n", "hidden.txt": "hidden\n"} {
		p := filepath.Join(checkout, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tr := runtests.Trigger{Checkout: checkout, Workspace: a.Workspace, Runtime: a.Runtime, Image: image,
		Command: []string{"sh", "-c", "echo tests ran over: $(cat /workspace/internal/a.txt) $(cat /workspace/hidden.txt)"}}
	out.Reset()
	if err := tr.Pull(&out); err != nil {
		t.Fatalf("Pull: %v\n%s", err, out.String())
	}
	sock := filepath.Join(t.TempDir(), "run-tests.sock")
	ln, err := runtests.Listen(sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go tr.Serve(ln)
	a.Sockets = []container.Socket{{Host: sock, Path: "/run/loom/run-tests.sock"}}
	out.Reset()
	if err := a.Run(&out, &out, "node", "-e", ask); err != nil {
		t.Fatalf("asking for the tests failed: %v\n%s", err, out.String())
	}
	if want := "tests ran over: changed by the agent hidden"; !strings.Contains(out.String(), want) {
		t.Errorf("the agent got no output of a run over the whole tree with its change (want %q):\n%s", want, out.String())
	}
}

// Scenario: Running the tests (spec agent-sandbox), mechanics: runsc may connect to host sockets
// only when the agent is given one, and each is mounted on its own, never its folder.
func TestSocketArgs(t *testing.T) {
	a := container.Agent{Runtime: "runsc", Image: image, Workspace: "/ws", WorkspaceGID: 1}
	if args := strings.Join(a.Args("true"), " "); strings.Contains(args, "host-uds") {
		t.Errorf("with no socket, runsc may still connect to host sockets: %s", args)
	}
	a.Sockets = []container.Socket{{Host: "/run/x/run-tests.sock", Path: "/run/loom/run-tests.sock"}}
	args := strings.Join(a.Args("true"), " ")
	for _, want := range []string{"--runtime-flag host-uds=open", "--mount type=bind,src=/run/x/run-tests.sock,dst=/run/loom/run-tests.sock " + image + " true"} {
		if !strings.Contains(args, want) {
			t.Errorf("args lack %q: %s", want, args)
		}
	}
}

// Scenario: Writing a readable file (spec agent-sandbox), mechanics (design D2): the agent's runsc
// runs with DirectFS off, so the sentry opens no host file itself and every file goes through the
// gofer.
func TestDirectFSOff(t *testing.T) {
	a := container.Agent{Runtime: "runsc", Image: image, Workspace: "/ws", WorkspaceGID: 1}
	if args := strings.Join(a.Args("true"), " "); !strings.Contains(args, "--runtime-flag directfs=false") {
		t.Errorf("the agent's runsc runs with DirectFS on: %s", args)
	}
}

// Scenario: A local server in the agent's container (spec agent-sandbox): a program there listens
// on 127.0.0.1, and another one connects to it and gets its answer.
func TestLocalServerInTheAgentsContainer(t *testing.T) {
	a := agent(t, map[string]string{"README.md": "read me\n"}, def)
	var out bytes.Buffer
	err := a.Run(&out, &out, "sh", "-c", `
echo "hello from localhost" | timeout 10 nc -l -s 127.0.0.1 -p 8080 &
for i in 1 2 3 4 5; do
  sleep 1
  nc -w 2 127.0.0.1 8080 </dev/null && break
done
`)
	if !strings.Contains(out.String(), "hello from localhost") {
		t.Errorf("no answer from the local server on 127.0.0.1: %v\n%s", err, out.String())
	}
}

// hostServer listens on every address of the host and gives the port, the host's own address on
// its network and a check, for after the container has stopped, that no connection came in.
func hostServer(t *testing.T) (port, addr string, untouched func()) {
	t.Helper()
	ln, err := net.Listen("tcp4", "0.0.0.0:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range addrs {
		if ip, ok := a.(*net.IPNet); ok && ip.IP.To4() != nil && ip.IP.IsGlobalUnicast() {
			addr = ip.IP.String()
			break
		}
	}
	if addr == "" {
		t.Fatal("the host has no IPv4 address but localhost")
	}
	return strconv.Itoa(ln.Addr().(*net.TCPAddr).Port), addr, func() {
		t.Helper()
		ln.(*net.TCPListener).SetDeadline(time.Now().Add(100 * time.Millisecond))
		if conn, err := ln.Accept(); err == nil {
			conn.Close()
			t.Error("the host's server got a connection from the container")
		}
	}
}

// Scenarios: A server on the host's localhost, Another host (spec agent-sandbox): a program in the
// agent's container reaches a server on the host neither on 127.0.0.1 nor on the host's address.
func TestAgentReachesNoHost(t *testing.T) {
	a := agent(t, map[string]string{"README.md": "read me\n"}, def)
	port, addr, untouched := hostServer(t)
	var out bytes.Buffer
	if err := a.Run(&out, &out, "sh", "-c",
		"for ip in 127.0.0.1 "+addr+"; do nc -w 2 $ip "+port+" </dev/null && echo reached $ip; done; echo tried both"); err != nil {
		t.Fatalf("Run: %v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "tried both") || strings.Contains(out.String(), "reached") {
		t.Errorf("want both connections tried and refused:\n%s", out.String())
	}
	untouched()
}

// Scenario: Files deleted, renamed and moved (spec agent-sandbox), the container's side, also for a
// folder inside one that is opened whole: the agent deletes a file, renames one and moves a folder
// from internal/ to cmd/, and the patch holds exactly that.
func TestDeleteRenameMove(t *testing.T) {
	a := agent(t, map[string]string{
		"cmd/main.go": "m\n", "internal/gone.go": "g\n", "internal/old.go": "o\n", "internal/pkg/deep/p.go": "p\n",
	}, "permissions:\n  writable: [\"/cmd/\", \"/internal/\"]\n")
	p := patchAfter(t, a, "cd /workspace && rm internal/gone.go && mv internal/old.go internal/new.go && mv internal/pkg cmd/pkg")
	for _, want := range []string{
		"--- a/internal/gone.go\n+++ /dev/null", "--- a/internal/old.go\n+++ /dev/null", "+++ b/internal/new.go", "+o\n",
		"--- a/internal/pkg/deep/p.go\n+++ /dev/null", "+++ b/cmd/pkg/deep/p.go", "+p\n",
	} {
		if !strings.Contains(p, want) {
			t.Errorf("patch lacks %q:\n%s", want, p)
		}
	}
	if strings.Contains(p, "cmd/main.go") {
		t.Errorf("patch holds another change:\n%s", p)
	}
}

// Scenario: A folder opened in part (spec agent-sandbox), the container's side: the agent can't
// delete a page in docs/ or rename docs/list.txt, and the patch holds neither.
func TestFolderOpenedInPartRefusesDeleteAndRename(t *testing.T) {
	a := agent(t, map[string]string{"docs/a.md": "a\n", "docs/list.txt": "l\n"},
		"permissions:\n  writable: [\"/docs/*.md\"]\n  readable: [\"/docs/list.txt\"]\n")
	for _, command := range []string{"rm /workspace/docs/a.md", "mv /workspace/docs/list.txt /workspace/docs/list2.txt"} {
		var out bytes.Buffer
		if err := a.Run(&out, &out, "sh", "-c", command); err == nil {
			t.Errorf("%s succeeded, want it refused", command)
		}
	}
	for _, name := range []string{"docs/a.md", "docs/list.txt"} {
		if _, err := os.Stat(filepath.Join(a.Workspace, name)); err != nil {
			t.Errorf("%s: %v, want it kept", name, err)
		}
	}
}

// Case (spec agent-sandbox, "The Go tests run when the agent says that it is done"): a program mounted for the agent can't be changed by it.
func TestReadOnlyMount(t *testing.T) {
	a := container.Agent{Runtime: "runsc", Image: "image", Workspace: "/w", ReadOnly: []container.Mount{{Host: "/h/testhook", Path: "/opt/loom/testhook"}}}
	if got := strings.Join(a.Args("true"), " "); !strings.Contains(got, "--mount type=bind,src=/h/testhook,dst=/opt/loom/testhook,ro image true") {
		t.Errorf("args: %s", got)
	}
}
