package runtests_test

import (
	"io"
	"io/fs"
	"maps"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/loom/internal/runtests"
)

// image is a small public image with a shell, pinned by digest, standing in for the agent's image
// (whose run-tests command runs the build and tests) until that is built.
const image = "docker.io/library/alpine@sha256:bc21487101ae47172509130ee1092cc273a831968d64b617776d1f69c81e42ab"

// needRunsc gives gVisor's runsc, LOOM_RUNSC. Without it the test is skipped, unless
// LOOM_CONTAINER_TESTS is set, as in ci, where it fails.
func needRunsc(t *testing.T) string {
	t.Helper()
	runsc := os.Getenv("LOOM_RUNSC")
	if runsc == "" {
		if os.Getenv("LOOM_CONTAINER_TESTS") != "" {
			t.Fatal("LOOM_CONTAINER_TESTS is set but LOOM_RUNSC is not")
		}
		t.Skip("no gVisor set up: LOOM_RUNSC is not set")
	}
	return runsc
}

// ask serves t on a socket and asks for a run, as the agent's hook does: it connects, sends
// nothing and reads the output until the service closes the connection. It needs rootless Podman
// and gVisor (needRunsc).
func ask(t *testing.T, tr runtests.Trigger) string {
	t.Helper()
	tr.Runtime, tr.Image = needRunsc(t), image
	var pulled strings.Builder
	if err := tr.Pull(&pulled); err != nil {
		t.Fatalf("Pull: %v\n%s", err, pulled.String())
	}
	sock := filepath.Join(t.TempDir(), "run-tests.sock")
	ln, err := runtests.Listen(sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go tr.Serve(ln)
	conn, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	out, err := io.ReadAll(conn)
	if err != nil {
		t.Fatalf("reading the output: %v", err)
	}
	return string(out)
}

// files gives the content of each file in the workspace ws.
func files(t *testing.T, ws string) map[string]string {
	t.Helper()
	all := map[string]string{}
	err := filepath.WalkDir(ws, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		all[p] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return all
}

// unchanged fails t if the files in the workspace ws aren't those it had before.
func unchanged(t *testing.T, ws string, before map[string]string) {
	t.Helper()
	if after := files(t, ws); !maps.Equal(after, before) {
		t.Errorf("the agent's workspace changed from %q to %q", before, after)
	}
}

// Scenario: Running the tests (spec agent-sandbox): after the agent changed a writable file, it
// asks for the tests and gets the output of a run over the whole tree with its change; its
// workspace is unchanged.
func TestRunningTheTests(t *testing.T) {
	checkout, ws := t.TempDir(), t.TempDir()
	write(t, checkout, map[string]string{
		"lib.sh":  "greeting=hello\n", // hidden from the agent
		"test.sh": ". /workspace/lib.sh; echo \"$greeting from the old test\"\n",
	})
	write(t, ws, map[string]string{"test.sh": ". /workspace/lib.sh; echo \"$greeting from the new test\"\n"})
	before := files(t, ws)
	out := ask(t, runtests.Trigger{Checkout: checkout, Workspace: ws, Command: []string{"sh", "/workspace/test.sh"}})
	if !strings.Contains(out, "hello from the new test") {
		t.Errorf("the output lacks the run over the whole tree with the agent's change:\n%s", out)
	}
	unchanged(t, ws, before)
}

// Scenario: A test that writes files (spec agent-sandbox): a test that writes into the
// workspace, its home and a cache leaves the agent's workspace and the patch untouched.
func TestTestThatWritesFiles(t *testing.T) {
	checkout, ws := t.TempDir(), t.TempDir()
	write(t, checkout, map[string]string{"go.mod": "module x\n"})
	write(t, ws, map[string]string{"test.sh": `
echo out > /workspace/out.txt || echo "workspace write refused"
echo changed > /workspace/test.sh || echo "test.sh write refused"
mkdir -p "$HOME/.cache" /tmp/go-cache && echo c > "$HOME/.cache/c" && echo c > /tmp/go-cache/c && echo "caches written"
`})
	before := files(t, ws)
	out := ask(t, runtests.Trigger{Checkout: checkout, Workspace: ws, Command: []string{"sh", "/workspace/test.sh"}})
	for _, want := range []string{"workspace write refused", "test.sh write refused", "caches written"} {
		if !strings.Contains(out, want) {
			t.Errorf("the output lacks %q:\n%s", want, out)
		}
	}
	unchanged(t, ws, before)
}

// Scenario: Running the tests (spec agent-sandbox), mechanics (design D2): the tests' runsc runs
// with DirectFS off, as the agent's does.
func TestTriggerDirectFSOff(t *testing.T) {
	tr := runtests.Trigger{Runtime: "runsc", Image: "img", Command: []string{"true"}}
	if args := strings.Join(tr.Args("/view"), " "); !strings.Contains(args, "--runtime-flag directfs=false") {
		t.Errorf("the tests' runsc runs with DirectFS on: %s", args)
	}
}

// Scenario: A test that starts a local server (spec agent-sandbox): a test in the tests'
// container listens on 127.0.0.1, connects to it and gets the answer.
func TestTestThatStartsALocalServer(t *testing.T) {
	checkout, ws := t.TempDir(), t.TempDir()
	write(t, ws, map[string]string{"test.sh": `
echo "hello from localhost" | timeout 10 nc -l -s 127.0.0.1 -p 8080 &
for i in 1 2 3 4 5; do
  sleep 1
  nc -w 2 127.0.0.1 8080 </dev/null && break
done
`})
	out := ask(t, runtests.Trigger{Checkout: checkout, Workspace: ws, Command: []string{"sh", "/workspace/test.sh"}})
	if !strings.Contains(out, "hello from localhost") {
		t.Errorf("the test couldn't reach its own server on 127.0.0.1:\n%s", out)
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

// Scenarios: A server on the host's localhost, Another host (spec agent-sandbox): a test in the
// tests' container reaches a server on the host neither on 127.0.0.1 nor on the host's address.
func TestTestsReachNoHost(t *testing.T) {
	needRunsc(t) // first: a sandbox without gVisor may have no address for the host's server either
	port, addr, untouched := hostServer(t)
	out := ask(t, runtests.Trigger{Checkout: t.TempDir(), Workspace: t.TempDir(), Command: []string{"sh", "-c",
		"for ip in 127.0.0.1 " + addr + "; do nc -w 2 $ip " + port + " </dev/null && echo reached $ip; done; echo tried both"}})
	if !strings.Contains(out, "tried both") || strings.Contains(out, "reached") {
		t.Errorf("want both connections tried and refused:\n%s", out)
	}
	untouched()
}
