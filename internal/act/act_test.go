package act_test

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/tunnel49/loom/internal/act"
	"github.com/tunnel49/loom/internal/container/containertest"
	"github.com/tunnel49/loom/internal/envelope"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/modelproxy/modelproxytest"
	"github.com/tunnel49/loom/internal/prepare"
	"github.com/tunnel49/loom/internal/prepare/githubtest"
	"github.com/tunnel49/loom/internal/prepare/gittest"
)

const (
	script      = "echo hi\n"
	readme      = "read me\n"
	todo        = "one thing\n"
	token       = "a-registry-token"
	model       = "the-subscription-token"
	otherPinned = "ghcr.io/tunnel49/loom/agent-other@sha256:2222222222222222222222222222222222222222222222222222222222222222"
	pinned      = "ghcr.io/tunnel49/loom/agent@sha256:1111111111111111111111111111111111111111111111111111111111111111"
	rustPinned  = "ghcr.io/tunnel49/loom/agent-rust@sha256:3333333333333333333333333333333333333333333333333333333333333333"

	prompt         = "You carry out one step."
	findingsPrompt = "You carry out a review."
	answerPrompt   = "You carry out an answer."
	tasksPrompt    = "You carry out a split."
	instructions   = "Add a line to the notes."
	trialFile      = `
instructions: ` + instructions + `
permissions:
  readable: ["/README.md"]
  writable: ["/notes/todo.txt"]
`
)

// step is what a run of the jobs works on: a step's definition and the files of its commit.
type step struct {
	definition string
	commit     map[string]string
	parent     map[string]string // the files of the commit before it; nil: the checkout has no git
	before     map[string]string // the files of the commit before the parent, when there is one
	// made is called with the checkout's folder, once its commits are made.
	made  func(dir string)
	first bool // without parent: the checkout has git, and the commit is its first
	// prepareFails: the prepare job is to fail, and runStep gives its log and what it left to upload.
	prepareFails bool
	// conventions is loom's docs/conventions.md on main; empty: sampleConventions. noConventions: loom has none.
	conventions   string
	noConventions bool
}

// imageOf gives the pin of the image that the definition of s names, when it is the one for Rust, and else nothing.
func imageOf(s step) string {
	if strings.Contains(s.definition, "\nimage: agent-image-rust\n") {
		return rustPinned
	}
	return ""
}

// sampleConventions is a docs/conventions.md with a section "Issues" among others.
const sampleConventions = "# Change conventions\n\nIntroduction.\n\n## Issues\n\nA Story is value.\n\n```\n## not a heading\n```\n\nA Task is work.\n\n## Pull requests\n\nOne PR.\n"

// firstTmpDir is the folder for temporary files before any test changed TMPDIR: runStep makes its machine's folder there, not in the last one.
var firstTmpDir = os.TempDir()

// trial makes README.md readable, notes/todo.txt writable and leaves scripts/run.sh hidden.
var trial = step{definition: trialFile, commit: map[string]string{"README.md": readme, "notes/todo.txt": todo, "scripts/run.sh": script}}

// podmanStandIn logs in with the token on standard input, as podman does, unless LOGIN_REFUSAL
// makes the registry refuse it, and pulls the agent's image only with that login. It runs a command
// with no container around it: in the workspace bound at /workspace, and with the host's folder for
// each argument that names a mounted one, and with the number of tries that Claude Code gives the agent for its form. The agent's command fails with COMMAND_FAILURE as its
// output, and the patch's with PATCH_FAILURE, neither ending its last line. It records each call.
// The model proxy is this test's own program (standInProxy).
// Given CONTAINER_IMAGE, it hands the runs to the real Podman instead, with that image for the pin,
// the proxy's credential too, and the pull of any other image. Before the agent's image it adds what a test of
// the sandbox lets in (find-no-credential): the variables named in LET_IN_ENV, with the values they have in the
// stand-in's environment, and the folders LET_IN_HOME and LET_IN_OTHER, at /home/agent/let-in and /srv/let-in.
const podmanStandIn = `#!/bin/sh
cmd=$1; shift
if [ -n "$CONTAINER_IMAGE" ] && case "$cmd $1" in run* | secret* | "pull docker.io/"*) ;; *) false ;; esac; then
	for arg; do
		shift
		if [ "$arg" = "$IMAGE" ]; then
			for name in $LET_IN_ENV; do set -- "$@" --env "$name"; done
			[ -z "$LET_IN_HOME" ] || set -- "$@" --mount "type=bind,src=$LET_IN_HOME,dst=/home/agent/let-in,ro"
			[ -z "$LET_IN_OTHER" ] || set -- "$@" --mount "type=bind,src=$LET_IN_OTHER,dst=/srv/let-in,ro"
			arg=$CONTAINER_IMAGE
		fi
		set -- "$@" "$arg"
	done
	export HOME="$REAL_HOME" XDG_RUNTIME_DIR="$REAL_XDG_RUNTIME_DIR" TMPDIR=
	exec "$REAL_PODMAN" "$cmd" "$@"
fi
if [ "$cmd" = run ]; then
	mounts=
	while case "$1" in *@sha256:*) false ;; esac; do
		case "$1" in type=bind,src=*) mounts="$mounts ${1#type=bind,src=}" ;; MAX_STRUCTURED_OUTPUT_RETRIES=*) export "$1" ;; esac
		shift
	done
	image=$1 failure=$PATCH_FAILURE
	echo "podman run $image" >> "$CALLS"
	shift
	case "$image" in *envoy*) PROXY_FOLDER=${mounts%%,*}; export PROXY_FOLDER; exec "$TEST_PROGRAM" ;; esac
	[ "$image" != "$IMAGE" ] || failure=$COMMAND_FAILURE
	[ -z "$failure" ] || { printf %s "$failure" >&2; exit 3; }
	for mount in $mounts; do
		src=${mount%%,*} dst=${mount#*,dst=}
		dst=${dst%,ro}
		[ "$dst" != /workspace ] || cd "$src" || exit 125
		for arg; do
			shift
			[ "$arg" != "$dst" ] || arg=$src
			set -- "$@" "$arg"
		done
	done
	TMPDIR=$SCRATCH exec "$@"
fi
echo "podman $cmd $*" >> "$CALLS"
while [ $# -gt 0 ]; do
	case "$1" in
	--authfile) auth=$2; shift ;;
	--password-stdin) password=$(cat) ;;
	*) image=$1 ;;
	esac
	shift
done
case "$cmd" in
login)
	[ -z "$LOGIN_REFUSAL" ] || { echo "Error: $LOGIN_REFUSAL" >&2; exit 125; }
	printf %s "$password" > "$auth" ;;
pull)
	[ "$image" != "$IMAGE" ] || [ "$(cat "$auth")" = "$TOKEN" ] || { echo "Error: unauthorized" >&2; exit 125; } ;;
esac
`

