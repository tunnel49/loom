package finalize_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/approvedchange"
	"github.com/tunnel49/loom/internal/definition"
	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/finalize"
)

// put is a stand-in for the program that runs `dialekt put`. Its two arguments are the Task's number and the file with the
// change, whose lines say what it does in the folder it is started in: +path=text writes a file, -path takes it away, and
// !text is what it refuses with, on its standard error, with exit code 1.
const put = `#!/bin/sh
while IFS= read -r line; do
  case "$line" in
    +*) p=${line#+}; path=${p%%=*}; mkdir -p "$(dirname "$path")"; printf '%s\n' "${p#*=}" > "$path";;
    -*) rm -f "${line#-}";;
    !*) printf '%s\n' "${line#!}" >&2; refused=1;;
  esac
done < "$2"
[ -z "$refused" ] || exit 1
`

// approving is a run of the first part of the job for implement or fix, for a Task with an approved change.
type approving struct {
	step    string            // implement, the default, or fix
	sandbox string            // "" or rust
	main    map[string]string // the commit on main that the change goes into
	pr      map[string]string // for fix: what the pull request's commit adds to main's
	prGone  []string          // and takes away
	patch   map[string]string // what the agent changes, by path
	change  string            // what was approved; empty: nothing was put in
	// What reaches the job, when it isn't what prepare handed on.
	sum     func(right string) string // APPROVED_CHANGE; nil: the right one
	unsent  bool                      // the file that the act job passes on is missing
	program string                    // PUT_CHANGE; empty: the stand-in
	commit  string                    // the commit on main that was handed on, when it isn't the right one
}

type approved struct {
	job
	checkout string
	staged   []string // what the index changes from the step's commit
	changes  map[string]string
}

var code = map[string]string{"internal/run.go": "package run\n", "crates/run/src/lib.rs": "// run\n"}

