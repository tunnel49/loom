package act_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/findings"
	"github.com/tunnel49/loom/internal/modelproxy/modelproxytest"
	"github.com/tunnel49/loom/internal/prepare/cargotest"
)

// reviewRust gives the review step in the sandbox rust as loom's main defines it, for a commit of a small Rust crate that
// uses a package of crates.io, has a passing test and a line that only clippy warns about. Cargo is the stand-in of
// cargotest, which hands on the package `vendored`.
func reviewRust(t *testing.T) step {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "review-rust.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cargotest.Install(t, cargotest.Package(), ""); err != nil {
		t.Fatal(err)
	}
	commit := cargotest.Commit()
	commit["crates/app/src/lib.rs"] = "pub fn six() -> i32 {\n    return vendored::three() * 2;\n}\n" // clippy::needless_return
	commit["crates/app/tests/six.rs"] = cargotest.Test
	parent := maps.Clone(commit)
	parent["crates/app/src/lib.rs"] = cargotest.AppLib
	return step{definition: string(d), parent: parent, commit: commit}
}

// Scenario: A reviewer runs Rust's tests and linter (spec agent-sandbox), in the containers for real. The agent runs
// cargo test and cargo clippy in its copy, and the step hands back its findings and nothing else.
func TestAReviewerRunsRustsTestsAndLinter(t *testing.T) {
	s := reviewRust(t)
	j, a := stepInContainers(t, s, onGreetIssue(t), modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "cargo test --workspace 2>&1; cargo clippy --workspace 2>&1"}},
		modelproxytest.ToolCall{Name: "StructuredOutput", Input: map[string]any{"findings": []any{
			map[string]any{"weight": "note", "place": "crates/app/src/lib.rs:2", "problem": "A needless return."}}}}))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 3 {
		t.Fatalf("the model got %d requests, want 3:\n%s", len(got), j.log)
	}
	for _, want := range []string{"test sixes ... ok", "needless_return"} {
		if !strings.Contains(got[1].Text, want) {
			t.Errorf("the agent didn't get %q:\n%s", want, got[1].Text)
		}
	}
	found, err := findings.Parse([]byte(handedBackAs(t, j, "findings.sealed")))
	want := []findings.Finding{{Weight: "note", Place: "crates/app/src/lib.rs:2", Problem: "A needless return."}}
	if err != nil || !slices.Equal(found, want) {
		t.Errorf("findings = %+v, %v; want %+v", found, err, want)
	}
	if got := changed(handedBack(t, j)); len(got) != 0 {
		t.Errorf("the step handed back a patch that changes %q", got)
	}
}
