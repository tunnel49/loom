package act_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/act"
)

const (
	token  = "a-registry-token"
	pinned = "ghcr.io/tunnel49/loom/agent@sha256:1111111111111111111111111111111111111111111111111111111111111111"
)

// podmanStandIn logs in with the token on standard input, as podman does, unless LOGIN_REFUSAL
// makes the registry refuse it, and pulls only with that login. It records each call.
const podmanStandIn = `#!/bin/sh
echo "podman $*" >> "$CALLS"
cmd=$1; shift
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

// run runs the act job in a checkout of loom's main that pins pinned, with stand-ins for podman
// and gh. It gives the external calls, the job's log and its exit code, and checks that no login
// is left on the machine.
func run(t *testing.T, registryToken string) (calls, log string, code int) {
	t.Helper()
	loom, bin, machine := t.TempDir(), t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(loom, "config", "sandbox"), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		filepath.Join(loom, "config", "sandbox", "agent-image"): pinned + "\n",
		filepath.Join(bin, "podman"):                            podmanStandIn,
		filepath.Join(bin, "gh"):                                ghStandIn,
	} {
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	record := filepath.Join(t.TempDir(), "calls")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CALLS", record)
	t.Setenv("TOKEN", token)
	// Every place the job could leave a login.
	for _, name := range []string{"HOME", "TMPDIR", "XDG_RUNTIME_DIR"} {
		t.Setenv(name, machine)
	}
	env := map[string]string{"PACKAGES_READ_TOKEN": registryToken}
	var out bytes.Buffer
	code = act.Main(loom, func(name string) string { return env[name] }, &out)
	got, err := os.ReadFile(record)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	left, err := os.ReadDir(machine)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) > 0 {
		t.Errorf("the job left %v on its machine", left)
	}
	if strings.Contains(string(got), token) {
		t.Errorf("the token is in a command's arguments:\n%s", got)
	}
	return string(got), out.String(), code
}

// Scenario: The pinned image (spec agent-sandbox).
func TestPinnedImage(t *testing.T) {
	calls, log, code := run(t, token)
	if code != 0 {
		t.Fatalf("exit code %d:\n%s", code, log)
	}
	verify := strings.Index(calls, "gh attestation verify oci://"+pinned+"\n")
	pull := strings.Index(calls, "podman pull ")
	if verify < 0 || pull < verify || !strings.HasSuffix(calls, " "+pinned+"\n") {
		t.Errorf("want the pinned image checked, then pulled:\n%s", calls)
	}
}

// Scenario: The registry refuses the login (spec agent-sandbox).
func TestRegistryRefusesTheLogin(t *testing.T) {
	const refusal = "logging into \"ghcr.io\": invalid username/password: denied: denied"
	t.Setenv("LOGIN_REFUSAL", refusal)
	calls, log, code := run(t, token)
	if code == 0 {
		t.Error("the job succeeded")
	}
	if !strings.Contains(log, refusal) {
		t.Errorf("the log doesn't hold the registry's message %q:\n%s", refusal, log)
	}
	if strings.Contains(calls, "podman pull") {
		t.Errorf("an image was pulled:\n%s", calls)
	}
}

// Scenario: No registry token (spec agent-sandbox).
func TestNoRegistryToken(t *testing.T) {
	calls, log, code := run(t, "")
	if code == 0 {
		t.Error("the job succeeded")
	}
	if !strings.Contains(log, "PACKAGES_READ_TOKEN") {
		t.Errorf("the log doesn't name the missing secret:\n%s", log)
	}
	if calls != "" {
		t.Errorf("the job called:\n%s", calls)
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
