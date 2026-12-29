// Package buildtestsincontainer_test runs the tests in loom's build/ in the agent's container under
// gVisor. It is alone in its package so that ci's line for it (go test without -v shows only the
// package and its time) shows that these tests ran there, and how long they took, the building of
// the image included.
package buildtestsincontainer_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"os/exec"

	"github.com/tunnel49/loom/internal/container"
	"github.com/tunnel49/loom/internal/container/containertest"
	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/workspace"
)

// copyRepo copies loom's repository, but for .git and the vendor folders, into dst.
func copyRepo(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() && (rel == ".git" || rel == "vendor" || rel == filepath.Join("build", "vendor")) {
			return filepath.SkipDir
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Scenario: Loom's tests in build/ in the agent's container (spec agent-sandbox). The repository is
// copied, build/'s modules are vendored there (the container has no network), and go test runs in
// build/ as the Step implement runs it. Skipped without Podman and gVisor; ci runs it.
func TestBuildTestsPassInAgentContainer(t *testing.T) {
	gid, err := strconv.Atoi(os.Getenv("LOOM_WORKSPACE_GID"))
	runsc := os.Getenv("LOOM_RUNSC")
	if err != nil || runsc == "" {
		if os.Getenv("LOOM_CONTAINER_TESTS") != "" {
			t.Fatal("LOOM_CONTAINER_TESTS is set but LOOM_WORKSPACE_GID or LOOM_RUNSC is not")
		}
		t.Skip("no gVisor set up: LOOM_WORKSPACE_GID and LOOM_RUNSC are not set")
	}
	if _, err := exec.LookPath("podman"); err != nil {
		if os.Getenv("LOOM_CONTAINER_TESTS") != "" {
			t.Fatal("LOOM_CONTAINER_TESTS is set but there is no podman")
		}
		t.Skip("no podman")
	}

	src := t.TempDir()
	copyRepo(t, filepath.Join("..", ".."), src)
	vendor := exec.Command("go", "mod", "vendor")
	vendor.Dir = filepath.Join(src, "build")
	if out, err := vendor.CombinedOutput(); err != nil {
		t.Fatalf("go mod vendor in build/: %v\n%s", err, out)
	}

	// The definition of the Step implement, so that ci notices when a test in build/ needs a file that the agent doesn't get.
	raw, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "implement.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	d, err := definition.Parse(raw)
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
	a := container.Agent{Runtime: runsc, Image: containertest.AgentImage(t), Workspace: ws, WorkspaceGID: gid}

	var out bytes.Buffer
	err = a.Run(&out, &out, "sh", "-c", "cd build && go test -v -timeout 5m ./...")
	log := out.String()
	if err != nil {
		t.Fatalf("go test in build/ in the agent's container: %v\n%s", err, log)
	}
	if strings.Contains(log, "--- SKIP") {
		t.Errorf("a test in build/ skipped itself:\n%s", log)
	}
}
