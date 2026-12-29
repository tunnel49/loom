package container_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/container/containertest"
	"github.com/tunnel49/loom/internal/runtests"
)

// Case 2.10a (spec agent-sandbox, the image that "The agent adds a hook" and "Editing outside the
// policy" run in): the agent's image, built from loom's lockfile, runs the pinned Claude Code as
// the agent, in its container under gVisor, read-only and with no network.
func TestAgentImageRunsClaudeCode(t *testing.T) {
	a := agent(t, map[string]string{"README.md": "read me\n"}, def)
	var pkg struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	b, err := os.ReadFile(filepath.Join(containertest.AgentImageFolder, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &pkg); err != nil {
		t.Fatal(err)
	}
	version := pkg.Dependencies["@anthropic-ai/claude-code"]
	if version == "" {
		t.Fatal("package.json pins no @anthropic-ai/claude-code")
	}
	a.Image = containertest.AgentImage(t)
	var out bytes.Buffer
	if err := a.Run(&out, &out, "claude", "--version"); err != nil {
		t.Fatalf("claude --version in the agent's container: %v\n%s", err, out.String())
	}
	if want := version + " (Claude Code)"; !strings.Contains(out.String(), want) {
		t.Errorf("the agent's container ran no Claude Code %s (want %q):\n%s", version, want, out.String())
	}
}

// Scenario: Loom's setup tests in the agent's container (spec agent-sandbox): tests/run.sh, run
// in the agent's image under gVisor over the whole repository, passes every test and ends without
// an error.
func TestAgentImageRunsSetupTests(t *testing.T) {
	a := agentFrom(t, filepath.Join("..", ".."), "permissions:\n  readable: [\"/\"]\n")
	a.Image = containertest.AgentImage(t)
	var out bytes.Buffer
	if err := a.Run(&out, &out, "tests/run.sh"); err != nil {
		t.Fatalf("tests/run.sh in the agent's container: %v\n%s", err, out.String())
	}
}

// Scenario: Another file in the place of jq (spec agent-sandbox): with another file got as jq,
// the build fails and there is no image.
func TestAgentImageBuildRefusesOtherJq(t *testing.T) {
	if _, err := exec.LookPath("podman"); err != nil {
		if os.Getenv("LOOM_CONTAINER_TESTS") != "" {
			t.Fatal("LOOM_CONTAINER_TESTS is set but there is no podman")
		}
		t.Skip("no podman")
	}
	id, out, err := containertest.BuildAgentImage("--build-arg", "JQ_URL=https://github.com/jqlang/jq/releases/download/jq-1.7.1/jq-linux-amd64")
	if err == nil || id != "" {
		t.Fatalf("the build with another file as jq gave image %q, error %v:\n%s", id, err, out)
	}
	if !strings.Contains(out, "FAILED") && !strings.Contains(out, "did NOT match") {
		t.Errorf("the build failed, but not at the checksum:\n%s", out)
	}
}

// Scenario: A Go module that uses only the standard library (spec agent-sandbox): in the agent's
// image, from a cold start and with no network, run-tests builds a module and runs its tests, one
// of which starts a local server, and the agent gets their results.
func TestAgentImageTestsGoModule(t *testing.T) {
	out := goTests(t, map[string]string{
		"go.mod":  "module example.com/hello\n\ngo 1.27\n",
		"main.go": helloMain, "main_test.go": helloTest,
	})
	if !strings.Contains(out, "--- PASS: TestHello") {
		t.Errorf("the module's test didn't pass:\n%s", out)
	}
}

// Scenario: A Go module that names a newer toolchain (spec agent-sandbox): its tests run with the
// image's Go, which doesn't try to download the one go.mod suggests.
func TestAgentImageIgnoresNewerToolchain(t *testing.T) {
	out := goTests(t, map[string]string{
		"go.mod":  "module example.com/hello\n\ngo 1.27\n\ntoolchain go1.27.99\n",
		"main.go": helloMain, "main_test.go": helloTest,
	})
	if !strings.Contains(out, "--- PASS: TestHello") {
		t.Errorf("the module's test didn't pass with the image's Go:\n%s", out)
	}
}

// Scenario: The agent tests a Go module (spec agent-sandbox): with go test in its own container, from
// a cold start and with no network.
func TestAgentTestsGoModule(t *testing.T) {
	a := agent(t, map[string]string{
		"go.mod":  "module example.com/hello\n\ngo 1.27\n",
		"main.go": helloMain, "main_test.go": helloTest,
	}, "permissions:\n  readable: [\"/*\"]\n")
	a.Image = containertest.AgentImage(t)
	var out bytes.Buffer
	if err := a.Run(&out, &out, "go", "test", "-v", "./..."); err != nil || !strings.Contains(out.String(), "--- PASS: TestHello") {
		t.Errorf("the module's test didn't pass: %v\n%s", err, out.String())
	}
}

// Scenario: The agent runs a Go program twice (spec agent-sandbox): the second time, go run starts the
// program from its build cache, in the agent's home folder.
func TestAgentRunsGoProgramTwice(t *testing.T) {
	a := agent(t, map[string]string{
		"go.mod":  "module example.com/hi\n\ngo 1.27\n",
		"main.go": "package main\n\nfunc main() { println(\"hi\") }\n",
	}, "permissions:\n  readable: [\"/*\"]\n")
	a.Image = containertest.AgentImage(t)
	var out bytes.Buffer
	if err := a.Run(&out, &out, "sh", "-c", "go run . && go run ."); err != nil || strings.Count(out.String(), "hi\n") != 2 {
		t.Errorf("the program didn't run twice: %v\n%s", err, out.String())
	}
}

// Scenario: A large build cache (spec agent-sandbox).
func TestAgentHomeHoldsLargeBuildCache(t *testing.T) {
	a := agent(t, map[string]string{"go.mod": "module example.com/x\n\ngo 1.27\n"}, "permissions:\n  readable: [\"/*\"]\n")
	a.Image = containertest.AgentImage(t)
	var out bytes.Buffer
	err := a.Run(&out, &out, "sh", "-c",
		`mkdir -p "$HOME/cache" && for i in 1 2 3; do dd if=/dev/zero of="$HOME/cache/f$i" bs=1M count=500 2>&1 || exit 1; done && du -sm "$HOME/cache" | cut -f1`)
	if err != nil {
		t.Fatalf("writing 1,500 MB to the home folder failed: %v\n%s", err, out.String())
	}
	if lines := strings.Fields(out.String()); len(lines) == 0 || lines[len(lines)-1] != "1500" {
		t.Errorf("the files don't hold 1,500 MB:\n%s", out.String())
	}
}

// Scenario: A test that runs git (spec agent-sandbox).
func TestAgentRunsATestThatRunsGit(t *testing.T) {
	a := agent(t, map[string]string{
		"go.mod": "module example.com/hello\n\ngo 1.27\n",
		"git_test.go": `package main

import (
	"os/exec"
	"testing"
)

func TestCommit(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"init"}, {"-c", "user.name=a", "-c", "user.email=a@example.com", "commit", "--allow-empty", "-m", "one"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %q: %v: %s", args, err, out)
		}
	}
}
`,
	}, "permissions:\n  readable: [\"/*\"]\n")
	a.Image = containertest.AgentImage(t)
	var out bytes.Buffer
	if err := a.Run(&out, &out, "go", "test", "-v", "./..."); err != nil || !strings.Contains(out.String(), "--- PASS: TestCommit") {
		t.Errorf("the test didn't pass: %v\n%s", err, out.String())
	}
}

const helloMain = `package main

import (
	"fmt"
	"log"
	"net/http"
)

func hello(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "hello") }

func main() { log.Fatal(http.ListenAndServe("127.0.0.1:8080", http.HandlerFunc(hello))) }
`

const helloTest = `package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHello(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(hello))
	defer s.Close()
	r, err := http.Get(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Body.Close()
	if b, _ := io.ReadAll(r.Body); string(b) != "hello" {
		t.Fatalf("got %q", b)
	}
}
`

// goTests builds the agent's image and gives what the agent gets back when it asks for a build
// and test run in it over a repository of files (path: content), all of which it can see.
func goTests(t *testing.T, files map[string]string) string {
	t.Helper()
	a := agent(t, files, "permissions:\n  readable: [\"/*\"]\n")
	tr := runtests.Trigger{Checkout: a.Workspace, Workspace: a.Workspace, Runtime: a.Runtime, Image: containertest.AgentImage(t),
		Command: []string{"sh", "-c", "go build -o /dev/null ./... && go test -v ./..."}}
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
