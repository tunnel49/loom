package finalize_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/finalize"
)

const change = "openspec/changes/count-words/"

// built is the commit of a step that builds the change count-words: its specs, and its task list with every task open.
func built(tasks string, delta string) map[string]string {
	return map[string]string{
		"internal/run/a_test.go":       "a\n",
		"openspec/specs/count/spec.md": "# count\n\n### Requirement: Old\nOld text.\n",
		change + "proposal.md":         "## Why\nBecause.\n",
		change + "tasks.md":            tasks,
		change + "specs/count/spec.md": delta,
	}
}

const addsRequirement = "## ADDED Requirements\n\n### Requirement: Counts\nIt counts.\n"
const modifiesMissing = "## MODIFIED Requirements\n\n### Requirement: Missing\nIt counts.\n"

// fakeOpenSpec archives as OpenSpec does, in the folder openspec of work: it adds the delta's requirements to the spec
// and moves the change to the archive, or, when the delta modifies what the spec lacks, fails as OpenSpec exits.
func fakeOpenSpec(t *testing.T, calls *int) func(loom, work, name string) (string, error) {
	t.Helper()
	return func(loom, work, name string) (string, error) {
		*calls++
		dir := filepath.Join(work, "openspec", "changes", name)
		delta, err := os.ReadFile(filepath.Join(dir, "specs", "count", "spec.md"))
		if err != nil {
			return "", err
		}
		if strings.Contains(string(delta), "## MODIFIED") {
			return "Error: count: MODIFIED failed for header \"### Requirement: Missing\" - not found", errors.New("exit status 1")
		}
		spec := filepath.Join(work, "openspec", "specs", "count", "spec.md")
		old, err := os.ReadFile(spec)
		if err != nil {
			return "", err
		}
		added := strings.TrimPrefix(string(delta), "## ADDED Requirements\n\n")
		if err := os.WriteFile(spec, append(old, []byte("\n"+added)...), 0o644); err != nil {
			return "", err
		}
		archive := filepath.Join(work, "openspec", "changes", "archive")
		if err := os.MkdirAll(archive, 0o755); err != nil {
			return "", err
		}
		return "archived", os.Rename(dir, filepath.Join(archive, "2026-12-25-"+name))
	}
}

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
	var calls int
	defer finalize.SwapOpenSpec(fakeOpenSpec(t, &calls))()
	first, g, second, pushed := building{"implement", "count-words", built(open3, addsRequirement),
		map[string]string{"internal/run/a_test.go": "a2\n", change + "tasks.md": ticked3}}.runBoth(t)
	if first.code != 0 || second.code != 0 || calls != 1 {
		t.Fatalf("exit codes %d and %d, %d runs of OpenSpec:\n%s\n%s", first.code, second.code, calls, first.log, second.log)
	}
	if pushed["internal/run/a_test.go"] != "a2\n" {
		t.Errorf("the commit lacks the patch's change: %q", pushed["internal/run/a_test.go"])
	}
	if !strings.Contains(pushed["openspec/specs/count/spec.md"], "### Requirement: Counts") {
		t.Errorf("the spec in the commit lacks the requirement:\n%s", pushed["openspec/specs/count/spec.md"])
	}
	if _, ok := pushed[change+"tasks.md"]; ok {
		t.Error("the change is still beside the archive")
	}
	if got := pushed["openspec/changes/archive/2026-12-25-count-words/tasks.md"]; got != ticked3 {
		t.Errorf("the archived task list = %q, want it with its ticks", got)
	}
	if strings.Contains(g.opened[0].Body, "Not archived") {
		t.Errorf("the description says the change isn't archived:\n%s", g.opened[0].Body)
	}
	checkConventions(t, g.opened[0])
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
			var calls int
			defer finalize.SwapOpenSpec(fakeOpenSpec(t, &calls))()
			first, g, second, pushed := b.runBoth(t)
			if first.code != 0 || second.code != 0 || calls != 0 {
				t.Fatalf("exit codes %d and %d, %d runs of OpenSpec:\n%s\n%s", first.code, second.code, calls, first.log, second.log)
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
	var calls int
	defer finalize.SwapOpenSpec(fakeOpenSpec(t, &calls))()
	partly := "# Tasks\n\n- [x] 1.1 one\n- [x] 1.2 two\n- [ ] 1.3 three\n"
	first, g, second, pushed := building{"implement", "count-words", built(open3, addsRequirement),
		map[string]string{"internal/run/a_test.go": "a2\n", change + "tasks.md": partly}}.runBoth(t)
	if first.code != 0 || second.code != 0 || calls != 0 || len(g.opened) != 1 {
		t.Fatalf("exit codes %d and %d, %d runs of OpenSpec, %d pull requests:\n%s\n%s", first.code, second.code, calls, len(g.opened), first.log, second.log)
	}
	if pushed[change+"tasks.md"] != partly || pushed["openspec/specs/count/spec.md"] != built(open3, "")["openspec/specs/count/spec.md"] {
		t.Errorf("the commit archives the change: %q", pushed)
	}
	for place, text := range map[string]string{"run page": first.log, "description": g.opened[0].Body} {
		if !strings.Contains(text, "isn't archived") || !strings.Contains(text, "- [ ] 1.3 three") || strings.Contains(text, "1.2 two") {
			t.Errorf("the %s lacks the third task alone:\n%s", place, text)
		}
	}
	checkConventions(t, g.opened[0])
}

