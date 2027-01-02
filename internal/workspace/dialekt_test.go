package workspace_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/workspace"
)

// Scenario: The agent edits the specifications (spec approved-change).
// Scenario: The agent writes about an area (spec approved-change).
// Scenario: The agent changes a file in dialekt/ (spec implement-step).
// Scenario: What the agent can change in a Rust repository, What the agent finds in a Rust repository (spec implement-step), with
// a file in dialekt/spec/: for the Steps implement and fix, in a sandbox and in none, the agent finds all of dialekt/, changes
// and adds a README.md there, and neither changes, adds nor may have changed any other file there.
func TestAgentAndTheSpecifications(t *testing.T) {
	src := map[string]string{
		"dialekt/spec/count.feature": "Scenario: a\n", "dialekt/dsl/count.yaml": "count: 1\n", "dialekt/spec/README.md": "Counting.\n",
		"dialekt/spec/rooms/rooms.feature": "Scenario: rooms\n", "crates/run/src/lib.rs": "//\n", "internal/run.go": "package run\n",
	}
	for _, name := range []string{"implement", "fix", "implement-rust", "fix-rust"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", name+".yaml"))
			if err != nil {
				t.Fatal(err)
			}
			d, err := definition.Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			from, to := t.TempDir(), t.TempDir()
			for p, content := range src {
				if err := os.MkdirAll(filepath.Join(from, filepath.Dir(p)), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(from, p), []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := workspace.Build(from, to, d); err != nil {
				t.Fatal(err)
			}
			for _, p := range []string{"dialekt/spec/count.feature", "dialekt/dsl/count.yaml", "dialekt/spec/README.md", "dialekt/spec/rooms/rooms.feature"} {
				got, err := os.ReadFile(filepath.Join(to, p))
				if err != nil || string(got) != src[p] {
					t.Errorf("the agent finds %s as %q, %v; want it as the commit has it", p, got, err)
				}
				isREADME := filepath.Base(p) == "README.md"
				if d.Writable(p) != isREADME || d.Allowed(p) != isREADME {
					t.Errorf("%s: writable %t, allowed %t, want both %t", p, d.Writable(p), d.Allowed(p), isREADME)
				}
				if info, err := os.Stat(filepath.Join(to, p)); err == nil && (info.Mode()&0o020 != 0) != isREADME {
					t.Errorf("%s has mode %v", p, info.Mode())
				}
			}
			for _, p := range []string{"dialekt/spec/rooms/README.md", "dialekt/README.md", "dialekt/a/b/c/README.md"} {
				if !d.Writable(p) || !d.Allowed(p) {
					t.Errorf("%s: writable %t, allowed %t, want an added README.md to be both", p, d.Writable(p), d.Allowed(p))
				}
			}
			for _, p := range []string{"dialekt/new.feature", "dialekt/dsl/rooms.yaml", "dialekt/spec/rooms/new.feature", "dialekt/README.md.bak"} {
				if d.Writable(p) || d.Allowed(p) {
					t.Errorf("%s: writable %t, allowed %t, want neither", p, d.Writable(p), d.Allowed(p))
				}
			}
			// The folder with a README is sticky: the agent can't delete the README that the commit has, or any file beside it.
			info, err := os.Stat(filepath.Join(to, "dialekt", "spec"))
			if err != nil || info.Mode()&os.ModeSticky == 0 {
				t.Errorf("dialekt/spec has mode %v, %v; want it sticky, so that nothing in it is deleted", info.Mode(), err)
			}
			if info, err := os.Stat(filepath.Join(to, "dialekt", "dsl")); err != nil || info.Mode()&0o022 != 0 {
				t.Errorf("dialekt/dsl has mode %v, %v; want it closed", info.Mode(), err)
			}
		})
	}
}