// claudeStandIn works without a model: it says what it was told and its system prompt, lists the workspace's files and adds
// a line to each one it may change. Told a form for its answer, it ends as Claude Code does, with ANSWER in its last line.
// Given TRY_WRITE, file names one to a line, it tries to write only those instead, new ones too, where the group may write.
// The folders it makes are its own to write in.
// Given AGENT_SCRIPT, it runs that in the workspace after the changes. Given EARLIER_LINES, it prints them before the last line.
// Given LAST_LINE, it prints that as its last line, and ends with the status EXIT.
const claudeStandIn = `#!/bin/sh
[ "$1" != -p ] || { printf 'told: '; cat; echo '<end>'; }
for arg; do [ "$last" != --system-prompt ] || echo "system prompt: $arg<end>"; last=$arg; done
find . -type f | sort
if [ -z "$TRY_WRITE" ]; then
	find . -type f -perm -020 | while IFS= read -r file; do echo "Changed in the sandbox." >> "$file"; done
else
	printf '%s\n' "$TRY_WRITE" | while IFS= read -r file; do
		[ -n "$file" ] || continue
		if [ -e "$file" ]; then
			[ -z "$(find "$file" -perm -020)" ] || echo "Changed in the sandbox." >> "$file"
		else
			dir=$(dirname "$file")
			while [ ! -d "$dir" ]; do dir=$(dirname "$dir"); done
			[ -z "$(find "$dir" -maxdepth 0 -perm -020)" ] || {
				made=$(dirname "$file")
				mkdir -p "$made"
				while [ "$made" != "$dir" ]; do chmod g+w "$made"; made=$(dirname "$made"); done
				echo "Written in the sandbox." > "$file"
			}
		fi
	done
fi
last= form=
for arg; do
	[ "$last" != --model ] || echo "model: $arg"
	[ "$last" != --tools ] || echo "tools: $arg"
	[ "$last" != --effort ] || echo "effort: $arg"
	[ "$last" != --settings ] || echo "settings: $arg"
	[ "$last" != --json-schema ] || { form=1; echo "form: $arg"; echo "tries: $MAX_STRUCTURED_OUTPUT_RETRIES"; }
	last=$arg
done
[ -z "$form" ] || echo "{\"type\":\"result\",\"subtype\":\"success\"$ANSWER}"
[ -z "$AGENT_SCRIPT" ] || sh -c "$AGENT_SCRIPT"
[ -z "$EARLIER_LINES" ] || printf '%s\n' "$EARLIER_LINES"
[ -z "$LAST_LINE" ] || printf '%s\n' "$LAST_LINE"
exit ${EXIT:-0}
`

