package finalize_test

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/finalize"
)

const change = "openspec/changes/count-words/"

// built is the commit of a step that builds the change count-words: its specs, and its task list with every task open.
func built(tasks string, delta string) map[string]string {
	return map[string]string{
		"internal/run/a_test.go":       "a\n",
		"openspec/specs/count/spec.md": oldSpec,
		change + "proposal.md":         "## Why\nBecause.\n",
		change + "tasks.md":            tasks,
		change + "specs/count/spec.md": delta,
	}
}

const oldSpec = "# count Specification\n\n## Purpose\n\nIt counts.\n\n## Requirements\n\n### Requirement: Old\nOld text.\n"
const addsRequirement = "## ADDED Requirements\n\n### Requirement: Counts\nIt counts.\n"
const modifiesMissing = "## MODIFIED Requirements\n\n### Requirement: Missing\nIt counts.\n"

// building is a run of finalize's two runs for step step on the commit files, whose patch sets the files' contents
// to patched. name is what prepare handed on as the change, if it isn't empty.
type building struct {
	step, name string
	files      map[string]string
	patched    map[string]string
}

const allowOpenSpec = "instructions: Build.\npolicy:\n  allow: [\"/internal/**/*_test.go\", \"/openspec/changes/**/tasks.md\"]\n"

// runBoth runs the first run, and the second if the first passed. It gives the first's job, the pull request's GitHub,
// the second's job and the commit that the pull request's branch holds as files by path.
func (b building) runBoth(t *testing.T) (first job, g *gitHub, second job, pushed map[string]string) {
	t.Helper()
	return b.runBothWith(t, "")
}

// runBothWith is runBoth when the act job handed on tests, the result of the tests as it wrote it; empty: none.
func (b building) runBothWith(t *testing.T, tests string) (first job, g *gitHub, second job, pushed map[string]string) {
	t.Helper()
	return b.runBothSealing(t, tests, true, "")
}

// runBothSealing is runBothWith, where tests is handed on as it is when sealIt is false: not as anything that can be opened, and RUNNER_TEMP is tempDir unless that is empty.
func (b building) runBothSealing(t *testing.T, tests string, sealIt bool, tempDir string) (first job, g *gitHub, second job, pushed map[string]string) {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 3)
	seal := func(data string) string {
		sealed, err := envelope.Seal(context.Background(), kms, []byte(data))
		if err != nil {
			t.Fatal(err)
		}
		return string(sealed)
	}
	dir := t.TempDir()
	write(t, dir, b.files)
	git(t, dir, "init", "--quiet")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "--quiet", "-m", "the step's commit")
	agent := t.TempDir()
	git(t, agent, "clone", "--quiet", dir, ".")
	write(t, agent, b.patched)
	git(t, agent, "add", "--all")
	patch := git(t, agent, "diff", "--cached", "--binary", "--no-renames", "--full-index")

	artifact, loom, temp, upload := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	if tempDir != "" {
		temp = tempDir
	}
	sealed := map[string]string{"patch.sealed": seal(string(patch))}
	policy := allowOpenSpec
	if b.step == "propose" || b.step == "record" {
		text, err := json.Marshal(defaultTexts)
		if err != nil {
			t.Fatal(err)
		}
		sealed["texts.sealed"] = seal(string(text))
		policy += "pull-request: true\n"
	}
	if b.name != "" {
		sealed["change.md.sealed"] = seal(b.name)
	}
	if tests != "" {
		sealed["tests.sealed"] = tests
		if sealIt {
			sealed["tests.sealed"] = seal(tests)
		}
	}
	write(t, artifact, sealed)
	write(t, loom, map[string]string{"config/sandbox/" + b.step + ".yaml": policy})
	g = newGitHub(t, dir)
	env := map[string]string{
		"STEP": b.step, "COMMIT_DIR": dir, "ARTIFACT_DIR": artifact, "RUNNER_TEMP": temp, "UPLOAD_DIR": upload,
		"GITHUB_OUTPUT": filepath.Join(t.TempDir(), "outputs"),
		"ARTIFACT_KEY":  kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	var log bytes.Buffer
	code := finalize.Main(loom, func(n string) string { return env[n] }, &log)
	first = job{code: code, log: log.String()}
	if code != 0 {
		return first, g, job{}, nil
	}
	second = g.openAsIs(t, dir, map[string]string{"STEP": b.step, "RUNNER_TEMP": temp, "UPLOAD_DIR": upload})
	if len(g.opened) == 1 {
		pushed = map[string]string{}
		for _, f := range strings.Fields(string(git(t, g.repo, "ls-tree", "-r", "--name-only", g.opened[0].Head))) {
			pushed[f] = string(git(t, g.repo, "show", g.opened[0].Head+":"+f))
		}
	}
	return first, g, second, pushed
}

