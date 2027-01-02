package prepare_test

import (
	"archive/tar"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
)

// putProgram writes a stand-in for the program that runs `dialekt put`, and gives its path. Its two arguments are the
// Task's number and the file with the change, whose lines say what it does in the folder it is started in: +path=text writes a
// file, -path takes it away, and !text is what it refuses with, on its standard error, with exit code 1. Each start is logged, with the Task's
// number and the folder, in log when that isn't empty.
func putProgram(t *testing.T, log string) string {
	t.Helper()
	script := `#!/bin/sh
if [ -n "$LOG" ]; then echo "$1 $PWD" >> "$LOG"; fi
while IFS= read -r line; do
  case "$line" in
    +*) p=${line#+}; path=${p%%=*}; mkdir -p "$(dirname "$path")"; printf '%s\n' "${p#*=}" > "$path";;
    -*) rm -f "${line#-}";;
    !*) printf '%s\n' "${line#!}" >&2; refused=1;;
  esac
done < "$2"
[ -z "$refused" ] || exit 1
`
	script = "#!/bin/sh\nLOG='" + log + "'\n" + script[len("#!/bin/sh\n"):]
	path := filepath.Join(t.TempDir(), "put")
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// putSetup is a run of the prepare job for a Task with an approved change (spec approved-change).
type putSetup struct {
	step       string
	main       map[string]string // the commit on main that the step's commit is or the pull request left
	pr         map[string]string // what the pull request's commit adds to it; its step is fix or a review
	prGone     []string          // what it takes away
	moved      bool              // main has moved on since
	change     string            // the approved change, for putProgram's stand-in; empty: none
	onMain     bool              // a review of the commit on main
	noSign     bool              // the Task needs no signature
	noPut      bool              // PUT_CHANGE names no program
	discuss    bool              // the reviewer's run
	comment    bool              // a person has written on the pull request
	changeGone bool              // the file of the signed change can't be read
	noGit      bool              // the step's commit is no checkout
	noCompare  bool              // GitHub doesn't say where the pull request left main
	noTemp     bool              // there is no temporary folder
}

type putRan struct {
	job
	told  string
	files map[string]string // what the agent's workspace holds
	log   string            // the starts of the stand-in
}

// tarFiles reads the files of a workspace.tar.
func tarFiles(t *testing.T, packed []byte) map[string]string {
	t.Helper()
	files := map[string]string{}
	r := tar.NewReader(bytes.NewReader(packed))
	for {
		h, err := r.Next()
		if err != nil {
			break
		}
		data, _ := io.ReadAll(r)
		files[h.Name] = string(data)
	}
	return files
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func (s putSetup) run(t *testing.T) putRan {
	t.Helper()
	origin := t.TempDir()
	git(t, origin, "init", "--quiet", "-b", "main")
	writeFiles(t, origin, s.main)
	git(t, origin, "add", ".")
	git(t, origin, "commit", "--quiet", "--allow-empty", "-m", "main")
	base := git(t, origin, "rev-parse", "HEAD")
	if s.onMain {
		commitFile(t, origin, "second.txt", "the commit on main\n") // the reviewed commit has a parent
	}
	branch := "main"
	if s.pr != nil || s.prGone != nil {
		git(t, origin, "checkout", "--quiet", "-b", "pr")
		writeFiles(t, origin, s.pr)
		for _, p := range s.prGone {
			if err := os.Remove(filepath.Join(origin, p)); err != nil {
				t.Fatal(err)
			}
		}
		git(t, origin, "add", "-A")
		git(t, origin, "commit", "--quiet", "--allow-empty", "-m", "pr")
		branch = "pr"
	}
	if s.moved {
		git(t, origin, "checkout", "--quiet", "main")
		commitFile(t, origin, "moved.txt", "moved\n")
		git(t, origin, "checkout", "--quiet", branch)
	}
	checkout := filepath.Join(t.TempDir(), "checkout")
	git(t, origin, "clone", "--quiet", "--depth=2", "--branch", branch, "file://"+origin, checkout)
	head := git(t, checkout, "rev-parse", "HEAD")

	if s.noGit {
		if err := os.RemoveAll(filepath.Join(checkout, ".git")); err != nil {
			t.Fatal(err)
		}
	}
	issue := edited()
	issue.Compare = &githubtest.Compare{MergeBase: func(string) string {
		if s.onMain {
			return head
		}
		return base
	}}
	if s.noCompare {
		issue.Compare = &githubtest.Compare{Refusal: "no"}
	}
	var pull *githubtest.Pull
	if s.step == "fix" {
		pull = &githubtest.Pull{State: "open", Author: "tunnel49-loom-finalize[bot]", Branch: "implement/7-count-words", Base: "main", Head: head, CommittedAt: made}
		if s.comment {
			pull.Comments = []githubtest.Text{{Body: "Handle empty input.", Author: "wren", At: after1}}
		}
	}
	definition, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", s.step+".yaml"))
	if err != nil {
		t.Fatal(err)
	}
	loom := tree(t, map[string]string{"config/sandbox/" + s.step + ".yaml": string(definition)})
	kms := envelopetest.CloudKMS(t, "", 0)
	upload, temp, outputs := t.TempDir(), t.TempDir(), filepath.Join(t.TempDir(), "outputs")
	t.Setenv("TMPDIR", temp)
	env := signedEnv(t, s.change)
	if s.changeGone {
		env["SIGNED_CHANGE"] += ".gone"
	}
	logFile := filepath.Join(t.TempDir(), "put.log")
	env["PUT_CHANGE"] = putProgram(t, logFile)
	if s.noPut {
		env["PUT_CHANGE"] = ""
	}
	if s.noSign {
		env["SIGNATURE_NEEDED"] = "false"
		moved := issue.Compare
		issue = someone()
		issue.Compare = moved
	}
	for k, v := range map[string]string{
		"STEP": s.step, "COMMIT_DIR": checkout, "UPLOAD_DIR": upload, "GOOGLE_TOKEN": kms.Token, "ARTIFACT_KEY": kms.Key,
		"CLOUDKMS_API_URL": kms.URL, "GITHUB_OUTPUT": outputs, "REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7",
		"GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHubWith(t, issue, fixRoles, pull),
	} {
		env[k] = v
	}
	var log bytes.Buffer
	ran := putRan{job: job{upload: map[string][]byte{}}}
	ran.code = prepare.Main(loom, func(name string) string { return env[name] }, &log)
	ran.job.log = log.String()
	if set, err := os.ReadFile(outputs); err == nil {
		ran.outputs = string(set)
	}
	files, err := os.ReadDir(upload)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if ran.upload[f.Name()], err = os.ReadFile(filepath.Join(upload, f.Name())); err != nil {
			t.Fatal(err)
		}
	}
	if stands, err := os.ReadFile(logFile); err == nil {
		ran.log = string(stands)
	}
	if ran.code == 0 {
		ran.told = string(open(t, kms, ran.job, "issue.md.sealed"))
		ran.files = tarFiles(t, open(t, kms, ran.job, "workspace.tar.sealed"))
	}
	return ran
}

func wantFound(t *testing.T, got map[string]string, want map[string]string, gone ...string) {
	t.Helper()
	for p, content := range want {
		if got[p] != content {
			t.Errorf("the agent finds %s as %q, want %q", p, got[p], content)
		}
	}
	for _, p := range gone {
		if c, ok := got[p]; ok {
			t.Errorf("the agent finds %s (%q), want it gone", p, c)
		}
	}
}

const (
	inPlaceText = "This change is in the specifications already: the files that you find have it. You have nothing to copy."
	staleText   = "The pull request's newest commit didn't have it as it was approved last, so what was built there may not fit it."
)

var specs = map[string]string{
	"dialekt/spec/count.feature": "Scenario: old\n",
	"dialekt/dsl/old.yaml":       "old: 1\n",
	"dialekt/spec/README.md":     "Counting.\n",
	"internal/run.go":            "package run\n",
}

// Scenario: A new build (spec approved-change): its change adds a scenario and gives a file whole.
// Scenario: Nothing to copy (spec approved-change).
func TestImplementFindsTheApprovedChange(t *testing.T) {
	ran := putSetup{step: "implement", main: specs, change: "+dialekt/spec/count.feature=Scenario: new\n+dialekt/dsl/count.yaml=count: 1\n"}.run(t)
	if ran.code != 0 {
		t.Fatalf("exit code %d:\n%s", ran.code, ran.job.log)
	}
	wantFound(t, ran.files, map[string]string{
		"dialekt/spec/count.feature": "Scenario: new\n", "dialekt/dsl/count.yaml": "count: 1\n",
		"dialekt/dsl/old.yaml": "old: 1\n", "internal/run.go": "package run\n", "dialekt/spec/README.md": "Counting.\n",
	})
	if !strings.Contains(ran.told, "\n"+inPlaceText+"\n") || strings.Contains(ran.told, staleText) {
		t.Errorf("the agent is told %q, want the change and then %q", ran.told, inPlaceText)
	}
	if strings.Index(ran.told, inPlaceText) < strings.Index(ran.told, "+dialekt/dsl/count.yaml") {
		t.Errorf("the agent is told %q: the sentences come before the change", ran.told)
	}
	if !strings.Contains(ran.log, "7 ") {
		t.Errorf("the program was started as %q, want it with the Task's number", ran.log)
	}
	if _, ok := ran.upload["approved-change.sealed"]; !ok || !strings.Contains(ran.outputs, "approved-change=") {
		t.Errorf("uploaded %v, outputs %q, want approved-change handed on with its SHA-256", ran.upload, ran.outputs)
	}
}

// Scenario: A change that takes a file away (spec approved-change).
// Scenario: A README that the change gives (spec approved-change).
func TestImplementFindsWhatTheChangeTakesAway(t *testing.T) {
	main := map[string]string{"dialekt/dsl/old.yaml": "old: 1\n", "dialekt/spec/halls/README.md": "Halls.\n", "dialekt/spec/halls/halls.feature": "Scenario: halls\n"}
	ran := putSetup{step: "implement", main: main, change: "-dialekt/dsl/old.yaml\n-dialekt/spec/halls/README.md\n+dialekt/spec/rooms/README.md=Rooms.\n"}.run(t)
	if ran.code != 0 {
		t.Fatalf("exit code %d:\n%s", ran.code, ran.job.log)
	}
	wantFound(t, ran.files, map[string]string{"dialekt/spec/rooms/README.md": "Rooms.\n", "dialekt/spec/halls/halls.feature": "Scenario: halls\n"},
		"dialekt/dsl/old.yaml", "dialekt/spec/halls/README.md")
}

// Scenario: The pull request has the change already (spec approved-change): for fix and a reviewer, while main has moved on.
func TestPullRequestWithTheChangeAlready(t *testing.T) {
	change := "+dialekt/spec/count.feature=Scenario: new\n-dialekt/dsl/old.yaml\n"
	pr := map[string]string{"dialekt/spec/count.feature": "Scenario: new\n", "internal/run.go": "package run // built\n"}
	for _, step := range []string{"fix", "review", "review-general", "review-with-history"} {
		t.Run(step, func(t *testing.T) {
			ran := putSetup{step: step, main: specs, pr: pr, prGone: []string{"dialekt/dsl/old.yaml"}, moved: true, change: change, comment: true}.run(t)
			if ran.code != 0 {
				t.Fatalf("exit code %d:\n%s", ran.code, ran.job.log)
			}
			wantFound(t, ran.files, map[string]string{"dialekt/spec/count.feature": "Scenario: new\n", "internal/run.go": "package run // built\n"}, "dialekt/dsl/old.yaml", "moved.txt")
			if !strings.Contains(ran.told, inPlaceText) || strings.Contains(ran.told, staleText) {
				t.Errorf("the agent is told %q, want %q and not %q", ran.told, inPlaceText, staleText)
			}
		})
	}
}

// Scenario: The Task was approved again (spec approved-change).
// Scenario: The commit had another change (spec approved-change).
// Scenario: Only the approval is new (spec fix-step).
func TestTaskApprovedAgain(t *testing.T) {
	// The pull request has the change of the earlier approval: a new file, and a file that the newest change keeps.
	pr := map[string]string{"dialekt/spec/count.feature": "Scenario: first\n", "dialekt/dsl/first.yaml": "first: 1\n", "dialekt/spec/rooms/README.md": "Rooms, by the build.\n"}
	newest := "+dialekt/spec/count.feature=Scenario: second\n"
	for _, step := range []string{"fix", "review"} {
		for _, comment := range []bool{true, false} {
			if step == "review" && !comment {
				continue
			}
			t.Run(step, func(t *testing.T) {
				ran := putSetup{step: step, main: specs, pr: pr, change: newest, comment: comment}.run(t)
				if ran.code != 0 {
					t.Fatalf("exit code %d:\n%s", ran.code, ran.job.log)
				}
				wantFound(t, ran.files, map[string]string{
					"dialekt/spec/count.feature": "Scenario: second\n", "dialekt/dsl/old.yaml": "old: 1\n",
					"dialekt/spec/rooms/README.md": "Rooms, by the build.\n", // a README stays as the pull request has it
				}, "dialekt/dsl/first.yaml")
				if !strings.Contains(ran.told, inPlaceText+" "+staleText) {
					t.Errorf("the agent is told %q, want %q after the change", ran.told, inPlaceText+" "+staleText)
				}
			})
		}
	}
}

// Scenario: A README that the build wrote (spec approved-change): for fix.
func TestFixKeepsTheBuildsREADME(t *testing.T) {
	pr := map[string]string{"dialekt/spec/rooms/rooms.feature": "Scenario: rooms\n", "dialekt/spec/rooms/README.md": "Rooms.\n", "dialekt/spec/README.md": "Counting, and rooms.\n"}
	ran := putSetup{step: "fix", main: specs, pr: pr, change: "+dialekt/spec/rooms/rooms.feature=Scenario: rooms\n", comment: true}.run(t)
	if ran.code != 0 {
		t.Fatalf("exit code %d:\n%s", ran.code, ran.job.log)
	}
	wantFound(t, ran.files, map[string]string{"dialekt/spec/rooms/README.md": "Rooms.\n", "dialekt/spec/README.md": "Counting, and rooms.\n"})
}

// Scenario: A review of a commit on main (spec approved-change): the commit's files as they are, and nothing put in.
func TestReviewOfACommitOnMain(t *testing.T) {
	ran := putSetup{step: "review", main: specs, onMain: true, change: "+dialekt/spec/count.feature=Scenario: new\n"}.run(t)
	if ran.code != 0 {
		t.Fatalf("exit code %d:\n%s", ran.code, ran.job.log)
	}
	wantFound(t, ran.files, specs)
	if ran.log != "" || strings.Contains(ran.told, inPlaceText) {
		t.Errorf("the program started %q, the agent is told %q; want neither", ran.log, ran.told)
	}
}

// Scenario: A copy without a change (spec approved-change).
// Scenario: A Task that needs no signature (spec approved-change).
// Scenario: Nothing is in place (spec approved-change).
func TestNothingToPutIn(t *testing.T) {
	for name, s := range map[string]putSetup{
		"no change":    {},
		"no signature": {change: "+dialekt/spec/count.feature=Scenario: new\n", noSign: true},
	} {
		for _, step := range []string{"implement", "fix", "review"} {
			t.Run(name+" "+step, func(t *testing.T) {
				s.step, s.main, s.comment = step, specs, true
				if step != "implement" {
					s.pr = map[string]string{"internal/run.go": "package run // built\n"}
				}
				ran := s.run(t)
				if ran.code != 0 {
					t.Fatalf("exit code %d:\n%s", ran.code, ran.job.log)
				}
				wantFound(t, ran.files, map[string]string{"dialekt/spec/count.feature": "Scenario: old\n", "dialekt/dsl/old.yaml": "old: 1\n", "dialekt/spec/README.md": "Counting.\n"}, "moved.txt")
				if ran.log != "" || strings.Contains(ran.told, inPlaceText) || strings.Contains(ran.told, staleText) {
					t.Errorf("the program started %q, the agent is told %q; want neither", ran.log, ran.told)
				}
				if _, ok := ran.upload["approved-change.sealed"]; ok || strings.Contains(ran.outputs, "approved-change") {
					t.Errorf("uploaded %v, outputs %q, want no approved change handed on", ran.upload, ran.outputs)
				}
				if name == "no change" && !strings.Contains(ran.told, "The Task changes no specification.") {
					t.Errorf("the agent is told %q, want that the Task changes no specification", ran.told)
				}
			})
		}
	}
}

// Scenario: Nothing to fix (spec fix-step): the commit has the change as it was approved last, and nobody has written.
func TestNothingToFixWithTheChangeInPlace(t *testing.T) {
	ran := putSetup{step: "fix", main: specs, pr: map[string]string{"dialekt/spec/count.feature": "Scenario: new\n"}, change: "+dialekt/spec/count.feature=Scenario: new\n"}.run(t)
	if ran.code == 0 || len(ran.upload) != 0 || !strings.Contains(ran.job.log, "nothing on") {
		t.Errorf("exit code %d, %d files to upload, log %q; want a failure that says nothing says what to fix", ran.code, len(ran.upload), ran.job.log)
	}
}

// Scenario: A change that doesn't fit (spec approved-change): a message of two lines, one of them a workflow command.
func TestChangeThatDoesntFit(t *testing.T) {
	ran := putSetup{step: "implement", main: specs, change: "!no such scenario\n!::error::not a command here\n"}.run(t)
	if ran.code == 0 || len(ran.upload) != 0 {
		t.Fatalf("exit code %d, %d files to upload, want a failure and nothing uploaded", ran.code, len(ran.upload))
	}
	log := ran.job.log
	if !strings.Contains(log, "no such scenario%0A::error::not a command here") || strings.Count(log, "\n") != 1 || !strings.HasPrefix(log, "::error::") {
		t.Errorf("log = %q, want both lines of the message in one annotation", log)
	}
}

// Scenario: No program (spec approved-change).
func TestNoProgramToPutTheChangeIn(t *testing.T) {
	ran := putSetup{step: "implement", main: specs, change: "+dialekt/spec/count.feature=x\n", noPut: true}.run(t)
	if ran.code == 0 || len(ran.upload) != 0 || !strings.Contains(ran.job.log, "PUT_CHANGE") {
		t.Errorf("exit code %d, %d files to upload, log %q; want a failure that names PUT_CHANGE", ran.code, len(ran.upload), ran.job.log)
	}
}

// Case (spec approved-change): what goes wrong before the agent starts, whatever the reason, fails the job and uploads nothing.
func TestPutFailsBeforeTheAgentStarts(t *testing.T) {
	change := "+dialekt/spec/count.feature=x\n"
	pr := map[string]string{"internal/run.go": "package run // built\n"}
	for name, s := range map[string]putSetup{
		"a change that can't be read":  {step: "implement", main: specs, change: change, changeGone: true},
		"a commit that is no checkout": {step: "implement", main: specs, change: change, noGit: true},
		"a refusal for a pull request": {step: "fix", main: specs, pr: pr, change: "!no\n", comment: true},
		"GitHub that doesn't say":      {step: "fix", main: specs, pr: pr, change: change, comment: true, noCompare: true},
	} {
		t.Run(name, func(t *testing.T) {
			ran := s.run(t)
			if ran.code == 0 || len(ran.upload) != 0 || ran.job.log == "" {
				t.Errorf("exit code %d, %d files to upload, log %q; want a failure and nothing uploaded", ran.code, len(ran.upload), ran.job.log)
			}
		})
	}
}