// Scenario: OpenSpec refuses (spec step-result).
func TestOpenSpecRefuses(t *testing.T) {
	var calls int
	defer finalize.SwapOpenSpec(fakeOpenSpec(t, &calls))()
	first, g, second, pushed := building{"implement", "count-words", built(open3, modifiesMissing),
		map[string]string{change + "tasks.md": ticked3}}.runBoth(t)
	if first.code != 0 || second.code != 0 || calls != 1 || len(g.opened) != 1 {
		t.Fatalf("exit codes %d and %d, %d runs of OpenSpec, %d pull requests:\n%s\n%s", first.code, second.code, calls, len(g.opened), first.log, second.log)
	}
	want := built(open3, modifiesMissing)
	want[change+"tasks.md"] = ticked3
	if !maps.Equal(pushed, want) {
		t.Errorf("the commit differs from the step's commit and the ticks:\n%q", pushed)
	}
	const message = `MODIFIED failed for header "### Requirement: Missing" - not found`
	for place, text := range map[string]string{"run page": first.log, "description": g.opened[0].Body} {
		if !strings.Contains(text, "isn't archived") || !strings.Contains(text, message) {
			t.Errorf("the %s lacks OpenSpec's message:\n%s", place, text)
		}
	}
}

// Scenario: OpenSpec can't be run (spec step-result).
func TestOpenSpecCannotBeRun(t *testing.T) {
	defer finalize.SwapOpenSpec(func(loom, work, name string) (string, error) {
		return "npm error network request to https://registry.npmjs.org/ failed", errors.New("npm ci: exit status 1")
	})()
	first, g, second, pushed := building{"implement", "count-words", built(open3, addsRequirement),
		map[string]string{change + "tasks.md": ticked3}}.runBoth(t)
	if first.code != 0 || second.code != 0 || len(g.opened) != 1 {
		t.Fatalf("exit codes %d and %d, %d pull requests:\n%s\n%s", first.code, second.code, len(g.opened), first.log, second.log)
	}
	if pushed[change+"tasks.md"] != ticked3 {
		t.Errorf("the change was archived: %q", pushed)
	}
	for place, text := range map[string]string{"run page": first.log, "description": g.opened[0].Body} {
		if !strings.Contains(text, "npm ci: exit status 1") || !strings.Contains(text, "network request") {
			t.Errorf("the %s lacks the failed command's message:\n%s", place, text)
		}
	}
}

// Scenario: OpenSpec can't be run (spec step-result), the case of a registry that stalls instead of refusing.
func TestRegistryThatStalls(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "npm"), []byte("#!/bin/sh\necho waiting for the registry\nexec sleep 60\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	defer finalize.SetOpenSpecLimit(200 * time.Millisecond)()
	out, err := finalize.ContainerOpenSpec("../..", t.TempDir(), "count-words")
	if err == nil || !strings.Contains(err.Error(), "npm ci: stopped after the limit of 200ms") || !strings.Contains(out, "waiting for the registry") {
		t.Errorf("ContainerOpenSpec = %q, %v; want it stopped at the limit, with npm's message", out, err)
	}
}