// openAsIs is open for a checkout whose index is the patch's: nothing is added to it.
func (g *gitHub) openAsIs(t *testing.T, checkout string, more map[string]string) job {
	t.Helper()
	env := map[string]string{
		"REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "ISSUE_TITLE": "Count words",
		"COMMIT_DIR": checkout, "GH_TOKEN": appToken, "APP_SLUG": "loom-finalize",
		"GITHUB_API_URL": g.url, "GITHUB_SERVER_URL": g.url, "GITHUB_REPOSITORY": "tunnel49/loom", "GITHUB_RUN_ID": "123",
	}
	maps.Copy(env, more)
	var log bytes.Buffer
	code := finalize.OpenPullRequest(func(n string) string { return env[n] }, &log)
	return job{code: code, log: log.String()}
}

const open3 = "# Tasks\n\n- [ ] 1.1 one\n- [ ] 1.2 two\n- [ ] 1.3 three\n"
const ticked3 = "# Tasks\n\n- [x] 1.1 one\n- [x] 1.2 two\n- [x] 1.3 three\n"

// Scenario: A change that is done (spec step-result).
func TestChangeThatIsDoneIsArchived(t *testing.T) {
	defer finalize.SetToday("2026-12-25")()
	first, g, second, pushed := building{"implement", "count-words", built(open3, addsRequirement),
		map[string]string{"internal/run/a_test.go": "a2\n", change + "tasks.md": ticked3}}.runBoth(t)
	if first.code != 0 || second.code != 0 {
		t.Fatalf("exit codes %d and %d:\n%s\n%s", first.code, second.code, first.log, second.log)
	}
	if pushed["internal/run/a_test.go"] != "a2\n" {
		t.Errorf("the commit lacks the patch's change: %q", pushed["internal/run/a_test.go"])
	}
	if want := oldSpec + "\n" + addsRequirement[len("## ADDED Requirements\n\n"):]; pushed["openspec/specs/count/spec.md"] != want {
		t.Errorf("the spec in the commit:\n%s\nwant:\n%s", pushed["openspec/specs/count/spec.md"], want)
	}
	for f := range pushed {
		if strings.HasPrefix(f, change) {
			t.Errorf("%s is still beside the archive", f)
		}
	}
	const archive = "openspec/changes/archive/2026-12-25-count-words/"
	if pushed[archive+"tasks.md"] != ticked3 || pushed[archive+"proposal.md"] != "## Why\nBecause.\n" || pushed[archive+"specs/count/spec.md"] != addsRequirement {
		t.Errorf("the archived change lacks files or ticks: %q", pushed)
	}
	if strings.Contains(g.opened[0].Body, "Not archived") {
		t.Errorf("the description says the change isn't archived:\n%s", g.opened[0].Body)
	}
	checkConventions(t, g.opened[0])
}