func (a approving) run(t *testing.T) approved {
	t.Helper()
	if a.step == "" {
		a.step = "implement"
	}
	root := t.TempDir()
	origin := filepath.Join(root, "o", "r")
	if err := os.MkdirAll(origin, 0o755); err != nil {
		t.Fatal(err)
	}
	git(t, origin, "init", "--quiet", "-b", "main")
	write(t, origin, a.main)
	git(t, origin, "add", ".")
	git(t, origin, "commit", "--quiet", "--allow-empty", "-m", "main")
	base := strings.TrimSpace(string(git(t, origin, "rev-parse", "HEAD")))
	branch := "main"
	if a.step == "fix" {
		branch = "pr"
		git(t, origin, "checkout", "--quiet", "-b", branch)
		write(t, origin, a.pr)
		for _, p := range a.prGone {
			if err := os.Remove(filepath.Join(origin, p)); err != nil {
				t.Fatal(err)
			}
		}
		git(t, origin, "add", "-A")
		git(t, origin, "commit", "--quiet", "--allow-empty", "-m", "pr")
		git(t, origin, "checkout", "--quiet", "main")
		write(t, origin, map[string]string{"moved.txt": "moved\n"})
		git(t, origin, "add", ".")
		git(t, origin, "commit", "--quiet", "-m", "main has moved on")
	}
	checkout := filepath.Join(t.TempDir(), "checkout")
	git(t, root, "clone", "--quiet", "--depth=1", "--branch", branch, "file://"+origin, checkout)

	agent := filepath.Join(t.TempDir(), "agent")
	git(t, root, "clone", "--quiet", "file://"+checkout, agent)
	write(t, agent, a.patch)
	git(t, agent, "add", "--all")
	patch := git(t, agent, "diff", "--cached", "--binary", "--no-renames", "--full-index")

	kms := envelopetest.CloudKMS(t, "", 0)
	seal := func(data []byte) string {
		sealed, err := envelope.Seal(context.Background(), kms, data)
		if err != nil {
			t.Fatal(err)
		}
		return string(sealed)
	}
	artifact := map[string]string{"patch.sealed": seal(patch)}
	env := map[string]string{
		"STEP": a.step, "SANDBOX": a.sandbox, "COMMIT_DIR": checkout, "ARTIFACT_DIR": "", "REPOSITORY": "r", "ISSUE": "7",
		"GITHUB_SERVER_URL": "file://" + filepath.Join(root, "o"), "GITHUB_OUTPUT": filepath.Join(t.TempDir(), "outputs"),
		"ARTIFACT_KEY": kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	if a.change != "" {
		program := a.program
		if program == "" {
			program = filepath.Join(t.TempDir(), "put")
			if err := os.WriteFile(program, []byte(put), 0o755); err != nil {
				t.Fatal(err)
			}
		}
		env["PUT_CHANGE"] = program
		commit := base
		if a.step == "implement" {
			commit = strings.TrimSpace(string(git(t, checkout, "rev-parse", "HEAD")))
		}
		if a.commit != "" {
			commit = a.commit
		}
		handed, sum := approvedchange.Handed{Commit: commit, Change: a.change}.Marshal()
		if !a.unsent {
			artifact["approved-change.sealed"] = seal(handed)
		}
		env["APPROVED_CHANGE"] = sum
		if a.sum != nil {
			env["APPROVED_CHANGE"] = a.sum(sum)
		}
	}
	dir := t.TempDir()
	write(t, dir, artifact)
	env["ARTIFACT_DIR"] = dir
	file := a.step + ".yaml"
	if a.sandbox != "" {
		file = a.step + "-" + a.sandbox + ".yaml"
	}
	definition, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", file))
	if err != nil {
		t.Fatal(err)
	}
	loom := t.TempDir()
	write(t, loom, map[string]string{"config/sandbox/" + file: string(definition)})

	var log bytes.Buffer
	out := approved{checkout: checkout}
	out.code = finalize.Main(loom, func(name string) string { return env[name] }, &log)
	out.log = log.String()
	out.staged = strings.Fields(string(git(t, checkout, "diff", "--cached", "--name-only", "HEAD")))
	out.changes = map[string]string{}
	for _, p := range out.staged {
		if shown, err := gitShow(checkout, ":"+p); err == nil {
			out.changes[p] = shown
		}
	}
	return out
}

func gitShow(dir, object string) (string, error) {
	out, err := execGit(dir, "show", object)
	return string(out), err
}

var mainFiles = map[string]string{
	"dialekt/spec/count.feature": "Scenario: old\n", "dialekt/dsl/old.yaml": "old: 1\n", "dialekt/spec/README.md": "Counting.\n",
	"internal/run.go": "package run\n", "crates/run/src/lib.rs": "// run\n",
}

// Scenario: The change and the code (spec approved-change): in a sandbox and in none.
// Scenario: The agent writes about an area (spec approved-change): the patch's READMEs come beside the change.
func TestPullRequestBringsTheChangeAndTheCode(t *testing.T) {
	for _, sandbox := range []string{"", "rust"} {
		t.Run("sandbox "+sandbox, func(t *testing.T) {
			file := "internal/run.go"
			if sandbox == "rust" {
				file = "crates/run/src/lib.rs"
			}
			a := approving{sandbox: sandbox, main: mainFiles, patch: map[string]string{
				file: "built\n", "dialekt/spec/rooms/README.md": "Rooms.\n", "dialekt/spec/README.md": "Counting, and rooms.\n",
			}, change: "+dialekt/spec/count.feature=Scenario: new\n+dialekt/spec/rooms/rooms.feature=Scenario: rooms\n-dialekt/dsl/old.yaml\n"}.run(t)
			if a.code != 0 {
				t.Fatalf("exit code %d:\n%s", a.code, a.log)
			}
			want := []string{"dialekt/dsl/old.yaml", "dialekt/spec/README.md", "dialekt/spec/count.feature", "dialekt/spec/rooms/README.md", "dialekt/spec/rooms/rooms.feature", file}
			slices.Sort(want)
			if !slices.Equal(a.staged, want) {
				t.Errorf("the index changes %q, want %q", a.staged, want)
			}
			if a.changes["dialekt/spec/count.feature"] != "Scenario: new\n" || a.changes["dialekt/spec/README.md"] != "Counting, and rooms.\n" || a.changes[file] != "built\n" {
				t.Errorf("the index has %q", a.changes)
			}
		})
	}
}

// Scenario: A README that the change gives (spec approved-change), in the pull request: the change's README comes in and the one it takes away goes,
// when the patch leaves them alone.
func TestPullRequestBringsTheChangesREADMEs(t *testing.T) {
	main := map[string]string{"dialekt/spec/halls/README.md": "Halls.\n", "dialekt/spec/halls/halls.feature": "Scenario: halls\n", "internal/run.go": "package run\n"}
	a := approving{main: main, patch: map[string]string{"internal/run.go": "built\n"},
		change: "+dialekt/spec/rooms/README.md=Rooms.\n-dialekt/spec/halls/README.md\n"}.run(t)
	if a.code != 0 {
		t.Fatalf("exit code %d:\n%s", a.code, a.log)
	}
	if want := []string{"dialekt/spec/halls/README.md", "dialekt/spec/rooms/README.md", "internal/run.go"}; !slices.Equal(a.staged, want) || a.changes["dialekt/spec/rooms/README.md"] != "Rooms.\n" {
		t.Errorf("the index changes %q (%q), want %q", a.staged, a.changes, want)
	}
}

// Scenario: Not the change that prepare put in (spec approved-change): another SHA-256, a change that is missing and a SHA-256 that is.
func TestNotTheChangeThatPrepareHandedOn(t *testing.T) {
	for name, a := range map[string]approving{
		"another SHA-256": {sum: func(string) string { return strings.Repeat("0", 64) }},
		"no change":       {unsent: true},
		"no SHA-256":      {sum: func(string) string { return "" }},
	} {
		t.Run(name, func(t *testing.T) {
			a.main, a.patch, a.change = mainFiles, map[string]string{"internal/run.go": "built\n"}, "+dialekt/spec/count.feature=Scenario: new\n"
			got := a.run(t)
			if got.code == 0 || slices.Contains(got.staged, "dialekt/spec/count.feature") || got.log == "" {
				t.Errorf("exit code %d, the index changes %q, log %q; want a failure that leaves the index as it is", got.code, got.staged, got.log)
			}
		})
	}
}

// Scenario: The agent built nothing (spec approved-change): the patch changes nothing, and for implement that is a failure.
func TestImplementBuiltNothing(t *testing.T) {
	a := approving{main: mainFiles, change: "+dialekt/spec/count.feature=Scenario: new\n"}.run(t)
	if a.code == 0 || !strings.Contains(a.log, "the patch changes nothing") || len(a.staged) != 0 {
		t.Errorf("exit code %d, the index changes %q, log %q; want a failure that says the patch changes nothing", a.code, a.staged, a.log)
	}
}

// Scenario: A patch that changes them all the same (spec approved-change): in a sandbox and in none.
func TestPatchThatChangesTheSpecifications(t *testing.T) {
	for _, sandbox := range []string{"", "rust"} {
		t.Run("sandbox "+sandbox, func(t *testing.T) {
			file := "internal/run.go"
			if sandbox == "rust" {
				file = "crates/run/src/lib.rs"
			}
			a := approving{sandbox: sandbox, main: mainFiles, patch: map[string]string{
				file: "built\n", "dialekt/spec/count.feature": "Scenario: mine\n", "dialekt/dsl/count.yaml": "count: 1\n",
			}, change: "+dialekt/spec/count.feature=Scenario: new\n"}.run(t)
			if a.code == 0 || !strings.Contains(a.log, "dialekt/spec/count.feature") || !strings.Contains(a.log, "dialekt/dsl/count.yaml") ||
				strings.Contains(a.log, file) {
				t.Errorf("exit code %d, log %q; want a failure that names the two files and not %s", a.code, a.log, file)
			}
		})
	}
}

// Scenario: A change that doesn't fit (spec approved-change), in finalize: nothing is left in the index for the push.
func TestChangeThatDoesntFitInFinalize(t *testing.T) {
	a := approving{main: mainFiles, patch: map[string]string{"internal/run.go": "built\n"}, change: "!no such scenario\n"}.run(t)
	if a.code == 0 || !strings.Contains(a.log, "no such scenario") {
		t.Errorf("exit code %d, log %q; want a failure with dialekt's message", a.code, a.log)
	}
	b := approving{main: mainFiles, patch: map[string]string{"internal/run.go": "built\n"}, change: "+dialekt/spec/count.feature=x\n", program: "/nonexistent"}.run(t)
	if b.code == 0 {
		t.Errorf("exit code 0 for a program that isn't there")
	}
}

var prFiles = map[string]string{
	"dialekt/spec/count.feature": "Scenario: first\n", "dialekt/dsl/first.yaml": "first: 1\n", "dialekt/spec/rooms/README.md": "Rooms, by the build.\n",
	"internal/run.go": "package run // built\n",
}

// Scenario: A fix that needs no code (spec approved-change): the Task was approved again, and the commit holds the files of the
// newest change and nothing else; a README that the build wrote stays.
func TestFixThatNeedsNoCode(t *testing.T) {
	a := approving{step: "fix", main: mainFiles, pr: prFiles, change: "+dialekt/spec/count.feature=Scenario: second\n"}.run(t)
	if a.code != 0 {
		t.Fatalf("exit code %d:\n%s", a.code, a.log)
	}
	if want := []string{"dialekt/dsl/first.yaml", "dialekt/spec/count.feature"}; !slices.Equal(a.staged, want) || a.changes["dialekt/spec/count.feature"] != "Scenario: second\n" {
		t.Errorf("the index changes %q (%q), want %q", a.staged, a.changes, want)
	}
}

// Scenario: The pull request has the change already (spec approved-change): the commit that fix pushes changes nothing there.
func TestFixWithTheChangeAlready(t *testing.T) {
	change := "+dialekt/spec/count.feature=Scenario: new\n-dialekt/dsl/old.yaml\n"
	pr := map[string]string{"dialekt/spec/count.feature": "Scenario: new\n", "internal/run.go": "package run // built\n"}
	a := approving{step: "fix", main: mainFiles, pr: pr, prGone: []string{"dialekt/dsl/old.yaml"}, change: change,
		patch: map[string]string{"internal/run.go": "fixed\n"}}.run(t)
	if a.code != 0 || !slices.Equal(a.staged, []string{"internal/run.go"}) {
		t.Errorf("exit code %d, the index changes %q, log %q; want the fixed file alone", a.code, a.staged, a.log)
	}
	nothing := approving{step: "fix", main: mainFiles, pr: pr, prGone: []string{"dialekt/dsl/old.yaml"}, change: change}.run(t)
	if nothing.code == 0 || !strings.Contains(nothing.log, "the patch changes nothing") {
		t.Errorf("exit code %d, log %q; want the patch to change nothing", nothing.code, nothing.log)
	}
}

// Scenario: A README that the build wrote (spec approved-change): fix leaves it as the pull request has it, and puts the change in again.
func TestFixLeavesTheREADMEs(t *testing.T) {
	a := approving{step: "fix", main: mainFiles, pr: prFiles, change: "+dialekt/spec/count.feature=Scenario: first\n+dialekt/dsl/first.yaml=first: 1\n",
		patch: map[string]string{"internal/run.go": "fixed\n"}}.run(t)
	if a.code != 0 || !slices.Equal(a.staged, []string{"internal/run.go"}) {
		t.Errorf("exit code %d, the index changes %q, log %q; want the fixed file alone", a.code, a.staged, a.log)
	}
}

// Scenario: The job holds nothing of the change when none was approved: the steps work as they did.
func TestNoApprovedChange(t *testing.T) {
	a := approving{main: mainFiles, patch: map[string]string{"internal/run.go": "built\n"}}.run(t)
	if a.code != 0 || !slices.Equal(a.staged, []string{"internal/run.go"}) {
		t.Errorf("exit code %d, the index changes %q, log %q; want the patch's file alone", a.code, a.staged, a.log)
	}
}

func execGit(dir string, args ...string) ([]byte, error) {
	return exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
}

// Case (spec approved-change): each way that putting the change in again fails leaves the index as it is, and says why.
func TestPuttingInAgainFails(t *testing.T) {
	patch := map[string]string{"internal/run.go": "built\n"}
	change := "+dialekt/spec/count.feature=x\n"
	zeros := strings.Repeat("0", 40)
	for name, a := range map[string]approving{
		"an implement commit that isn't the step's": {commit: zeros, main: mainFiles, patch: patch, change: change},
		"a commit on main that can't be had":        {step: "fix", commit: zeros, main: mainFiles, pr: prFiles, patch: patch, change: change},
		"a program that isn't there":                {main: mainFiles, patch: patch, change: change, program: "/nonexistent/put"},
	} {
		t.Run(name, func(t *testing.T) {
			got := a.run(t)
			if got.code == 0 || slices.Contains(got.staged, "dialekt/spec/count.feature") || got.log == "" {
				t.Errorf("exit code %d, the index changes %q, log %q; want a failure that puts none of the change in the index", got.code, got.staged, got.log)
			}
		})
	}
	t.Run("no temporary folder", func(t *testing.T) {
		t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "none"))
		got := approving{main: mainFiles, patch: patch, change: change}.run(t)
		if got.code == 0 {
			t.Errorf("exit code %d, the index changes %q; want a failure", got.code, got.staged)
		}
	})
}

