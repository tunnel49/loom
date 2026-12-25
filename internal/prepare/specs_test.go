package prepare_test

import (
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
	"github.com/tunnel49/loom/internal/workspace"
)

// implementing runs the prepare job for the step implement, with its definition in config/sandbox, on a commit
// and an issue (none when issue is nil), and gives the definition it hands on and the files that the agent's
// workspace holds, built from it, under openspec/changes/ and openspec/specs/, and FACTORY.md.
func implementing(t *testing.T, commit map[string]string, issue *githubtest.Issue) (definition.Definition, []string, string) {
	t.Helper()
	return stepping(t, "implement", commit, issue)
}

// stepping is implementing for any step, with its definition in config/sandbox.
func stepping(t *testing.T, step string, commit map[string]string, issue *githubtest.Issue) (definition.Definition, []string, string) {
	t.Helper()
	def, err := os.ReadFile("../../config/sandbox/" + step + ".yaml")
	if err != nil {
		t.Fatal(err)
	}
	kms := envelopetest.CloudKMS(t, "", 0)
	env := map[string]string{"STEP": step}
	if issue != nil {
		maps.Copy(env, map[string]string{"REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom",
			"GH_TOKEN": githubtest.Token, "GITHUB_API_URL": githubtest.GitHub(t, *issue, map[string]string{"ada": "admin"})})
	}
	j := runOn(t, kms, string(def), commit, env)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	d, err := definition.Parse(open(t, kms, j, "definition.yaml.sealed"))
	if err != nil {
		t.Fatal(err)
	}
	src, dst := tree(t, commit), t.TempDir()
	if err := workspace.Build(src, dst, d); err != nil {
		t.Fatal(err)
	}
	var found []string
	err = filepath.WalkDir(dst, func(p string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() {
			rel, _ := filepath.Rel(dst, p)
			found = append(found, filepath.ToSlash(rel))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(found)
	return d, found, dst
}

// under gives the files that start with prefix.
func under(files []string, prefix string) []string {
	return slices.DeleteFunc(slices.Clone(files), func(f string) bool { return !strings.HasPrefix(f, prefix) })
}

// Scenario: The specs of the change to build (spec agent-sandbox).
// Scenario: What the agent finds of its change (spec implement-step), with the step's definition from config/sandbox/implement.yaml.
func TestAgentFindsItsChangesSpecs(t *testing.T) {
	commit := maps.Clone(countWords)
	commit["FACTORY.md"] = "Factory.\n"
	commit["openspec/specs/old/spec.md"] = "An old spec.\n"
	issue := naming("count-words")
	_, found, dst := implementing(t, commit, &issue)
	want := []string{"openspec/changes/count-words/specs/lines/spec.md", "openspec/changes/count-words/specs/words/spec.md",
		"openspec/changes/count-words/tasks.md"}
	if got := under(found, "openspec/changes/"); !slices.Equal(got, want) {
		t.Errorf("under openspec/changes/ the agent finds %v, want %v", got, want)
	}
	if !slices.Contains(found, "openspec/specs/old/spec.md") || !slices.Contains(found, "FACTORY.md") {
		t.Errorf("the agent finds %v, want also the specs and FACTORY.md", found)
	}
	for _, f := range want {
		got, err := os.ReadFile(filepath.Join(dst, filepath.FromSlash(f)))
		if err != nil || string(got) != commit[f] {
			t.Errorf("%s in the workspace = %q, %v; want %q", f, got, err, commit[f])
		}
	}
}

// Scenario: The agent changes its change's specs (spec agent-sandbox): the definition makes neither writable,
// and its policy allows neither.
func TestAgentChangesItsChangesSpecs(t *testing.T) {
	issue := naming("count-words")
	d, _, _ := implementing(t, countWords, &issue)
	spec := "openspec/changes/count-words/specs/words/spec.md"
	beside := "openspec/changes/count-words/specs/words/extra.md"
	if !d.Readable(spec) {
		t.Errorf("%s is not readable", spec)
	}
	for _, f := range []string{spec, beside} {
		if d.Writable(f) || d.Allowed(f) {
			t.Errorf("%s is writable (%v) or allowed (%v)", f, d.Writable(f), d.Allowed(f))
		}
	}
}

// Scenario: No change to find (spec agent-sandbox).
// Scenario: What the agent finds (spec implement-step) still holds: for an issue that names no change.
func TestAgentFindsNoChange(t *testing.T) {
	commit := maps.Clone(countWords)
	commit["CLAUDE.md"] = "Notes.\n"
	commit["docs/decisions/1.md"] = "A decision.\n"
	commit["docs/page.md"] = "A page.\n"
	commit["FACTORY.md"] = "Factory.\n"
	commit["go.mod"] = "module m\n"
	for name, issue := range map[string]*githubtest.Issue{
		"an issue naming none": {Title: "Count", Author: "ada", Body: "Count the words."},
		"no issue":             nil,
	} {
		t.Run(name, func(t *testing.T) {
			_, found, _ := implementing(t, commit, issue)
			if got := under(found, "openspec/changes/"); len(got) > 0 {
				t.Errorf("the agent finds %v under openspec/changes/", got)
			}
			for _, f := range []string{"CLAUDE.md", "docs/decisions/1.md"} {
				if slices.Contains(found, f) {
					t.Errorf("the agent finds %s", f)
				}
			}
			for _, f := range []string{"FACTORY.md", "go.mod", "docs/page.md"} {
				if !slices.Contains(found, f) {
					t.Errorf("the agent finds only %v, not %s", found, f)
				}
			}
		})
	}
}

// Scenario: What the agent finds of its change (spec implement-step): its task list is there to change, and
// nothing else of the change is.
func TestAgentFindsAndChangesItsTaskList(t *testing.T) {
	issue := naming("count-words")
	d, found, dst := implementing(t, countWords, &issue)
	const tasks = "openspec/changes/count-words/tasks.md"
	if !slices.Contains(found, tasks) {
		t.Fatalf("the agent finds %v, not %s", found, tasks)
	}
	if got, err := os.ReadFile(filepath.Join(dst, tasks)); err != nil || string(got) != countWords[tasks] {
		t.Errorf("%s in the workspace = %q, %v", tasks, got, err)
	}
	if !d.Writable(tasks) || !d.Allowed(tasks) {
		t.Errorf("%s is writable (%v) or allowed (%v), want both", tasks, d.Writable(tasks), d.Allowed(tasks))
	}
	for _, f := range []string{"openspec/changes/count-words/proposal.md", "openspec/changes/count-words/design.md",
		"openspec/changes/other/tasks.md", "openspec/changes/count-words/specs/words/spec.md"} {
		if d.Writable(f) {
			t.Errorf("%s is writable", f)
		}
	}
	for _, f := range []string{"openspec/changes/count-words/proposal.md", "openspec/changes/count-words/design.md", "openspec/changes/other/proposal.md"} {
		if slices.Contains(found, f) {
			t.Errorf("the agent finds %s", f)
		}
	}
}

// Scenario: Case: a step whose policy doesn't allow the task list, such as trial, doesn't open it for change
// (spec implement-step).
func TestStepWithoutPolicyForTaskListDoesNotOpenIt(t *testing.T) {
	issue := naming("count-words")
	d, _, _ := stepping(t, "trial", countWords, &issue)
	if d.Writable("openspec/changes/count-words/tasks.md") {
		t.Error("the task list is writable")
	}
	if d.Allowed("openspec/changes/count-words/tasks.md") {
		t.Error("the task list is allowed")
	}
}
