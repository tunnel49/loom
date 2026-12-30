package signedbuilds_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/signedbuilds"
)

const loom = "../.."

// withList gives a checkout of loom that has list as its list, and none when it is empty.
func withList(t *testing.T, list string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "config"), 0o755); err != nil {
		t.Fatal(err)
	}
	if list != "" {
		if err := os.WriteFile(filepath.Join(dir, "config", "unsigned-repositories.yaml"), []byte(list), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// decide runs the command for work, a Step or a Flow, and gives its outputs, what it printed and its exit code.
func decide(t *testing.T, loom, work, repository string) (outputs, printed string, code int) {
	t.Helper()
	file := filepath.Join(t.TempDir(), "outputs")
	env := map[string]string{"WORK": work, "REPOSITORY": repository, "GITHUB_OUTPUT": file}
	var out bytes.Buffer
	code = signedbuilds.Main(loom, func(k string) string { return env[k] }, &out)
	data, err := os.ReadFile(file)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(data), out.String(), code
}

// Scenario: The list as it begins (spec signed-builds).
func TestTheListAsItBegins(t *testing.T) {
	for _, name := range []string{"loom", "loom-e2e", "loom-template", "starling", "tackler", "temple", "weave"} {
		if got, printed, code := decide(t, loom, "build", name); got != "needed=false\n" || code != 0 {
			t.Errorf("%s: %q, exit code %d, %s", name, got, code, printed)
		}
	}
	if got, printed, code := decide(t, loom, "build", "dialekt"); got != "needed=true\n" || code != 0 {
		t.Errorf("dialekt: %q, exit code %d, %s", got, code, printed)
	}
}

// Scenario: A repository that nobody put on the list (spec signed-builds).
func TestARepositoryThatIsNotOnTheList(t *testing.T) {
	for _, name := range []string{"new", "Loom-e2e", "loom-e2e ", "loom_e2e", ""} {
		if got, _, code := decide(t, withList(t, "repositories: [loom-e2e]\n"), "implement", name); got != "needed=true\n" || code != 0 {
			t.Errorf("%q: %q, exit code %d, want a signature", name, got, code)
		}
	}
	if got, _, _ := decide(t, withList(t, "repositories: []\n"), "implement", "loom"); got != "needed=true\n" {
		t.Errorf("an empty list: %q, want a signature", got)
	}
}

// Scenario: The list can't be read (spec signed-builds).
func TestTheListCannotBeRead(t *testing.T) {
	for _, list := range []string{"", "repositories: [loom-e2e", "{}", "repositories:", "repositories: loom-e2e", "repositories: {loom-e2e: true}",
		"repositories: [loom-e2e]\nothers: []\n", "repositories: [loom-e2e, 1]", "repositories: [loom-e2e, [loom]]", "repositories: [loom-e2e, tunnel49/loom]",
		"- loom-e2e"} {
		for _, work := range []string{"build", "task", "implement"} {
			got, printed, code := decide(t, withList(t, list), work, "loom-e2e")
			if got != "" || code != 1 || !strings.HasPrefix(printed, "::error::") || !strings.Contains(printed, "config/unsigned-repositories.yaml") {
				t.Errorf("%q, %s: %q, exit code %d, %s; want a failure that names the file", list, work, got, code, printed)
			}
		}
	}
}

// Scenario: A Step that needs no signature (spec signed-builds). trial, which a push starts without an issue, is one too. The
// list isn't read for them.
// Scenario: A Step that is added later (spec signed-builds).
func TestTheStepsThatNeedNoSignature(t *testing.T) {
	free := []string{"propose", "record", "discuss", "split", "trial"}
	files, err := filepath.Glob(loom + "/config/sandbox/*.yaml")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	steps := []string{"review-two"}
	for _, f := range files {
		steps = append(steps, strings.TrimSuffix(filepath.Base(f), ".yaml"))
	}
	for _, step := range free {
		if !slices.Contains(steps, step) {
			t.Errorf("loom has no step %s", step)
		}
		if got, printed, _ := decide(t, withList(t, ""), step, "dialekt"); got != "needed=false\n" {
			t.Errorf("%s: %q, %s", step, got, printed)
		}
	}
	for _, step := range steps {
		if want := !slices.Contains(free, step); want {
			if got, _, _ := decide(t, loom, step, "dialekt"); got != "needed=true\n" {
				t.Errorf("%s: %q, want a signature", step, got)
			}
		}
	}
}

// Where the output can't be written, the job stops.
func TestTheOutputCannotBeWritten(t *testing.T) {
	var out bytes.Buffer
	if code := signedbuilds.Main(loom, func(string) string { return "" }, &out); code != 1 || !strings.HasPrefix(out.String(), "::error::") {
		t.Errorf("exit code %d, %s", code, out.String())
	}
}
