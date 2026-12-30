package containertest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/container/containertest"
)

// fakePodman puts a podman on the PATH that runs script, with its arguments in $@.
func fakePodman(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "podman"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

const writeIID = `while [ $# -gt 0 ]; do if [ "$1" = --iidfile ]; then echo " sha256:abc " > "$2"; fi; shift; done`

func TestBuildAgentImageGivesTheID(t *testing.T) {
	fakePodman(t, writeIID)
	id, _, err := containertest.BuildAgentImage("--build-arg", "X=1")
	if err != nil || id != "sha256:abc" {
		t.Fatalf("got %q, %v", id, err)
	}
}

func TestBuildAgentImageFailingBuild(t *testing.T) {
	fakePodman(t, "echo boom; exit 3")
	id, out, err := containertest.BuildAgentImage()
	if err == nil || id != "" || !strings.Contains(out, "boom") {
		t.Fatalf("got %q, %q, %v", id, out, err)
	}
}

func TestBuildAgentImageWithoutIIDFile(t *testing.T) {
	fakePodman(t, "exit 0")
	id, _, err := containertest.BuildAgentImage()
	if err == nil || id != "" {
		t.Fatalf("got %q, %v", id, err)
	}
}

func TestBuildAgentImageWithoutTempFolder(t *testing.T) {
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	if _, _, err := containertest.BuildAgentImage(); err == nil {
		t.Fatal("no error")
	}
}

type recorder struct {
	testing.TB
	failed string
}

func (r *recorder) Helper() {}
func (r *recorder) Fatalf(format string, args ...any) {
	r.failed = format
}

func TestAgentImage(t *testing.T) {
	fakePodman(t, writeIID)
	if id := containertest.AgentImage(t); id != "sha256:abc" {
		t.Fatalf("got %q", id)
	}
	fakePodman(t, "exit 1")
	r := &recorder{TB: t}
	containertest.AgentImage(r)
	if r.failed == "" {
		t.Fatal("a failing build did not fail the test")
	}
}

func TestRustImage(t *testing.T) {
	fakePodman(t, `echo "$@" > "$(dirname "$0")/args"; `+writeIID)
	if id := containertest.RustImage(t); id != "sha256:abc" {
		t.Fatalf("got %q", id)
	}
	fakePodman(t, "exit 1")
	r := &recorder{TB: t}
	containertest.RustImage(r)
	if r.failed == "" {
		t.Fatal("a failing build did not fail the test")
	}
}
