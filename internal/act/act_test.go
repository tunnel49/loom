package act_test

import (
	"bytes"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/act"
	"github.com/tunnel49/loom/internal/envelope/envelopetest"
	"github.com/tunnel49/loom/internal/prepare"
)

const (
	script = "echo hi\n"
	readme = "read me\n"
	todo   = "one thing\n"
	token  = "a-registry-token"
	pinned = "ghcr.io/tunnel49/loom/agent@sha256:1111111111111111111111111111111111111111111111111111111111111111"

	definition = `
permissions:
  readable: ["/README.md"]
  writable: ["/notes/todo.txt"]
`
)

// podmanStandIn logs in with the token on standard input, as podman does, unless LOGIN_REFUSAL
// makes the registry refuse it, and pulls only with that login. It runs a command in the workspace
// bound at /workspace, with no container around it, or fails with COMMAND_FAILURE as the command's
// output. It records each call.
const podmanStandIn = `#!/bin/sh
cmd=$1; shift
if [ "$cmd" = run ]; then
	while [ "$1" != "$IMAGE" ]; do
		case "$1" in type=bind,src=*,dst=/workspace)
			dir=${1#type=bind,src=}
			cd "${dir%,dst=/workspace}" || exit 125 ;;
		esac
		shift
	done
	echo "podman run $1" >> "$CALLS"
	shift
	[ -z "$COMMAND_FAILURE" ] || { echo "$COMMAND_FAILURE"; exit 3; }
	exec "$@"
fi
echo "podman $cmd $*" >> "$CALLS"
while [ $# -gt 0 ]; do
	case "$1" in
	--authfile) auth=$2; shift ;;
	--password-stdin) password=$(cat) ;;
	esac
	shift
done
case "$cmd" in
login)
	[ -z "$LOGIN_REFUSAL" ] || { echo "Error: $LOGIN_REFUSAL" >&2; exit 125; }
	printf %s "$password" > "$auth" ;;
pull)
	[ "$(cat "$auth")" = "$TOKEN" ] || { echo "Error: unauthorized" >&2; exit 125; } ;;
esac
`

// ghStandIn verifies an image's attestation only with the registry login, found where Docker's
// credentials file is, as gh does. It records each call.
const ghStandIn = `#!/bin/sh
echo "gh $1 $2 $3" >> "$CALLS"
[ "$(cat "$DOCKER_CONFIG/config.json")" = "$TOKEN" ] || { echo "Error: unauthorized" >&2; exit 1; }
`

// job is what a run of the act job left behind.
type job struct {
	calls     string // the external calls it made
	log       string
	code      int
	commit    string // the folder it unpacks the commit's files in
	workspace string // the agent's workspace
}

// run runs the act job in a checkout of loom's main that pins pinned, with stand-ins for podman,
// gh and Cloud KMS, after the prepare job packed a commit with three files, for a step that makes
// README.md readable, notes/todo.txt writable and leaves scripts/run.sh hidden.
// change changes the job's environment first. It checks that nothing is left on the machine
// outside the job's folders: no login, no decrypted archive.
func run(t *testing.T, change map[string]string) job {
	t.Helper()
	kms := envelopetest.CloudKMS(t, "", 0)
	commit := t.TempDir()
	for _, name := range []string{"notes", "scripts"} {
		if err := os.Mkdir(filepath.Join(commit, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	loom, bin, machine, artifact := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(loom, "config", "sandbox"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		filepath.Join(commit, "README.md"):                       readme,
		filepath.Join(commit, "notes", "todo.txt"):               todo,
		filepath.Join(commit, "scripts", "run.sh"):               script,
		filepath.Join(loom, "config", "sandbox", "agent-image"):  pinned + "\n",
		filepath.Join(loom, "config", "sandbox", "artifact-key"): envelopetest.Key + "\n",
		filepath.Join(loom, "config", "sandbox", "trial.yaml"):   definition,
		filepath.Join(bin, "podman"):                             podmanStandIn,
		filepath.Join(bin, "gh"):                                 ghStandIn,
	} {
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	outputs := filepath.Join(t.TempDir(), "outputs")
	prepared := map[string]string{
		"STEP": "trial", "COMMIT_DIR": commit, "UPLOAD_DIR": artifact, "GITHUB_OUTPUT": outputs,
		"GOOGLE_TOKEN": kms.Token, "CLOUDKMS_API_URL": kms.URL,
	}
	var out bytes.Buffer
	if code := prepare.Main(loom, func(name string) string { return prepared[name] }, &out); code != 0 {
		t.Fatalf("the prepare job failed:\n%s", out.String())
	}
	set, err := os.ReadFile(outputs)
	if err != nil {
		t.Fatal(err)
	}
	hash, ok := strings.CutPrefix(strings.TrimSpace(string(set)), "workspace-sha256=")
	if !ok {
		t.Fatalf("the prepare job's outputs = %q", set)
	}
	record := filepath.Join(t.TempDir(), "calls")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CALLS", record)
	t.Setenv("TOKEN", token)
	t.Setenv("IMAGE", pinned)
	// Every place the job could leave a login.
	for _, name := range []string{"HOME", "TMPDIR", "XDG_RUNTIME_DIR"} {
		t.Setenv(name, machine)
	}
	j := job{commit: t.TempDir(), workspace: t.TempDir()}
	env := map[string]string{
		"PACKAGES_READ_TOKEN": token,
		"ARTIFACT_DIR":        artifact,
		"WORKSPACE_SHA256":    hash,
		"COMMIT_DIR":          j.commit,
		"WORKSPACE_DIR":       j.workspace,
		"WORKSPACE_GID":       strconv.Itoa(os.Getgid()),
		"RUNSC":               "runsc",
		"GOOGLE_TOKEN":        kms.Token,
		"CLOUDKMS_API_URL":    kms.URL,
	}
	maps.Copy(env, change)
	out.Reset()
	j.code = act.Main(loom, func(name string) string { return env[name] }, &out)
	j.log = out.String()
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
	if strings.Contains(j.calls, token) {
		t.Errorf("the token is in a command's arguments:\n%s", j.calls)
	}
	return j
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
	verify := strings.Index(j.calls, "gh attestation verify oci://"+pinned+"\n")
	pull := strings.Index(j.calls, "podman pull ")
	if verify < 0 || pull < verify || !strings.HasSuffix(j.calls, " "+pinned+"\npodman run "+pinned+"\n") {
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
		t.Errorf("the log doesn't say which files the command found:\n%s", j.log)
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