// Scenario: Nothing to fetch or run (spec step-result): a change is merged with no npm, Podman or Docker on the PATH.
func TestNothingToFetchOrRun(t *testing.T) {
	defer finalize.SetToday("2026-12-25")()
	bin := t.TempDir()
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no git")
	}
	if err := os.Symlink(gitPath, filepath.Join(bin, "git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	for _, tool := range []string{"npm", "podman", "docker"} {
		if _, err := exec.LookPath(tool); err == nil {
			t.Fatalf("%s is on the PATH", tool)
		}
	}
	first, _, second, pushed := building{"implement", "count-words", built(open3, addsRequirement),
		map[string]string{change + "tasks.md": ticked3}}.runBoth(t)
	if first.code != 0 || second.code != 0 || pushed["openspec/changes/archive/2026-12-25-count-words/tasks.md"] != ticked3 ||
		!strings.Contains(pushed["openspec/specs/count/spec.md"], "### Requirement: Counts") {
		t.Errorf("exit codes %d and %d, the change isn't merged and archived:\n%s\n%s", first.code, second.code, first.log, second.log)
	}
}

// Scenario: The step built no change (spec step-result), both cases, and the case of a change that the commit holds in
// the archive.
func TestStepBuiltNoChange(t *testing.T) {
	archived := built(ticked3, addsRequirement)
	for _, f := range []string{"tasks.md", "proposal.md", "specs/count/spec.md"} {
		delete(archived, change+f)
	}
	archived["openspec/changes/archive/2026-12-24-count-words/tasks.md"] = ticked3
	cases := map[string]building{
		"the issue names none": {"implement", "", built(open3, addsRequirement), map[string]string{"internal/run/a_test.go": "a2\n"}},
		"the step propose":     {"propose", "count-words", built(ticked3, addsRequirement), map[string]string{change + "tasks.md": ticked3 + "\n"}},
		"already archived":     {"implement", "count-words", archived, map[string]string{"internal/run/a_test.go": "a2\n"}},
	}
	for name, b := range cases {
		t.Run(name, func(t *testing.T) {
			first, g, second, pushed := b.runBoth(t)
			if first.code != 0 || second.code != 0 {
				t.Fatalf("exit codes %d and %d:\n%s\n%s", first.code, second.code, first.log, second.log)
			}
			want := maps.Clone(b.files)
			maps.Copy(want, b.patched)
			if !maps.Equal(pushed, want) {
				t.Errorf("the commit holds %q, want the step's commit and the patch's change alone", pushed)
			}
			if strings.Contains(g.opened[0].Body, "Not archived") || strings.Contains(first.log, "isn't archived") {
				t.Errorf("it says that a change isn't archived:\n%s\n%s", first.log, g.opened[0].Body)
			}
		})
	}
}

// Scenario: A task that isn't ticked (spec step-result).
func TestTaskNotTicked(t *testing.T) {
	partly := "# Tasks\n\n- [x] 1.1 one\n- [x] 1.2 two\n- [ ] 1.3 three\n"
	first, g, second, pushed := building{"implement", "count-words", built(open3, addsRequirement),
		map[string]string{"internal/run/a_test.go": "a2\n", change + "tasks.md": partly}}.runBoth(t)
	if first.code != 0 || second.code != 0 || len(g.opened) != 1 {
		t.Fatalf("exit codes %d and %d, %d pull requests:\n%s\n%s", first.code, second.code, len(g.opened), first.log, second.log)
	}
	if pushed[change+"tasks.md"] != partly || pushed["openspec/specs/count/spec.md"] != oldSpec {
		t.Errorf("the commit archives the change: %q", pushed)
	}
	for place, text := range map[string]string{"run page": first.log, "description": g.opened[0].Body} {
		if !strings.Contains(text, "isn't archived") || !strings.Contains(text, "- [ ] 1.3 three") || strings.Contains(text, "1.2 two") {
			t.Errorf("the %s lacks the third task alone:\n%s", place, text)
		}
	}
	checkConventions(t, g.opened[0])
}

