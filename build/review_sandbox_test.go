package build_test

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"go.temporal.io/sdk/testsuite"

	"github.com/tunnel49/loom/build"
)

// withRust is a directory of definitions with the reviewers review and review-two, each with a definition for the sandbox rust.
func withRust(t *testing.T) string {
	t.Helper()
	dir := reviewersOf(t, []string{"review", "review-two", "review-rust", "review-two-rust"}, "implement", "implement-rust", "fix", "fix-rust")
	return dir
}

// runSandboxed has the flow run for c with the settings of goAndRust and the definitions of f.
func runSandboxed(t *testing.T, flow build.Flow, f *fakeGitHub, c build.Change) (build.Built, error) {
	t.Helper()
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	env := new(testsuite.WorkflowTestSuite).NewTestWorkflowEnvironment()
	a := activities(server)
	a.Config = configWith(t, goAndRust)
	a.Definitions = f.definitions
	a.Register(env)
	env.ExecuteWorkflow(flow, c)
	if err := env.GetWorkflowError(); err != nil {
		return build.Built{}, err
	}
	var built build.Built
	if err := env.GetWorkflowResult(&built); err != nil {
		t.Fatal(err)
	}
	return built, nil
}

// reviewSandboxes gives the sandbox input of each start of a reviewer, "-" for none.
func reviewSandboxes(f *fakeGitHub) map[string][]string {
	got := map[string][]string{}
	for _, s := range f.starts {
		if s["step"] == "review" || s["step"] == "review-two" {
			sandbox, ok := s["sandbox"]
			if !ok {
				sandbox = "-"
			}
			got[s["step"]] = append(got[s["step"]], sandbox)
		}
	}
	return got
}

func wantReviews(t *testing.T, f *fakeGitHub, sandbox string) {
	t.Helper()
	want := map[string][]string{"review": {sandbox}, "review-two": {sandbox}}
	if got := reviewSandboxes(f); !reflect.DeepEqual(got, want) {
		t.Errorf("the reviews were started in %v, want %v", got, want)
	}
}

// Scenario: Reviews of a build in Rust (spec change-build).
func TestReviewsOfABuildInRust(t *testing.T) {
	f := &fakeGitHub{definitions: withRust(t), endsAfter: 1, issueBody: "## What\n\nx\n"}
	got, err := runSandboxed(t, build.BuildChange, f, buildOf("rust"))
	if err != nil {
		t.Fatal(err)
	}
	wantReviews(t, f, "rust")
	var names []string
	for _, r := range got.Reviews {
		names = append(names, r.Name)
	}
	if !slices.Equal(names, []string{"review", "review-two"}) || len(f.starts) != 3 {
		t.Errorf("reviews %v after starts %v, want review and review-two only", names, f.starts)
	}
	for _, s := range f.starts[1:] {
		if s["commit"] != "c0ff33" {
			t.Errorf("a review was started with %v", s)
		}
	}
}

// Scenario: Reviews of a build in Rust (spec change-build): by what the issue says.
func TestReviewsOfATaskAboutRust(t *testing.T) {
	f := &fakeGitHub{definitions: withRust(t), endsAfter: 1, issueBody: "## Code\n\nrust\n"}
	if _, err := runSandboxed(t, build.BuildChange, f, buildOf("")); err != nil {
		t.Fatal(err)
	}
	wantReviews(t, f, "rust")
}

// Scenario: Reviews of a fix in Rust (spec change-build).
func TestReviewsOfAFixInRust(t *testing.T) {
	f := &fakeGitHub{definitions: withRust(t), issueBody: "## Code\n\nrust\n", pulls: []map[string]any{
		pull("tunnel49/loom-e2e", 8, "tunnel49-loom-finalize[bot]", "main", "implement/41-a-title", "tunnel49/loom-e2e", "c0ff33")}}
	if _, err := runSandboxed(t, build.FixPullRequest, f, build.Change{Repository: "loom-e2e", Issue: 41}); err != nil {
		t.Fatal(err)
	}
	if got := sandboxesOf(f); got["fix"] != "rust" {
		t.Errorf("fix was started in %v", got)
	}
	wantReviews(t, f, "rust")
}

// Scenario: Reviews of a build in Go (spec change-build).
func TestReviewsOfABuildInGo(t *testing.T) {
	f := &fakeGitHub{definitions: withRust(t), endsAfter: 1, issueBody: "## Code\n\nrust\n"}
	if _, err := runSandboxed(t, build.BuildChange, f, buildOf("go")); err != nil {
		t.Fatal(err)
	}
	if got := sandboxesOf(f); got["implement"] != "-" {
		t.Errorf("implement was started in %v", got)
	}
	wantReviews(t, f, "-")
}

// Scenario: Reviews of one commit (spec change-build).
func TestReviewsOfOneCommit(t *testing.T) {
	f := &fakeGitHub{definitions: withRust(t), issueBody: "## Code\n\nrust\n"}
	// A name that was asked for doesn't count for the flow review.
	if _, err := runSandboxed(t, build.ReviewCommit, f, build.Change{Repository: "loom-e2e", Issue: 41, Commit: "c0ff33", Workflow: "go"}); err != nil {
		t.Fatal(err)
	}
	wantReviews(t, f, "rust")
	if len(f.starts) != 2 {
		t.Errorf("started %v", f.starts)
	}
}

// Scenario: Reviews of one commit (spec change-build): an issue that says nothing is Go, which has no sandbox.
func TestReviewsOfOneCommitOfATaskWithNoKind(t *testing.T) {
	f := &fakeGitHub{definitions: withRust(t), issueBody: "## What\n\nx\n"}
	if _, err := runSandboxed(t, build.ReviewCommit, f, build.Change{Repository: "loom-e2e", Issue: 41, Commit: "c0ff33"}); err != nil {
		t.Fatal(err)
	}
	wantReviews(t, f, "-")
}

// Scenario: Loom's own reviewers (spec change-build).
func TestLoomsOwnReviewers(t *testing.T) {
	a := &build.Activities{Definitions: "../config/sandbox", Config: "../config"}
	got, err := a.Reviewers(t.Context())
	if want := []string{"review", "review-general", "review-with-history"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}
}

// Scenario: Loom's own reviewers (spec change-build): a definition for a sandbox is no reviewer, a step beside review is.
func TestADefinitionForASandboxIsNoReviewer(t *testing.T) {
	dir := withRust(t)
	if err := os.WriteFile(filepath.Join(dir, "review-general.yaml"), []byte("instructions: x\nresult: findings\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := &build.Activities{Definitions: dir, Config: configWith(t, goAndRust)}
	got, err := a.Reviewers(t.Context())
	if want := []string{"review", "review-general", "review-two"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}
}

// Scenario: Reviews of one commit (spec change-build): an issue whose kind no workflow takes starts no review.
func TestNoReviewsOfOneCommitOfAKindNoWorkflowTakes(t *testing.T) {
	f := &fakeGitHub{definitions: withRust(t), issueBody: "## Code\n\ncobol\n"}
	_, err := runSandboxed(t, build.ReviewCommit, f, build.Change{Repository: "loom-e2e", Issue: 41, Commit: "c0ff33"})
	failsWith(t, err, "cobol")
	if len(f.starts) != 0 {
		t.Errorf("started %v", f.starts)
	}
}
