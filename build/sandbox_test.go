package build_test

import (
	"maps"
	"testing"
)

// Scenario: A Task that names a sandbox (spec change-build). The name is read with and without backticks.
func TestATaskThatNamesASandbox(t *testing.T) {
	for name, body := range map[string]string{
		"plain":     "## Change\n\n`count-words`\n\n## Sandbox\n\nrust\n",
		"backticks": "## Sandbox\n\n  `rust`  \n\n## Change\n\n`count-words`\n",
	} {
		t.Run(name, func(t *testing.T) {
			f := &fakeGitHub{sandboxBody: body}
			if _, err := run(t, f); err != nil {
				t.Fatal(err)
			}
			want := map[string]string{"step": "implement", "repository": "loom-e2e", "issue": "41", "sandbox": "rust"}
			if got := f.startsOf("implement"); len(got) != 1 || !maps.Equal(got[0], want) {
				t.Errorf("implement was started with %v, want once %v", got, want)
			}
			if got := f.startsOf("review"); len(got) != 1 || got[0]["sandbox"] != "" {
				t.Errorf("the review was started with %v, want none of the sandbox", got)
			}
		})
	}
}

// Scenario: A Task that names no sandbox (spec change-build).
func TestATaskThatNamesNoSandbox(t *testing.T) {
	f := &fakeGitHub{sandboxBody: "## Change\n\n`count-words`\n"}
	if _, err := run(t, f); err != nil {
		t.Fatal(err)
	}
	startedOnce(t, f) // the same inputs as before, with no sandbox among them
}

// Scenario: A fix for a Task that names a sandbox (spec change-build).
func TestAFixForATaskThatNamesASandbox(t *testing.T) {
	f := &fakeGitHub{sandboxBody: "## Sandbox\n\n`rust`\n", pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	if _, err := runFix(t, f); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"step": "fix", "repository": "loom-e2e", "issue": "7", "commit": "c0ff33", "sandbox": "rust"}
	if got := f.startsOf("fix"); len(got) != 1 || !maps.Equal(got[0], want) {
		t.Errorf("fix was started with %v, want once %v", got, want)
	}
	if got := f.startsOf("review"); len(got) != 1 || got[0]["sandbox"] != "" {
		t.Errorf("the review was started with %v, want none of the sandbox", got)
	}
}

// Scenario: An issue that can't be read (spec change-build).
func TestAnIssueThatCantBeRead(t *testing.T) {
	f := &fakeGitHub{sandboxRefuse: "Resource not accessible by integration"}
	_, err := run(t, f)
	failsWith(t, err, "Resource not accessible by integration")
	if len(f.starts) != 0 {
		t.Errorf("started %v, want no step", f.starts)
	}
	g := &fakeGitHub{sandboxRefuse: "Resource not accessible by integration", pulls: []map[string]any{factoryPull(8, "c0ff33")}}
	_, err = runFix(t, g)
	failsWith(t, err, "Resource not accessible by integration")
	if len(g.starts) != 0 {
		t.Errorf("started %v, want no fix", g.starts)
	}
}

// A name that isn't one of a sandbox fails the flow before a step is started.
func TestASandboxNamedAsAPath(t *testing.T) {
	f := &fakeGitHub{sandboxBody: "## Sandbox\n\n../x\n"}
	_, err := run(t, f)
	failsWith(t, err, "is not the name of a sandbox")
	if len(f.starts) != 0 {
		t.Errorf("started %v, want no step", f.starts)
	}
}