// Case (spec approved-change): what reaches finalize is read, and each way that it can't be is a failure.
func TestApprovedOf(t *testing.T) {
	kms := envelopetest.CloudKMS(t, "", 0)
	sealed := func(data string) string {
		s, err := envelope.Seal(context.Background(), kms, []byte(data))
		if err != nil {
			t.Fatal(err)
		}
		return string(s)
	}
	good, sum := approvedchange.Handed{Commit: "abc", Change: "+x"}.Marshal()
	notJSON := "not json"
	folder := func() string { // a file where the folder of the artifact should be
		f := filepath.Join(t.TempDir(), "file")
		write(t, filepath.Dir(f), map[string]string{"file": ""})
		return f
	}
	for name, c := range map[string]struct {
		dir, sum string
		files    map[string]string
		fails    bool
	}{
		"as it was handed on": {files: map[string]string{"approved-change.sealed": sealed(string(good))}, sum: sum},
		"not readable":        {dir: folder(), sum: sum, fails: true},
		"not decryptable":     {files: map[string]string{"approved-change.sealed": "garbage"}, sum: sum, fails: true},
		"not a change":        {files: map[string]string{"approved-change.sealed": sealed(notJSON)}, sum: approvedchange.Sum([]byte(notJSON)), fails: true},
	} {
		t.Run(name, func(t *testing.T) {
			dir := c.dir
			if dir == "" {
				dir = t.TempDir()
				write(t, dir, c.files)
			}
			env := map[string]string{"STEP": "fix", "ARTIFACT_DIR": dir, "APPROVED_CHANGE": c.sum, "ARTIFACT_KEY": kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL}
			h, err := finalize.ApprovedOf(definition.Definition{}, func(k string) string { return env[k] })
			if (err != nil) != c.fails || (err == nil && (h == nil || h.Commit != "abc")) {
				t.Errorf("got %+v, %v; want failure: %t", h, err, c.fails)
			}
		})
	}
}