// TestMain makes this program the model proxy where podmanStandIn starts it as that: it accepts
// connections on the socket in PROXY_FOLDER until it is told to stop, which it records, and logs
// PROXY_LOG.
func TestMain(m *testing.M) {
	folder := os.Getenv("PROXY_FOLDER")
	if folder == "" {
		cache, err := os.MkdirTemp("", "hook-test-cache-")
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		act.SetHookGoCache(cache)
		code := m.Run()
		os.RemoveAll(cache)
		os.Exit(code)
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM)
	if _, err := net.Listen("unix", filepath.Join(strings.TrimSpace(folder), "model.sock")); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(os.Getenv("PROXY_LOG"))
	<-stop
	calls, err := os.OpenFile(os.Getenv("CALLS"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Fprintln(calls, proxyStopped)
}

const proxyStopped = "the model proxy stopped"

// jobLog is a job's log, which several programs write at the same time.
type jobLog struct {
	mu   sync.Mutex
	text bytes.Buffer
}

func (l *jobLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.text.Write(p)
}

// ghStandIn verifies an image's attestation only with the registry login, found where Docker's
// credentials file is, as gh does. It records each call.
const ghStandIn = `#!/bin/sh
echo "gh $1 $2 $3" >> "$CALLS"
[ "$(cat "$DOCKER_CONFIG/config.json")" = "$TOKEN" ] || { echo "Error: unauthorized" >&2; exit 1; }
`

// sudoStandIn refuses sudo, as on a machine it was removed from, unless SUDO_WORKS is set.
const sudoStandIn = `#!/bin/sh
[ -n "$SUDO_WORKS" ] || { echo "sudo: a password is required" >&2; exit 1; }
`

// dockerStandIn can't reach Docker, as on a machine it was stopped on, unless DOCKER_WORKS is set.
const dockerStandIn = `#!/bin/sh
[ -n "$DOCKER_WORKS" ] || { echo "failed to connect to the docker API" >&2; exit 1; }
`

// job is what a run of the act job left behind.
type job struct {
	calls     string // the external calls it made
	log       string
	code      int
	commit    string // the folder it unpacks the commit's files in
	workspace string // the agent's workspace
	upload    string // the folder of the files to upload
	kms       envelope.KMS
}

// run runs the act job in a checkout of loom's main that pins pinned, with stand-ins for podman,
// gh and Cloud KMS, after the prepare job packed trial's commit.
// change changes the job's environment first. It checks that nothing is left on the machine
// outside the job's folders: no login, no decrypted archive.
func run(t *testing.T, change map[string]string) job {
	t.Helper()
	return runStep(t, trial, nil, change)
}

// runStep is run for s, with more in the environment of the prepare job before it.
func runStep(t *testing.T, s step, more, change map[string]string) job {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 0)
	commit := t.TempDir()
	if s.parent != nil {
		if s.before != nil {
			gittest.Commit(t, commit, s.before)
		}
		gittest.Commit(t, commit, s.parent)
		gittest.Commit(t, commit, s.commit)
	} else if s.first {
		gittest.Commit(t, commit, s.commit)
	}
	if s.parent != nil || s.first {
		// As the checkout of a job has it: GitHub's repository is its origin.
		if out, err := exec.Command("git", "-C", commit, "remote", "add", "origin", "file://"+commit).CombinedOutput(); err != nil {
			t.Fatalf("git remote add: %v: %s", err, out)
		}
		if s.made != nil {
			s.made(commit)
		}
	}
	for name, content := range s.commit {
		path := filepath.Join(commit, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	loom, bin, artifact := t.TempDir(), t.TempDir(), t.TempDir()
	// Not in the test's own folder: a socket's path can't be longer than 107 bytes.
	machine, err := os.MkdirTemp(firstTmpDir, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(machine) })
	if err := os.MkdirAll(filepath.Join(loom, "config", "sandbox"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		filepath.Join(loom, "config", "sandbox", "agent-image"):        pinned + "\n",
		filepath.Join(loom, "config", "sandbox", "agent-image-other"):  otherPinned + "\n",
		filepath.Join(loom, "config", "sandbox", "agent-image-rust"):   rustPinned + "\n",
		filepath.Join(loom, "config", "sandbox", "prompt.md"):          prompt + "\n",
		filepath.Join(loom, "config", "sandbox", "prompt-findings.md"): findingsPrompt + "\n",
		filepath.Join(loom, "config", "sandbox", "prompt-answer.md"):   answerPrompt + "\n",
		filepath.Join(loom, "config", "sandbox", "prompt-tasks.md"):    tasksPrompt + "\n",
		filepath.Join(loom, "config", "sandbox", "trial.yaml"):         s.definition,
		filepath.Join(bin, "podman"):                                   podmanStandIn,
		filepath.Join(bin, "gh"):                                       ghStandIn,
		filepath.Join(bin, "claude"):                                   claudeStandIn,
		filepath.Join(bin, "sudo"):                                     sudoStandIn,
		filepath.Join(bin, "docker"):                                   dockerStandIn,
	} {
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	copyHook(t, loom)
	if !s.noConventions {
		text := cmp.Or(s.conventions, sampleConventions)
		if err := os.MkdirAll(filepath.Join(loom, "docs"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(loom, "docs", "conventions.md"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if name := more["STEP"]; name != "" { // a step that isn't trial
		if err := os.WriteFile(filepath.Join(loom, "config", "sandbox", name+".yaml"), []byte(s.definition), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	outputs := filepath.Join(t.TempDir(), "outputs")
	prepared := map[string]string{
		"STEP": "trial", "COMMIT_DIR": commit, "UPLOAD_DIR": artifact, "GITHUB_OUTPUT": outputs, "SIGNATURE_NEEDED": "false",
		"ARTIFACT_KEY": kms.Key, "GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	maps.Copy(prepared, more)
	var out jobLog
	if code := prepare.Main(loom, func(name string) string { return prepared[name] }, &out); code != 0 {
		if s.prepareFails {
			return job{code: code, log: out.text.String(), upload: artifact, kms: kms}
		}
		t.Fatalf("the prepare job failed:\n%s", out.text.String())
	}
	set, err := os.ReadFile(outputs)
	if err != nil {
		t.Fatal(err)
	}
	first, _, _ := strings.Cut(string(set), "\n")
	hash, ok := strings.CutPrefix(first, "workspace-sha256=")
	if !ok {
		t.Fatalf("the prepare job's outputs = %q", set)
	}
	record := filepath.Join(t.TempDir(), "calls")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CALLS", record)
	t.Setenv("TOKEN", token)
	t.Setenv("IMAGE", cmp.Or(imageOf(s), pinned))
	t.Setenv("SCRATCH", t.TempDir())
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TEST_PROGRAM", program)
	// Every place the job could leave a login.
	for _, name := range []string{"HOME", "TMPDIR", "XDG_RUNTIME_DIR"} {
		t.Setenv(name, machine)
	}
	j := job{commit: t.TempDir(), workspace: t.TempDir(), upload: t.TempDir(), kms: kms}
	env := map[string]string{
		"PACKAGES_READ_TOKEN":     token,
		"CLAUDE_CODE_OAUTH_TOKEN": model,
		"ARTIFACT_DIR":            artifact,
		"WORKSPACE_SHA256":        hash,
		"COMMIT_DIR":              j.commit,
		"WORKSPACE_DIR":           j.workspace,
		"UPLOAD_DIR":              j.upload,
		"WORKSPACE_GID":           strconv.Itoa(os.Getgid()),
		"RUNSC":                   "runsc",
		"ARTIFACT_KEY":            kms.Key,
		"GOOGLE_TOKEN":            kms.Token,
		"CLOUDKMS_API_URL":        kms.URL,
	}
	maps.Copy(env, change)
	out.text.Reset()
	j.code = act.Main(loom, func(name string) string { return env[name] }, &out)
	j.log = out.text.String()
	got, err := os.ReadFile(record)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	j.calls = string(got)
	left, err := os.ReadDir(machine)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) > 0 {
		t.Errorf("the job left %v on its machine", left)
	}
	if strings.Contains(j.calls, token) || strings.Contains(j.calls, model) {
		t.Errorf("a token is in a command's arguments:\n%s", j.calls)
	}
	if strings.Contains(j.log, model) {
		t.Errorf("the subscription token is in the log:\n%s", j.log)
	}
	return j
}

// wantRefusedMachine checks that the job failed with an error that says want, before it opened the
// workspace or called a program.
func wantRefusedMachine(t *testing.T, j job, want string) {
	t.Helper()
	if j.code == 0 {
		t.Errorf("the job succeeded:\n%s", j.log)
	}
	if !strings.Contains(j.log, "::error::"+want) {
		t.Errorf("the log lacks the error %q:\n%s", want, j.log)
	}
	if j.calls != "" {
		t.Errorf("the job went on:\n%s", j.calls)
	}
	if files, err := os.ReadDir(j.commit); err != nil || len(files) > 0 {
		t.Errorf("the job opened the workspace: %v, %v", files, err)
	}
}

// Scenario: Sudo is still there (spec agent-sandbox).
func TestSudoIsStillThere(t *testing.T) {
	t.Setenv("SUDO_WORKS", "yes")
	wantRefusedMachine(t, run(t, nil), "act: sudo is still available")
}

// Scenario: Docker is still there (spec agent-sandbox).
func TestDockerIsStillThere(t *testing.T) {
	t.Setenv("DOCKER_WORKS", "yes")
	wantRefusedMachine(t, run(t, nil), "act: Docker is still available")
}

// Scenario: The run's workspace (spec step-artifacts).
func TestTheRunsWorkspace(t *testing.T) {
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	name := filepath.Join(j.commit, "scripts", "run.sh")
	content, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != script || info.Mode().Perm() != 0o755 {
		t.Errorf("scripts/run.sh = %q, mode %o; want %q, mode 755", content, info.Mode().Perm(), script)
	}
}

// nothingUnpacked checks that the job failed with nothing in the commit's folder and no image pulled.
func nothingUnpacked(t *testing.T, j job) {
	t.Helper()
	if j.code == 0 {
		t.Error("the job succeeded")
	}
	if files, err := os.ReadDir(j.commit); err != nil || len(files) > 0 {
		t.Errorf("the job unpacked %v, %v", files, err)
	}
	if j.calls != "" {
		t.Errorf("the job went on to call:\n%s", j.calls)
	}
}

// Scenario: No key in the settings (spec organization-settings).
func TestNoKeyInTheSettings(t *testing.T) {
	wantRefusedMachine(t, run(t, map[string]string{"ARTIFACT_KEY": ""}), "ARTIFACT_KEY is missing")
}

// Scenario: Cloud KMS refuses to decrypt (spec step-artifacts).
func TestCloudKMSRefusesToDecrypt(t *testing.T) {
	const refusal = "Permission 'cloudkms.cryptoKeyVersions.useToDecrypt' denied on resource"
	j := run(t, map[string]string{"CLOUDKMS_API_URL": envelopetest.CloudKMS(t, refusal, 0).URL})
	nothingUnpacked(t, j)
	if !strings.Contains(j.log, refusal) || strings.Contains(j.log, envelopetest.Token) {
		t.Errorf("want Cloud KMS's message and no token in the log:\n%s", j.log)
	}
}

// Scenario: Not the files prepare packed (spec step-artifacts).
func TestNotTheFilesPreparePacked(t *testing.T) {
	recorded := strings.Repeat("0", 64)
	j := run(t, map[string]string{"WORKSPACE_SHA256": recorded})
	nothingUnpacked(t, j)
	if hashes := regexp.MustCompile("[0-9a-f]{64}").FindAllString(j.log, -1); len(hashes) != 2 || !strings.Contains(j.log, recorded) {
		t.Errorf("want prepare's SHA-256 %s and the files' own in the log:\n%s", recorded, j.log)
	}
}

// Scenario: The pinned image (spec agent-sandbox).
func TestPinnedImage(t *testing.T) {
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	order := regexp.MustCompile(`(?s)gh attestation verify oci://` + pinned + `\n.*podman pull [^\n]* ` + pinned + `\n.*podman run ` + pinned + `\n`)
	if !order.MatchString(j.calls) || strings.Count(j.calls, "podman run "+pinned) != 1 {
		t.Errorf("want the pinned image checked, then pulled, then run:\n%s", j.calls)
	}
}

// Scenario: A step that opens some files (spec agent-sandbox).
func TestStepThatOpensSomeFiles(t *testing.T) {
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	want := map[string]string{"README.md": readme, "notes/todo.txt": todo + "Changed in the sandbox.\n"}
	got := map[string]string{}
	err := fs.WalkDir(os.DirFS(j.workspace), ".", func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		data, err := os.ReadFile(filepath.Join(j.workspace, p))
		got[p] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(got, want) {
		t.Errorf("the workspace holds %q, want %q", got, want)
	}
	if found := strings.Fields(j.log); !slices.Contains(found, "./README.md") || !slices.Contains(found, "./notes/todo.txt") {
		t.Errorf("the log doesn't say which files the agent found:\n%s", j.log)
	}
}

// Scenarios: The agent works on its instructions, A step without an issue (spec agent-sandbox):
// Claude Code is told what the step's definition says and nothing else.
func TestAgentIsToldItsInstructions(t *testing.T) {
	wantTold(t, run(t, nil), instructions)
}

// Scenario: Loom's prompt (spec agent-sandbox).
func TestAgentGetsLoomsPrompt(t *testing.T) {
	j := run(t, nil)
	if j.code != 0 || !strings.Contains(j.log, "system prompt: "+prompt) {
		t.Errorf("exit code %d; want Claude Code to have the system prompt %q:\n%s", j.code, prompt, j.log)
	}
}

// Scenario: A step on an issue in another repo (spec agent-sandbox).
func TestAgentIsToldItsIssue(t *testing.T) {
	issue := githubtest.Issue{Title: "Count words", Body: "With `-w`.", Author: "ada"}
	j := runStep(t, trial, map[string]string{
		"REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, issue, map[string]string{"ada": "admin"}),
	}, nil)
	wantTold(t, j, instructions+"\n\nThe issue to work on, tunnel49/loom-e2e#7:\n\n# Count words\n\nWith `-w`.\n")
}

// Scenario: What the agent is told is in the log (spec agent-sandbox): all of it, where no line of it acts.
func TestLogShowsWhatTheAgentIsTold(t *testing.T) {
	issue := githubtest.Issue{Title: "Count words", Body: "::error::from the issue", Author: "ada"}
	j := runStep(t, factoryStep(map[string]string{"FACTORY.md": "It greets.\n"}), map[string]string{
		"REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, issue, map[string]string{"ada": "admin"}),
	}, nil)
	want := "What the agent is told:\n\n" + instructions + "\n\nAbout the repository, from its FACTORY.md:\n\nIt greets.\n\n" +
		"The issue to work on, tunnel49/loom-e2e#7:\n\n# Count words\n\n::error::from the issue\n"
	before, _, found := strings.Cut(j.log, want)
	if j.code != 0 || !found {
		t.Fatalf("exit code %d; want the log to hold %q:\n%s", j.code, want, j.log)
	}
	if !strings.Contains(before, "::stop-commands::") {
		t.Errorf("a line of the issue acts:\n%s", j.log)
	}
}

// factoryStep is trial, whose definition also opens FACTORY.md, for a commit that holds files too.
func factoryStep(files map[string]string) step {
	commit := maps.Clone(trial.commit)
	maps.Copy(commit, files)
	return step{definition: strings.Replace(trialFile, `"/README.md"`, `"/README.md", "/FACTORY.md"`, 1), commit: commit}
}

// Scenario: A repository with a FACTORY.md (spec agent-sandbox).
func TestAgentGetsFactoryMD(t *testing.T) {
	j := runStep(t, factoryStep(map[string]string{"FACTORY.md": "# Greet\n\nIt greets.\n"}), onGreetIssue(t), nil)
	wantTold(t, j, instructions+"\n\nAbout the repository, from its FACTORY.md:\n\n# Greet\n\nIt greets.\n\n"+toldGreetIssue)
}

// Scenario: A repository without a FACTORY.md (spec agent-sandbox).
func TestRepositoryWithoutFactoryMD(t *testing.T) {
	j := runStep(t, factoryStep(nil), onGreetIssue(t), nil)
	wantTold(t, j, instructions+"\n\n"+toldGreetIssue)
	if !strings.Contains(j.log, "The repository has no FACTORY.md") {
		t.Errorf("the log doesn't say that there is no FACTORY.md:\n%s", j.log)
	}
}

// Scenario: A step that doesn't open FACTORY.md (spec agent-sandbox).
func TestStepThatDoesntOpenFactoryMD(t *testing.T) {
	s := factoryStep(map[string]string{"FACTORY.md": "It greets.\n"})
	s.definition = trialFile
	j := runStep(t, s, nil, nil)
	wantTold(t, j, instructions)
	if strings.Contains(j.log, "FACTORY.md") {
		t.Errorf("the log names a file that the step doesn't open:\n%s", j.log)
	}
}

// wantTold checks that the job succeeded and Claude Code was told want and nothing else.
func wantTold(t *testing.T, j job, want string) {
	t.Helper()
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if !strings.Contains(j.log, "told: "+want+"<end>\n") {
		t.Errorf("Claude Code wasn't told %q alone:\n%s", want, j.log)
	}
}

// Scenario: The registry refuses the login (spec agent-sandbox).
func TestRegistryRefusesTheLogin(t *testing.T) {
	const refusal = "logging into \"ghcr.io\": invalid username/password: denied: denied"
	t.Setenv("LOGIN_REFUSAL", refusal)
	j := run(t, nil)
	if j.code == 0 {
		t.Error("the job succeeded")
	}
	if !strings.Contains(j.log, refusal) {
		t.Errorf("the log doesn't hold the registry's message %q:\n%s", refusal, j.log)
	}
	if strings.Contains(j.calls, "podman pull") {
		t.Errorf("an image was pulled:\n%s", j.calls)
	}
}

// Scenario: No registry token (spec agent-sandbox).
func TestNoRegistryToken(t *testing.T) {
	j := run(t, map[string]string{"PACKAGES_READ_TOKEN": ""})
	if j.code == 0 {
		t.Error("the job succeeded")
	}
	if !strings.Contains(j.log, "PACKAGES_READ_TOKEN") {
		t.Errorf("the log doesn't name the missing secret:\n%s", j.log)
	}
	if j.calls != "" {
		t.Errorf("the job called:\n%s", j.calls)
	}
}

// handedBack gives the patch that the job left to upload, as a later job of the run decrypts it, and
// checks that it isn't plaintext, and that nothing else is there but the agent's report, if it left one.
func handedBack(t *testing.T, j job) string {
	t.Helper()
	return handedBackAs(t, j, "patch.sealed")
}

// handedBackAs is handedBack for a file called name, which only a patch's report and texts may be beside.
func handedBackAs(t *testing.T, j job, name string) string {
	t.Helper()
	files, err := os.ReadDir(j.upload)
	if err != nil {
		t.Fatal(err)
	}
	if name == "patch.sealed" {
		files = slices.DeleteFunc(files, func(f os.DirEntry) bool {
			return f.Name() == "report.sealed" || f.Name() == "texts.sealed" || f.Name() == "tests.sealed"
		})
	}
	if len(files) != 1 || files[0].Name() != name {
		t.Fatalf("the job uploads %v, want %s alone", files, name)
	}
	return handedBackFile(t, j, name)
}

// handedBackFile decrypts the file called name of the job's upload and checks that it isn't plaintext.
func handedBackFile(t *testing.T, j job, name string) string {
	t.Helper()
	sealed, err := os.ReadFile(filepath.Join(j.upload, name))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, []byte("todo.txt")) || bytes.Contains(sealed, []byte("weight")) {
		t.Errorf("the upload is plaintext:\n%s", sealed)
	}
	p, err := envelope.Open(context.Background(), j.kms, sealed)
	if err != nil {
		t.Fatal(err)
	}
	return string(p)
}

// Scenario: The step's changes (spec step-artifacts).
func TestStepsChanges(t *testing.T) {
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	p := handedBack(t, j)
	if strings.Count(p, "diff --git ") != 1 || !strings.Contains(p, "\n+++ b/notes/todo.txt\n") || !strings.HasSuffix(p, "\n one thing\n+Changed in the sandbox.\n") {
		t.Errorf("want the line added to notes/todo.txt as the patch's only change:\n%s", p)
	}
}

// Case (spec step-artifacts, "The patch is made in a container of its own"): the image that makes
// the patch is pulled before the step's command runs, and its container starts after the command, when
// the model proxy has stopped too.
func TestPatchIsMadeAfterTheCommand(t *testing.T) {
	j := run(t, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	calls := strings.Split(strings.TrimSpace(j.calls), "\n")
	image, ok := strings.CutPrefix(calls[len(calls)-1], "podman run ")
	if !ok || image == pinned || calls[len(calls)-2] != proxyStopped || calls[len(calls)-3] != "podman run "+pinned || !slices.Contains(calls[:len(calls)-3], "podman pull "+image) {
		t.Errorf("want another image than the agent's pulled first and run last, after the model proxy stopped:\n%s", j.calls)
	}
}

// Scenario: The patch can't be made (spec step-artifacts).
func TestPatchCantBeMade(t *testing.T) {
	const reason = "the agent made src/.git; no patch is made"
	t.Setenv("PATCH_FAILURE", reason)
	j := run(t, nil)
	if j.code == 0 {
		t.Error("the job succeeded")
	}
	if !strings.Contains(j.log, reason) || !strings.Contains(j.log, "::error::making the patch: exit status 3") {
		t.Errorf("want the container's reason and that no patch was made in the log:\n%s", j.log)
	}
	if files, err := os.ReadDir(j.upload); err != nil || len(files) > 0 {
		t.Errorf("the job uploads %v, %v", files, err)
	}
}

// inContainers runs the act job with its containers for real: rootless Podman, gVisor's runsc, the
// agent's image with the pinned Claude Code, and the model proxy, in front of a stand-in for Anthropic
// that answers with handler. Without LOOM_RUNSC and LOOM_WORKSPACE_GID the test is skipped, unless
// LOOM_CONTAINER_TESTS is set, as in ci, where it fails.
func inContainers(t *testing.T, handler http.HandlerFunc) (job, *modelproxytest.Anthropic) {
	t.Helper()
	return stepInContainers(t, trial, nil, handler)
}

// stepInContainers is inContainers for s, with more in the environment of the prepare job before it.
func stepInContainers(t *testing.T, s step, more map[string]string, handler http.HandlerFunc) (job, *modelproxytest.Anthropic) {
	t.Helper()
	return stepInContainersWith(t, s, more, nil, handler)
}

// stepInContainersWith is stepInContainers with change in the environment of the act job, as runStep takes it.
func stepInContainersWith(t *testing.T, s step, more, change map[string]string, handler http.HandlerFunc) (job, *modelproxytest.Anthropic) {
	t.Helper()
	runsc, gid := os.Getenv("LOOM_RUNSC"), os.Getenv("LOOM_WORKSPACE_GID")
	if runsc == "" || gid == "" {
		if os.Getenv("LOOM_CONTAINER_TESTS") != "" {
			t.Fatal("LOOM_CONTAINER_TESTS is set but LOOM_WORKSPACE_GID or LOOM_RUNSC is not")
		}
		t.Skip("no gVisor set up: LOOM_WORKSPACE_GID and LOOM_RUNSC are not set")
	}
	podman, err := exec.LookPath("podman")
	if err != nil {
		t.Fatal(err)
	}
	if imageOf(s) == rustPinned {
		t.Setenv("CONTAINER_IMAGE", containertest.RustImage(t))
	} else {
		t.Setenv("CONTAINER_IMAGE", containertest.AgentImage(t))
	}
	t.Setenv("REAL_PODMAN", podman)
	t.Setenv("REAL_HOME", os.Getenv("HOME"))
	t.Setenv("REAL_XDG_RUNTIME_DIR", os.Getenv("XDG_RUNTIME_DIR"))
	a := modelproxytest.New(t, "api.anthropic.com", handler)
	env := map[string]string{"RUNSC": runsc, "WORKSPACE_GID": gid, "ANTHROPIC_ADDRESS": a.Addr, "ANTHROPIC_CA": a.CA}
	maps.Copy(env, change)
	j := runStep(t, s, more, env)
	// A folder the agent made is its user's, so this one can't remove what is in it.
	t.Cleanup(func() {
		cmd := exec.Command(podman, "unshare", "chown", "-R", "0:0", j.workspace)
		cmd.Env = append(os.Environ(), "HOME="+os.Getenv("REAL_HOME"), "XDG_RUNTIME_DIR="+os.Getenv("REAL_XDG_RUNTIME_DIR"), "TMPDIR=")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("taking over the workspace: %v: %s", err, out)
		}
	})
	return j, a
}

// Scenarios: The agent works on its instructions, Loom's prompt, A step that opens some files (spec
// agent-sandbox), The step's changes, The agent's report is handed on (spec step-artifacts), The step's command asks the model (spec
// model-proxy), in the containers for real. What the agent could read of its environment is in the
// log, where run looks for the token.
func TestStepInItsContainer(t *testing.T) {
	j, a := inContainers(t, modelproxytest.Model("The notes have another line.",
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "env; find . -type f | sort"}},
		modelproxytest.ToolCall{Name: "Read", Input: map[string]any{"file_path": "/workspace/notes/todo.txt"}},
		modelproxytest.ToolCall{Name: "Edit", Input: map[string]any{
			"file_path": "/workspace/notes/todo.txt", "old_string": "one thing", "new_string": "one thing\nanother thing"}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if p := handedBack(t, j); strings.Count(p, "diff --git ") != 1 || !strings.Contains(p, "\n+++ b/notes/todo.txt\n") || !strings.HasSuffix(p, "\n one thing\n+another thing\n") {
		t.Errorf("want the line added to notes/todo.txt as the patch's only change:\n%s", p)
	}
	if got := handedBackFile(t, j, "report.sealed"); got != "The notes have another line." {
		t.Errorf("the agent's report = %q", got)
	}
	// Each is a line of JSON.
	for what, text := range map[string]string{
		"all the files it found": `./README.md\n./notes/todo.txt"`,
		"its change":             `"new_string":"one thing\nanother thing"`,
		"its last message":       "The notes have another line.",
	} {
		if !strings.Contains(j.log, text) {
			t.Errorf("the log lacks %s, %q:\n%s", what, text, j.log)
		}
	}
	got := a.Requests()
	if len(got) != 4 || !strings.Contains(got[0].Text, instructions) {
		t.Errorf("Anthropic got %d requests, want 4, the first with the instructions", len(got))
	}
	for _, r := range got {
		// Each of these is in what the pinned Claude Code sends when it isn't told otherwise.
		for _, own := range []string{"# Harness", "# Git", "Co-Authored-By"} {
			if strings.Contains(r.Text, own) {
				t.Errorf("the model got instructions of Claude Code's own, %q", own)
			}
		}
		if !strings.Contains(r.Text, prompt) {
			t.Errorf("the model didn't get loom's prompt, %q", prompt)
		}
		if r.Header.Get("Authorization") != "Bearer "+model {
			t.Errorf("Anthropic got a request with the credential %q, want the subscription token", r.Header.Get("Authorization"))
		}
	}
}

// Scenario: A long discussion (spec agent-sandbox), in the containers for real: what the agent is told is longer than
// the 128 KiB that one argument of a command can hold on Linux, and all of it reaches the model.
func TestTheAgentIsToldMoreThanAnArgumentHolds(t *testing.T) {
	issue := githubtest.Issue{Title: "Count words", Body: strings.Repeat("Count every word. ", 10_000) + "The last word.", Author: "ada"}
	j, a := stepInContainers(t, trial, map[string]string{
		"REPOSITORY": "tunnel49/loom-e2e", "ISSUE": "7", "GITHUB_REPOSITORY": "tunnel49/loom", "GH_TOKEN": githubtest.Token,
		"GITHUB_API_URL": githubtest.GitHub(t, issue, map[string]string{"ada": "admin"}),
	}, modelproxytest.Model("Read."))
	if j.code != 0 {
		t.Fatalf("exit code %d", j.code)
	}
	got := a.Requests()
	if len(got) != 1 || !strings.Contains(got[0].Text, instructions) || !strings.Contains(got[0].Text, issue.Body) {
		t.Errorf("want one request, not %d, with the instructions and all of the issue", len(got))
	}
}

// Scenarios: A repository with a FACTORY.md, A repository with CLAUDE.md files (spec agent-sandbox), in
// the containers for real.
func TestOnlyFactoryMDReachesTheModel(t *testing.T) {
	s := factoryStep(map[string]string{"FACTORY.md": "It greets.\n", "CLAUDE.md": "Open a pull request.\n", "notes/CLAUDE.md": "Write a proposal.\n"})
	s.definition = strings.Replace(s.definition, `"/README.md"`, `"/README.md", "CLAUDE.md"`, 1)
	j, a := stepInContainers(t, s, nil, modelproxytest.Model("Read.",
		modelproxytest.ToolCall{Name: "Read", Input: map[string]any{"file_path": "/workspace/notes/todo.txt"}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "find . -name CLAUDE.md | sort"}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	got := a.Requests()
	if len(got) != 3 || !strings.Contains(got[2].Text, `./CLAUDE.md\n./notes/CLAUDE.md`) {
		t.Fatalf("want 3 requests, not %d, the last with both CLAUDE.md files in the workspace:\n%s", len(got), j.log)
	}
	for _, r := range got {
		if !strings.Contains(r.Text, "It greets.") {
			t.Error("the model didn't get the text of FACTORY.md")
		}
		for _, text := range []string{"Open a pull request.", "Write a proposal."} {
			if strings.Contains(r.Text, text) {
				t.Errorf("the model got a CLAUDE.md's text, %q", text)
			}
		}
	}
}

// Scenario: An agent that never finishes (spec agent-sandbox), in the containers for real.
func TestAgentThatNeverFinishes(t *testing.T) {
	again := modelproxytest.ToolCall{Name: "Read", Input: map[string]any{"file_path": "/workspace/README.md"}}
	j, a := inContainers(t, modelproxytest.Model("Done at last.", slices.Repeat([]modelproxytest.ToolCall{again}, 200)...))
	if j.code == 0 {
		t.Error("the job succeeded")
	}
	if n := len(a.Requests()); n != 120 || !strings.Contains(j.log, "Reached maximum number of turns (120)") {
		t.Errorf("want the agent stopped after 120 requests, not %d, and the log to say so:\n%s", n, j.log)
	}
	if files, err := os.ReadDir(j.upload); err != nil || len(files) > 0 {
		t.Errorf("the job uploads %v, %v", files, err)
	}
}

// Scenario: A command that hangs (spec agent-sandbox), in the containers for real. The command would
// change the notes if it were waited for.
func TestCommandThatHangs(t *testing.T) {
	j, a := inContainers(t, modelproxytest.Model("Done.",
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "sleep 30; echo late >> notes/todo.txt", "timeout": 2000}},
		modelproxytest.ToolCall{Name: "Bash", Input: map[string]any{"command": "echo next >> notes/todo.txt"}},
	))
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if p := handedBack(t, j); !strings.HasSuffix(p, "\n one thing\n+next\n") {
		t.Errorf("want only the next command's change in the patch, with the first one stopped:\n%s", p)
	}
	if got := a.Requests(); len(got) != 3 || !strings.Contains(got[1].Text, "Command timed out after 2s") {
		t.Errorf("the agent wasn't told that its command was stopped:\n%s", j.log)
	}
}

// Scenario: Anthropic refuses the token (spec model-proxy), in the containers for real.
func TestAnthropicRefusesTheToken(t *testing.T) {
	const refusal = "Invalid bearer token"
	j, _ := inContainers(t, func(w http.ResponseWriter, _ *http.Request) { http.Error(w, refusal, http.StatusUnauthorized) })
	if j.code == 0 {
		t.Error("the job succeeded")
	}
	if !strings.Contains(j.log, refusal) || !strings.Contains(j.log, "::error::act: the step's command: ") {
		t.Errorf("want Anthropic's message and that the command failed in the log:\n%s", j.log)
	}
	if files, err := os.ReadDir(j.upload); err != nil || len(files) > 0 {
		t.Errorf("the job uploads %v, %v", files, err)
	}
}

// Scenarios: An answer the model refused to give, A large file (spec model-proxy), in the containers for
// real: the requests Claude Code sends then reach Anthropic.
func TestClaudeCodesLessCommonRequests(t *testing.T) {
	refusal := func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "text/event-stream")
		io.WriteString(w, `event: message_start
data: {"type":"message_start","message":{"id":"refused","type":"message","role":"assistant","model":"stand-in","content":[],"usage":{"input_tokens":1,"output_tokens":1}}}

event: message_delta
data: {"type":"message_delta","delta":{"stop_reason":"refusal","stop_details":{"type":"refusal","category":"cyber"}},"usage":{"output_tokens":1}}

event: message_stop
data: {"type":"message_stop"}

`)
	}
	large := step{definition: trialFile, commit: map[string]string{"README.md": strings.Repeat("some words on a line of text\n", 6000), "notes/todo.txt": todo}}
	read := modelproxytest.ToolCall{Name: "Read", Input: map[string]any{"file_path": "/workspace/README.md"}}
	for name, c := range map[string]struct {
		step    step
		refused int32 // how many answers the model refuses to give first
		calls   []modelproxytest.ToolCall
	}{
		"a refused answer": {step: trial, refused: 1},
		"a large file":     {step: large, calls: []modelproxytest.ToolCall{read}},
	} {
		t.Run(name, func(t *testing.T) {
			var requests atomic.Int32
			model := modelproxytest.Model("Done.", c.calls...)
			j, _ := stepInContainers(t, c.step, nil, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case strings.Contains(r.URL.Path, "count_tokens"):
					io.WriteString(w, `{"input_tokens":50000}`)
				case requests.Add(1) <= c.refused:
					refusal(w)
				default:
					model(w, r)
				}
			})
			if j.code != 0 {
				t.Errorf("exit code %d", j.code)
			}
			if t.Failed() || strings.Contains(j.log, "refused: ") {
				t.Errorf("want every request forwarded:\n%s", j.log)
			}
		})
	}
}

// Scenario: The job has no token (spec model-proxy).
func TestJobHasNoToken(t *testing.T) {
	j := run(t, map[string]string{"CLAUDE_CODE_OAUTH_TOKEN": ""})
	if j.code == 0 {
		t.Error("the job succeeded")
	}
	if !slices.ContainsFunc(acted(j.log), func(line string) bool {
		return strings.HasPrefix(line, "::error::") && strings.Contains(line, "CLAUDE_CODE_OAUTH_TOKEN")
	}) {
		t.Errorf("no error names the missing secret:\n%s", j.log)
	}
	if strings.Contains(j.calls, "podman run ") {
		t.Errorf("a container started:\n%s", j.calls)
	}
}

// Scenario: Cloud KMS refuses before the agent starts (spec step-artifacts).
func TestCloudKMSRefusesToEncryptThePatch(t *testing.T) {
	const refusal = "Permission 'cloudkms.cryptoKeyVersions.useToEncrypt' denied on resource"
	// It has decrypted the commit, the definition, the issue and the object format before.
	j := run(t, map[string]string{"CLOUDKMS_API_URL": envelopetest.CloudKMS(t, refusal, 4).URL})
	if j.code == 0 {
		t.Error("the job succeeded")
	}
	if strings.Contains(j.calls, "podman run ") {
		t.Errorf("the agent started:\n%s", j.calls)
	}
	if !strings.Contains(j.log, refusal) || strings.Contains(j.log, envelopetest.Token) {
		t.Errorf("want Cloud KMS's message and no token in the log:\n%s", j.log)
	}
	if files, err := os.ReadDir(j.upload); err != nil || len(files) > 0 {
		t.Errorf("the job uploads %v, %v", files, err)
	}
}

// Scenario: The command fails (spec agent-sandbox).
func TestCommandFails(t *testing.T) {
	const output = "sh: ./notes/todo.txt: Permission denied"
	t.Setenv("COMMAND_FAILURE", output)
	j := run(t, nil)
	if j.code == 0 {
		t.Error("the job succeeded")
	}
	if !strings.Contains(j.log, output) || !strings.Contains(j.log, "::error::act: the step's command: exit status 3") {
		t.Errorf("want the command's output and that it failed in the log:\n%s", j.log)
	}
	if !strings.HasSuffix(j.calls, "podman run "+pinned+"\n"+proxyStopped+"\n") {
		t.Errorf("want the model proxy stopped and no container after the command's:\n%s", j.calls)
	}
	if files, err := os.ReadDir(j.upload); err != nil || len(files) > 0 {
		t.Errorf("the job uploads %v, %v", files, err)
	}
}

// commandForms are the two ways to write a workflow command: ::name …::data at the start of a line,
// and ##[name …]data anywhere in it.
var commandForms = regexp.MustCompile(`^\s*::([^ :]+)(?: .*?)?::(.*)|##\[([^ \]]+)[^\]]*\](.*)`)

// acted gives the lines of a job's log that GitHub's runner acts on as workflow commands, as its
// ActionCommandManager (github.com/actions/runner) reads them: after ::stop-commands::<token>, none
// until ::<token>::.
func acted(log string) []string {
	var lines []string
	token := ""
	for line := range strings.SplitSeq(log, "\n") {
		m := commandForms.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		name, data := m[1]+m[3], m[2]+m[4]
		switch {
		case token != "" && name != token:
			continue
		case token != "":
			token = ""
		case name == "stop-commands":
			token = data
		}
		lines = append(lines, line)
	}
	return lines
}

// Scenario: The agent prints a workflow command (spec step-artifacts).
func TestAgentPrintsAWorkflowCommand(t *testing.T) {
	const output = "::error::not the job's\n  ::add-mask::a\nold form: ##[error]not the job's\n::stop-commands::mine\n"
	t.Setenv("COMMAND_FAILURE", output)
	j := run(t, nil)
	if !strings.Contains(j.log, output) {
		t.Errorf("want the command's output as printed in the log:\n%s", j.log)
	}
	for _, line := range acted(j.log) {
		if strings.Contains(output, line+"\n") {
			t.Errorf("the runner acts on the agent's line %q", line)
		}
	}
}

// Scenario: The job fails after the agent's output (spec step-artifacts).
func TestJobFailsAfterTheAgentsOutput(t *testing.T) {
	t.Setenv("COMMAND_FAILURE", "an unfinished line")
	j := run(t, nil)
	if want := "::error::act: the step's command: exit status 3"; !slices.Contains(acted(j.log), want) {
		t.Errorf("the runner doesn't act on the job's %q:\n%s", want, j.log)
	}
}

// Scenario: The agent makes a folder named like a workflow command (spec step-artifacts).
func TestAgentMakesAFolderNamedLikeAWorkflowCommand(t *testing.T) {
	const command = "::error::not the job's"
	t.Setenv("PATCH_FAILURE", "the agent made notes\n"+command+"/.git; no patch is made")
	j := run(t, nil)
	if !strings.Contains(j.log, command) {
		t.Errorf("want the folder's name in the log:\n%s", j.log)
	}
	for _, line := range acted(j.log) {
		if strings.HasPrefix(line, command) {
			t.Errorf("the runner acts on the folder's name %q", line)
		}
	}
}

// Scenario: The model proxy logs a workflow command (spec step-artifacts).
func TestModelProxyLogsAWorkflowCommand(t *testing.T) {
	const line = "model proxy: POST /##[error]not-the-job's 403"
	t.Setenv("PROXY_LOG", line)
	j := run(t, nil)
	if !strings.Contains(j.log, line+"\n") {
		t.Errorf("want the proxy's log in the job's:\n%s", j.log)
	}
	if slices.Contains(acted(j.log), line) {
		t.Errorf("the runner acts on the proxy's line %q", line)
	}
}

// Case (spec step-artifacts, "The containers' output is only text in the job's log"): two runs don't
// share the token that ends the text, so an agent can't know it.
func TestTokenIsTheRunsOwn(t *testing.T) {
	first, second := acted(run(t, nil).log), acted(run(t, nil).log)
	if len(first) != 2 || len(second) != 2 || first[0] == second[0] {
		t.Errorf("want one stop and its end, with another token each run: %q, %q", first, second)
	}
}

// Case 1.4 (spec agent-sandbox, "The pinned image"): the pin on main names loom's agent image by
// its digest.
func TestPin(t *testing.T) {
	pin, err := os.ReadFile(filepath.Join("..", "..", "config", "sandbox", "agent-image"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^ghcr\.io/tunnel49/loom/agent@sha256:[0-9a-f]{64}\n$`).Match(pin) {
		t.Errorf("config/sandbox/agent-image = %q, want loom's agent image by digest", pin)
	}
}

// copyHook puts the source of the hook program in the checkout of loom that the job builds it from, which holds only what
// the tests write there: the program and its packages, and a module of their own.
func copyHook(t *testing.T, loom string) {
	t.Helper()
	root := filepath.Join("..", "..")
	if err := os.WriteFile(filepath.Join(loom, "go.mod"), []byte("module github.com/tunnel49/loom\n\ngo 1.21\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"cmd/testhook", "internal/testhook", "internal/untestedlines"} {
		if err := os.MkdirAll(filepath.Join(loom, dir), 0o755); err != nil {
			t.Fatal(err)
		}
		files, err := filepath.Glob(filepath.Join(root, dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			data, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(loom, dir, filepath.Base(f)), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// Scenario: A definition that names no image (spec sandbox-definition).
func TestADefinitionThatNamesNoImage(t *testing.T) {
	j := run(t, nil)
	if j.code != 0 || !strings.Contains(j.calls, "podman run "+pinned+"\n") || strings.Contains(j.calls, otherPinned) {
		t.Errorf("exit code %d, want the image of agent-image run:\n%s", j.code, j.calls)
	}
}

// Scenario: A definition that names its image (spec sandbox-definition).
func TestADefinitionThatNamesItsImage(t *testing.T) {
	s := trial
	s.definition += "image: agent-image-other\n"
	j := runStep(t, s, nil, nil)
	if j.code != 0 {
		t.Fatalf("exit code %d:\n%s", j.code, j.log)
	}
	if !strings.Contains(j.calls, "podman run "+otherPinned+"\n") || strings.Contains(j.calls, pinned) {
		t.Errorf("want only the other image checked, pulled and run:\n%s", j.calls)
	}
	order := regexp.MustCompile(`(?s)gh attestation verify oci://` + otherPinned + `\n.*podman pull [^\n]* ` + otherPinned + `\n.*podman run ` + otherPinned + `\n`)
	if !order.MatchString(j.calls) {
		t.Errorf("want the other image checked, then pulled, then run:\n%s", j.calls)
	}
}