// Scenario: One of two specs doesn't fit (spec step-result).
func TestOneOfTwoSpecsDoesNotFit(t *testing.T) {
	files := built(open3, addsRequirement)
	files["openspec/specs/other/spec.md"] = strings.ReplaceAll(oldSpec, "count", "other")
	files[change+"specs/other/spec.md"] = modifiesMissing
	first, g, second, pushed := building{"implement", "count-words", files, map[string]string{change + "tasks.md": ticked3}}.runBoth(t)
	if first.code != 0 || second.code != 0 || len(g.opened) != 1 {
		t.Fatalf("exit codes %d and %d, %d pull requests:\n%s\n%s", first.code, second.code, len(g.opened), first.log, second.log)
	}
	want := maps.Clone(files)
	want[change+"tasks.md"] = ticked3
	if !maps.Equal(pushed, want) {
		t.Errorf("the commit differs from the step's commit and the ticks:\n%q", pushed)
	}
	for place, text := range map[string]string{"run page": first.log, "description": g.opened[0].Body} {
		if !strings.Contains(text, "isn't archived") || !strings.Contains(text, "other") || !strings.Contains(text, "Missing") {
			t.Errorf("the %s lacks the reason:\n%s", place, text)
		}
	}
}

// Scenario: Archived twice on one day (spec step-result): the archive stays as it was.
func TestArchivedTwiceOnOneDay(t *testing.T) {
	defer finalize.SetToday("2026-12-25")()
	files := built(open3, addsRequirement)
	files["openspec/changes/archive/2026-12-25-count-words/tasks.md"] = ticked3
	first, g, second, pushed := building{"implement", "count-words", files, map[string]string{change + "tasks.md": ticked3}}.runBoth(t)
	if first.code != 0 || second.code != 0 || len(g.opened) != 1 {
		t.Fatalf("exit codes %d and %d:\n%s\n%s", first.code, second.code, first.log, second.log)
	}
	want := maps.Clone(files)
	want[change+"tasks.md"] = ticked3
	if !maps.Equal(pushed, want) {
		t.Errorf("the commit differs from the step's commit and the ticks:\n%q", pushed)
	}
	if !strings.Contains(g.opened[0].Body, "2026-12-25-count-words") || !strings.Contains(first.log, "2026-12-25-count-words") {
		t.Errorf("the reason doesn't name the folder:\n%s", g.opened[0].Body)
	}
}

// Case (spec step-result, "A change that isn't archived stays"): a task, or a name in a refused change, that holds
// `Closes #1` closes and links nothing.
func TestNothingFromTheChangeClosesOrLinks(t *testing.T) {
	const evil = "Closes #1 and tunnel49/loom#2, @octocat, fixes https://github.com/tunnel49/loom/issues/3 ```"
	check := func(t *testing.T, g *gitHub, first job) {
		t.Helper()
		for place, text := range map[string]string{"run page": first.log, "description": g.opened[0].Body} {
			if !strings.Contains(text, "Closes #\u200b1") {
				t.Errorf("the %s lacks the text:\n%s", place, text)
			}
		}
		// The description's own links, the issue's and the run's, are not what the change wrote.
		body := g.opened[0].Body
		body = body[strings.Index(body, "## Not archived"):strings.Index(body, "## Testing")]
		for place, text := range map[string]string{"run page": first.log, "description": body} {
			if strings.Contains(text, "@octocat") || regexp.MustCompile(`#\d|[a-z]://`).MatchString(text) {
				t.Errorf("the %s holds a live reference:\n%s", place, text)
			}
		}
		checkConventions(t, g.opened[0])
	}
	t.Run("a task", func(t *testing.T) {
		first, g, _, _ := building{"implement", "count-words", built(open3, addsRequirement),
			map[string]string{change + "tasks.md": "# Tasks\n\n- [ ] 1.1 " + evil + "\n"}}.runBoth(t)
		if len(g.opened) != 1 {
			t.Fatalf("%d pull requests:\n%s", len(g.opened), first.log)
		}
		check(t, g, first)
	})
	t.Run("a name", func(t *testing.T) {
		missing := "## MODIFIED Requirements\n\n### Requirement: " + evil + "\nIt counts.\n"
		first, g, _, _ := building{"implement", "count-words", built(open3, missing),
			map[string]string{change + "tasks.md": ticked3}}.runBoth(t)
		if len(g.opened) != 1 {
			t.Fatalf("%d pull requests:\n%s", len(g.opened), first.log)
		}
		check(t, g, first)
	})
}
