package act_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/modelproxy/modelproxytest"
	"github.com/tunnel49/loom/internal/prepare/cargotest"
)

// implementRust gives the implement step in the sandbox rust as loom's main defines it, for the commit of a small Rust
// repository, with the files of the repository's root that the sandbox leaves out. Cargo is the stand-in of cargotest, which
// hands on the package `vendored` when needsPackage.
func implementRust(t *testing.T, needsPackage bool) step {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "implement-rust.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	commit := map[string]string{
		".github/workflows/ci.yaml":    "name: ci\n",
		".cargo/config.toml":           "[term]\nquiet = false\n",
		"CLAUDE.md":                    "@FACTORY.md\n",
		"FACTORY.md":                   "Run the tests with `cargo test`.\n",
		"deny.toml":                    "[advisories]\n",
		"release/main.go":              "package main\n",
		"release/version":              "0.1.0\n",
		"rust-toolchain.toml":          "[toolchain]\nchannel = \"stable\"\n",
		"rustfmt.toml":                 "edition = \"2021\"\n",
		"README.md":                    "# app\n",
		"docs/notes.md":                "notes\n",
		"docs/decisions/0001-a/adr.md": "# App\n",
		"tests/app.rs":                 "// tests\n",
		"dialekt/src/lib.rs":           "// dialekt\n",
		"dialekt/spec/README.md":       "# spec\n",
		"openspec/specs/app/spec.md":   "# app\n",
		"scripts/run.sh":               "echo hi\n",
	}
	if needsPackage {
		for name, content := range cargotest.Commit() {
			commit[name] = content
		}
		if _, err := cargotest.Install(t, cargotest.Package(), ""); err != nil {
			t.Fatal(err)
		}
	} else {
		commit["Cargo.toml"], commit["Cargo.lock"] = cargotest.CargoToml, cargotest.OwnLock
		commit["crates/app/Cargo.toml"], commit["crates/app/src/lib.rs"] = cargotest.OwnAppToml, cargotest.OwnAppLib
		if _, err := cargotest.Install(t, nil, ""); err != nil {
			t.Fatal(err)
		}
	}
	return step{definition: string(d), commit: commit}
}

// Scenarios: What the agent finds in a Rust repository, What the agent can change in a Rust repository (spec implement-step).
// The stand-in for Claude Code changes every file it can, so the patch names those.
func TestWhatTheImplementAgentFindsInARustRepository(t *testing.T) {
	s := implementRust(t, true)
	j := runStep(t, s, onGreetIssue(t), nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	var found []string
	for line := range strings.Lines(j.log) {
		if name, ok := strings.CutPrefix(line, "./"); ok {
			found = append(found, strings.TrimSpace(name))
		}
	}
	var want []string
	for name := range s.commit {
		if name != "CLAUDE.md" && name != "deny.toml" && name != "release/main.go" && name != "scripts/run.sh" && name != "docs/decisions/0001-a/adr.md" {
			want = append(want, name)
		}
	}
	for name := range cargotest.Package() {
		want = append(want, "vendor/"+name)
	}
	slices.Sort(want)
	if slices.Sort(found); !slices.Equal(found, want) {
		t.Errorf("the agent found %q, want %q", found, want)
	}
	open := []string{"README.md", "crates/app/Cargo.toml", "crates/app/src/lib.rs", "dialekt/spec/README.md", "docs/notes.md", "release/version", "tests/app.rs"}
	if got := changed(handedBack(t, j)); !slices.Equal(got, open) {
		t.Errorf("the agent could change %q, want %q", got, open)
	}
}

// Case (spec implement-step, "The sandbox rust opens a Rust repository's files"): the step's policy allows a change to a file
// exactly when the agent can make it.
func TestImplementRustPolicy(t *testing.T) {
	s := implementRust(t, true)
	d, err := definition.Parse([]byte(s.definition))
	if err != nil {
		t.Fatal(err)
	}
	for name := range s.commit {
		if d.Allowed(name) != d.Writable(name) {
			t.Errorf("%s: allowed %t, writable %t", name, d.Allowed(name), d.Writable(name))
		}
	}
}

// rustAgent has the agent change crates/app/src/lib.rs, add the test file test with content, and run cargo test, in the
// containers for real, and gives the model's requests with the job.
func rustAgent(t *testing.T, s step, test, content string) (job, []*modelproxytest.Request) {
	t.Helper()
	j, a := stepInContainers(t, s, onGreetIssue(t), modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Edit", Input: map[string]any{
			"file_path": "/workspace/crates/app/src/lib.rs", "old_string": "pub fn", "new_string": "/// A number.\npub fn"}},
		modelproxytest.ToolCall{Name: "Write", Input: map[string]any{"file_path": "/workspace/" + test, "content": content}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "cargo test --workspace 2>&1"}},
	))
	return j, a.Requests()
}

// Scenario: The agent changes a Rust repository (spec implement-step), in the containers for real.
func TestImplementARustRepository(t *testing.T) {
	j, got := rustAgent(t, implementRust(t, true), "crates/app/tests/six.rs", cargotest.Test)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if len(got) != 4 || !strings.Contains(got[3].Text, "test sixes ... ok") {
		t.Errorf("the agent didn't get the passing test (%d requests):\n%s", len(got), j.log)
	}
	if got, want := changed(handedBack(t, j)), []string{"crates/app/src/lib.rs", "crates/app/tests/six.rs"}; !slices.Equal(got, want) {
		t.Errorf("the patch changes %q, want %q", got, want)
	}
}

// Scenario: The agent changes a Rust repository without packages (spec implement-step), in the containers for real.
func TestImplementARustRepositoryWithoutPackages(t *testing.T) {
	j, got := rustAgent(t, implementRust(t, false), "crates/app/tests/two.rs", cargotest.OwnTest)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if len(got) != 4 || !strings.Contains(got[3].Text, "test twos ... ok") {
		t.Errorf("the agent didn't get the passing test (%d requests):\n%s", len(got), j.log)
	}
	if got, want := changed(handedBack(t, j)), []string{"crates/app/src/lib.rs", "crates/app/tests/two.rs"}; !slices.Equal(got, want) {
		t.Errorf("the patch changes %q, want %q", got, want)
	}
}