// Case (spec step-result, "A change that can't be archived stays"): a task, or a message of OpenSpec's, that holds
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
		defer finalize.SwapOpenSpec(fakeOpenSpec(t, new(int)))()
		first, g, _, _ := building{"implement", "count-words", built(open3, addsRequirement),
			map[string]string{change + "tasks.md": "# Tasks\n\n- [ ] 1.1 " + evil + "\n"}}.runBoth(t)
		if len(g.opened) != 1 {
			t.Fatalf("%d pull requests:\n%s", len(g.opened), first.log)
		}
		check(t, g, first)
	})
	t.Run("a message", func(t *testing.T) {
		defer finalize.SwapOpenSpec(func(loom, work, name string) (string, error) { return evil, errors.New("exit status 1") })()
		first, g, _, _ := building{"implement", "count-words", built(open3, addsRequirement),
			map[string]string{change + "tasks.md": ticked3}}.runBoth(t)
		if len(g.opened) != 1 {
			t.Fatalf("%d pull requests:\n%s", len(g.opened), first.log)
		}
		check(t, g, first)
	})
}

// Scenario: Another version than ci's (spec step-result): the version that finalize runs is the one that ci validates
// with, and the one that config/openspec pins. It needs no container.
func TestOpenSpecVersionIsCis(t *testing.T) {
	ci, err := os.ReadFile("../../config/openspec/deno.json")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`"npm:@fission-ai/openspec@([^"]+)"`).FindSubmatch(ci)
	if m == nil {
		t.Fatal("config/openspec/deno.json names no version of OpenSpec")
	}
	pinned := func(file string) string {
		data, err := os.ReadFile("../../config/openspec/" + file)
		if err != nil {
			t.Fatal(err)
		}
		var v struct {
			Dependencies map[string]string
			Packages     map[string]struct{ Version string }
		}
		if err := yaml.Unmarshal(data, &v); err != nil {
			t.Fatal(err)
		}
		if file == "package.json" {
			return v.Dependencies["@fission-ai/openspec"]
		}
		return v.Packages["node_modules/@fission-ai/openspec"].Version
	}
	for what, got := range map[string]string{
		"finalize runs":                          finalize.OpenSpecVersion,
		"config/openspec/package.json pins":      pinned("package.json"),
		"config/openspec/package-lock.json pins": pinned("package-lock.json"),
	} {
		if got != string(m[1]) {
			t.Errorf("OpenSpec %s is %s, but ci validates with %s (config/openspec/deno.json)", what, got, m[1])
		}
	}
}

// Scenario: A change that is done (spec step-result), run by OpenSpec itself in its container on a change of the
// test's own. It skips where Podman and Docker, or npm, are missing, as in the sandbox, or where npm needs a proxy that
// finalize doesn't hand it, unless LOOM_CONTAINER_TESTS is set, as in ci, where it fails.
func TestOpenSpecRunsInItsContainer(t *testing.T) {
	_, npm := exec.LookPath("npm")
	_, podman := exec.LookPath("podman")
	_, docker := exec.LookPath("docker")
	if missing := npm != nil || podman != nil && docker != nil; missing || os.Getenv("HTTPS_PROXY") != "" {
		if os.Getenv("LOOM_CONTAINER_TESTS") == "" {
			t.Skip("no npm, no Podman or Docker, or a proxy in between")
		}
		if missing {
			t.Fatal("LOOM_CONTAINER_TESTS is set but npm, or both Podman and Docker, are missing")
		}
	}
	work := t.TempDir()
	files := built(ticked3, addsRequirement)
	files["openspec/specs/count/spec.md"] = "# count Specification\n\n## Purpose\nIt counts words, as a purpose of enough length.\n\n## Requirements\n\n### Requirement: Old\nThe system SHALL count.\n\n#### Scenario: Old\n- **WHEN** a\n- **THEN** b\n"
	files[change+"specs/count/spec.md"] = "## ADDED Requirements\n\n### Requirement: Counts\nThe system SHALL count words.\n\n#### Scenario: Counted\n- **WHEN** a\n- **THEN** b\n"
	write(t, work, files)
	out, err := finalize.ContainerOpenSpec("../..", work, "count-words")
	if err != nil {
		t.Fatalf("%v:\n%s", err, out)
	}
	spec, err := os.ReadFile(filepath.Join(work, "openspec/specs/count/spec.md"))
	if err != nil || !strings.Contains(string(spec), "### Requirement: Counts") {
		t.Errorf("the spec = %q, %v; want the requirement", spec, err)
	}
	if _, err := os.Stat(filepath.Join(work, change)); err == nil {
		t.Error("the change is still beside the archive")
	}
	archived, _ := filepath.Glob(filepath.Join(work, "openspec/changes/archive/*-count-words/tasks.md"))
	if len(archived) != 1 {
		t.Errorf("archived task lists: %q", archived)
	}
}
