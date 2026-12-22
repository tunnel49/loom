package container_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/loom/internal/container"
)

const (
	digest       = "sha256:66f331267a0d286390f2d6e73fe5ea22a4fccba6e214a7866b380e199ca48e47"
	builtImage   = "ghcr.io/tunnel49/loom/agent@" + digest
	loom         = "tunnel49/loom"
	mainBranch   = "refs/heads/main"
	loomWorkflow = "tunnel49/loom/.github/workflows/agent-image.yaml"
)

// provenance is what an image's attestation names; the zero value is an image without one.
type provenance struct{ repo, ref, workflow string }

// ghStandIn answers `gh attestation verify oci://<image> --repo … --signer-workflow …
// --source-ref …` as gh does: it succeeds only when the image has an attestation and every flag
// given agrees with it. GH_REFUSAL makes it fail with that message instead.
const ghStandIn = `#!/bin/sh
refuse() { echo "Error: $1" >&2; exit 1; }
[ -z "$GH_REFUSAL" ] || refuse "$GH_REFUSAL"
[ "$1 $2 $3" = "attestation verify oci://$PROVENANCE_IMAGE" ] || refuse "unexpected call: $*"
shift 3
[ -n "$PROVENANCE_REPO" ] || refuse "no attestations found"
while [ $# -gt 0 ]; do
	case "$1" in
	--repo) [ "$2" = "$PROVENANCE_REPO" ] || refuse "expected SourceRepositoryURI to be $2" ;;
	--signer-workflow) [ "$2" = "$PROVENANCE_WORKFLOW" ] || refuse "expected SAN to match $2" ;;
	--source-ref) [ "$2" = "$PROVENANCE_REF" ] || refuse "expected SourceRepositoryRef to be $2" ;;
	*) refuse "unknown flag: $1" ;;
	esac
	shift 2
done
`

// podmanStandIn records its arguments, one call per line.
const podmanStandIn = `#!/bin/sh
echo "$*" >> "$PODMAN_CALLS"
`

// pullWith pulls builtImage as an agent's image, with stand-ins for gh, which knows p as the
// image's provenance, and podman. It gives podman's calls, the output and Pull's error.
func pullWith(t *testing.T, p provenance) (calls, out string, err error) {
	t.Helper()
	bin := t.TempDir()
	for name, script := range map[string]string{"gh": ghStandIn, "podman": podmanStandIn} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	record := filepath.Join(t.TempDir(), "calls")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("PODMAN_CALLS", record)
	t.Setenv("PROVENANCE_IMAGE", builtImage)
	t.Setenv("PROVENANCE_REPO", p.repo)
	t.Setenv("PROVENANCE_REF", p.ref)
	t.Setenv("PROVENANCE_WORKFLOW", p.workflow)
	var b bytes.Buffer
	err = container.Agent{Image: builtImage}.Pull(&b)
	got, readErr := os.ReadFile(record)
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatal(readErr)
	}
	return string(got), b.String(), err
}

// Scenario: An image from elsewhere (spec agent-sandbox). The image is never pulled, and the
// container runs with --pull never, so no agent can start from it.
func TestImageFromElsewhere(t *testing.T) {
	for name, p := range map[string]provenance{
		"no provenance":      {},
		"another repository": {"someone/loom", mainBranch, loomWorkflow},
		"another branch":     {loom, "refs/heads/implement/1-x", loomWorkflow},
		"another workflow":   {loom, mainBranch, "tunnel49/loom/.github/workflows/other.yaml"},
	} {
		t.Run(name, func(t *testing.T) {
			calls, out, err := pullWith(t, p)
			if err == nil {
				t.Errorf("the image was accepted:\n%s", out)
			} else if !strings.Contains(err.Error(), builtImage) {
				t.Errorf("the error doesn't name the image: %v", err)
			}
			if calls != "" {
				t.Errorf("podman was called:\n%s", calls)
			}
		})
	}
}

// Scenario: An image built on loom's main (spec agent-sandbox).
func TestImageBuiltOnMain(t *testing.T) {
	calls, out, err := pullWith(t, provenance{loom, mainBranch, loomWorkflow})
	if err != nil {
		t.Fatalf("Pull: %v\n%s", err, out)
	}
	if want := "pull " + builtImage + "\n"; calls != want {
		t.Errorf("podman's calls = %q, want %q", calls, want)
	}
}

// Scenario: A check that can't be made (spec agent-sandbox): gh's own message reaches the log.
func TestCheckThatCantBeMade(t *testing.T) {
	const refusal = "HTTP 503: Service Unavailable"
	t.Setenv("GH_REFUSAL", refusal)
	calls, out, err := pullWith(t, provenance{loom, mainBranch, loomWorkflow})
	if err == nil {
		t.Error("the image was accepted")
	}
	if !strings.Contains(out, refusal) {
		t.Errorf("the output doesn't hold gh's message %q:\n%s", refusal, out)
	}
	if calls != "" {
		t.Errorf("podman was called:\n%s", calls)
	}
}
