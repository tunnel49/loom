package result_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/result"
	"github.com/tunnel49/loom/internal/workspace"
)

// stepsWithScripts are the steps whose agent finds the setup scripts: implement, and fix, which opens the same.
var stepsWithScripts = []string{"implement", "fix"}

func loomDefinition(t *testing.T, step string) definition.Definition {
	t.Helper()
	data, err := os.ReadFile("../../config/sandbox/" + step + ".yaml")
	if err != nil {
		t.Fatal(err)
	}
	d, err := definition.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// Scenario: The agent finds the setup scripts (spec implement-step), with the definitions of implement and fix.
// Scenario: What the agent finds (spec implement-step) still holds for a repository without scripts/: a scripts/
// folder deeper in the tree stays closed.
func TestAgentFindsTheSetupScripts(t *testing.T) {
	for _, step := range stepsWithScripts {
		t.Run(step, func(t *testing.T) {
			src := t.TempDir()
			write(t, src, map[string]string{
				"scripts/repo-setup.sh": "#!/bin/sh\n", "scripts/lib/plan.sh": "plan\n",
				"deploy/scripts/x.sh": "x\n", "docs/scripts/y.md": "y\n", "tests/run.sh": "t\n",
			})
			if err := os.Chmod(filepath.Join(src, "scripts/repo-setup.sh"), 0o755); err != nil {
				t.Fatal(err)
			}
			dst := t.TempDir()
			if err := workspace.Build(src, dst, loomDefinition(t, step)); err != nil {
				t.Fatal(err)
			}
			for name, exec := range map[string]bool{"scripts/repo-setup.sh": true, "scripts/lib/plan.sh": false} {
				info, err := os.Stat(filepath.Join(dst, name))
				if err != nil {
					t.Fatalf("the agent doesn't find %s: %v", name, err)
				}
				if got := info.Mode()&0o111 != 0; got != exec {
					t.Errorf("%s executable = %t, want %t", name, got, exec)
				}
				if info.Mode()&0o222 != 0 && info.Mode()&0o020 != 0 {
					t.Errorf("%s is writable by the group: %v", name, info.Mode())
				}
			}
			for _, name := range []string{"deploy/scripts/x.sh", "docs/scripts/y.md"} {
				if _, err := os.Stat(filepath.Join(dst, name)); err == nil {
					t.Errorf("the agent finds %s, a scripts/ folder elsewhere", name)
				}
			}
		})
	}
}

// Scenario: The agent changes a setup script (spec implement-step), with both definitions: neither the existing
// script nor a new one is writable or allowed, so the refusal of the sandbox and of finalize holds for both.
func TestAgentCannotChangeTheSetupScripts(t *testing.T) {
	for _, step := range stepsWithScripts {
		d := loomDefinition(t, step)
		for _, f := range []string{"scripts/repo-setup.sh", "scripts/new.sh", "scripts/lib/plan.sh"} {
			if !d.Readable(f) || d.Writable(f) || d.Allowed(f) {
				t.Errorf("%s, %s: readable %t, writable %t, allowed %t, want true, false, false", step, f, d.Readable(f), d.Writable(f), d.Allowed(f))
			}
		}
	}
}

// Scenario: A patch that changes a setup script (spec implement-step), with both definitions: the check fails the
// patch and names the script, not the file under internal/.
func TestPatchChangesASetupScript(t *testing.T) {
	files := map[string]string{"scripts/repo-setup.sh": "a\n", "internal/run/run.go": "package run\n"}
	p := agentPatch(t, files, func(ws string) {
		write(t, ws, map[string]string{"scripts/repo-setup.sh": "b\n", "internal/run/run.go": "package run // x\n"})
	})
	for _, step := range stepsWithScripts {
		r, err := result.Check(loomDefinition(t, step), commit(t, files), p)
		if err != nil {
			t.Fatal(err)
		}
		if r.Passed() || !slices.Equal(r.Outside, []string{"scripts/repo-setup.sh"}) {
			t.Errorf("%s: passed %t, outside %q, want a failure naming only scripts/repo-setup.sh", step, r.Passed(), r.Outside)
		}
	}
}

// Scenario: What the agent can change (spec implement-step) still holds, and The two definitions (spec fix-step):
// scripts/ is open for reading in both, and in no other way.
func TestScriptsOpenForReadingInBothDefinitions(t *testing.T) {
	for _, step := range stepsWithScripts {
		if !slices.Contains(loomDefinition(t, step).Permissions.Readable, "/scripts/") {
			t.Errorf("%s doesn't list /scripts/ as readable", step)
		}
	}
}
