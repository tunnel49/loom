// Command directfs measures the sandbox's containers with gVisor's DirectFS off (the default,
// ADR 0015) and on (loom#318). Temporary: it is removed before the pull request is merged.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/tunnel49/loom/internal/container"
	"github.com/tunnel49/loom/internal/runtests"
)

const (
	alpine = "docker.io/library/alpine@sha256:bc21487101ae47172509130ee1092cc273a831968d64b617776d1f69c81e42ab"
	golang = "docker.io/library/golang@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a"
	// The agent's file-heavy work: unpack Go's source tree (about 15,000 files) into the
	// workspace, read every file, search it, remove it.
	agentScript = `set -e; mkdir w; tar -xf src.tar -C w; find w -type f -exec cat {} + >/dev/null; grep -r loom-no-match w || true; rm -rf w`
	// The tests: loom's own build, vet and test binaries, with an empty build cache. No test runs:
	// the container has no loopback, which loom's tests with an HTTP server need.
	testsScript = `GOTOOLCHAIN=local GOFLAGS=-mod=vendor go test -count=1 -run '^$' ./... >/tmp/out 2>&1 || { cat /tmp/out; exit 1; }`
)

func main() {
	runs, _ := strconv.Atoi(os.Getenv("RUNS"))
	if runs == 0 {
		runs = 7
	}
	runsc := os.Getenv("LOOM_RUNSC")
	gid, err := strconv.Atoi(os.Getenv("LOOM_WORKSPACE_GID"))
	check(err)

	// The agent's workspace, in the workspace group, with Go's source as a tar file in it.
	ws := must(os.MkdirTemp("", "ws-"))
	check(os.Chmod(ws, 0o755))
	ws = filepath.Join(ws, "workspace")
	check(os.Mkdir(ws, 0o775))
	check(os.Chown(ws, -1, gid))
	check(os.Chmod(ws, 0o775|os.ModeSetgid))
	goroot := strings.TrimSpace(string(must(exec.Command("go", "env", "GOROOT").Output())))
	sh("tar", "-cf", filepath.Join(ws, "src.tar"), "-C", goroot, "src")
	check(os.Chmod(filepath.Join(ws, "src.tar"), 0o644))
	agent := container.Agent{Runtime: runsc, Image: alpine, Workspace: ws, WorkspaceGID: gid}
	check(agent.Pull(os.Stderr))

	// The tests' view: loom's checkout with its one dependency vendored (the container has no
	// network).
	view := filepath.Join(must(os.MkdirTemp("", "view-")), "view")
	sh("cp", "-a", ".", view)
	cmd := exec.Command("go", "mod", "vendor")
	cmd.Dir = view
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	check(cmd.Run())
	sh("chmod", "-R", "a+rX", filepath.Dir(view))
	tests := runtests.Trigger{Runtime: runsc, Image: golang, Command: []string{"sh", "-c", testsScript}}
	check(tests.Pull(os.Stderr))

	workloads := []struct {
		name string
		args []string
	}{
		{"agent (unpack, read, search, remove Go's source in /workspace)", agent.Args("sh", "-c", agentScript)},
		{"tests (loom's go test ./... built and vetted, none run, empty build cache)", tests.Args(view)},
	}
	for _, w := range workloads {
		times := map[string][]float64{}
		// One untimed run each first, then the two settings in turn so drift hits both alike.
		for i := 0; i <= runs; i++ {
			for _, mode := range []string{"off", "on"} {
				args := withDirectFS(w.args, mode)
				d := timed(args)
				fmt.Fprintf(os.Stderr, "%s directfs=%s run %d: %.2f s\n", w.name, mode, i, d)
				if i > 0 {
					times[mode] = append(times[mode], d)
				}
			}
		}
		fmt.Printf("\n%s, %d runs each\n", w.name, runs)
		for _, mode := range []string{"off", "on"} {
			t := times[mode]
			sort.Float64s(t)
			fmt.Printf("  directfs %-3s median %6.2f s  min %6.2f  max %6.2f  all %v\n", mode, t[len(t)/2], t[0], t[len(t)-1], fmtAll(times[mode]))
		}
		fmt.Printf("  off / on (medians): %.2f\n", median(times["off"])/median(times["on"]))
	}
}

func withDirectFS(args []string, mode string) []string {
	out := append([]string(nil), args...)
	n := 0
	for i, a := range out {
		if a == "directfs=false" {
			out[i] = "directfs=" + map[string]string{"off": "false", "on": "true"}[mode]
			n++
		}
	}
	if n != 1 {
		panic("directfs flag not found exactly once")
	}
	return out
}

func timed(args []string) float64 {
	var out bytes.Buffer
	cmd := exec.Command("podman", args...)
	cmd.Stdout, cmd.Stderr = &out, &out
	start := time.Now()
	err := cmd.Run()
	d := time.Since(start).Seconds()
	if err != nil {
		fmt.Fprintf(os.Stderr, "podman %s: %v\n%s", strings.Join(args, " "), err, out.String())
		os.Exit(1)
	}
	return d
}

func median(t []float64) float64 {
	s := append([]float64(nil), t...)
	sort.Float64s(s)
	return s[len(s)/2]
}

func fmtAll(t []float64) string {
	var parts []string
	for _, d := range t {
		parts = append(parts, fmt.Sprintf("%.2f", d))
	}
	return strings.Join(parts, " ")
}

func sh(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	check(cmd.Run())
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func must[T any](v T, err error) T {
	check(err)
	return v
}
