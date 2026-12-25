// Package patch makes the patch of what the agent changed in its workspace, once it has stopped:
// the only thing that leaves the sandbox (docs/sandbox.md, "What crosses between jobs: a patch, not
// the workspace"). git reads the agent's files in a container of its own, under gVisor.
package patch

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
)

// image holds git: Docker's official buildpack-deps:trixie-scm, public, pinned by digest.
const image = "docker.io/library/buildpack-deps@sha256:89616a31658cb4824ce7265ae639c9240d91662ac28a88538e644b5ae277e02f"

// script writes the patch from the folder $1 to the folder $2 to its standard output, in a repository
// of object format $3 (sha1 or sha256): git takes a binary change only when the patch's object IDs
// have the format of the repository it is applied in. The patch is binary,
// without rename detection, a link as a link, its target as text. It fails first if there is an
// entry named .git anywhere in $2, which git would take for a repository of its own.
//
// Its repository is in neither folder. git reads no configuration but the script's, and takes
// attributes from the empty tree, so nothing in the folders (attributes, ignore files, hooks)
// changes what it does.
const script = `
made=$(cd "$2" && find . -name .git -print -quit)
if [ -n "$made" ]; then
	echo "the agent made ${made#./}; no patch is made" >&2
	exit 1
fi
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
GIT_DIR=$(mktemp -d)
export GIT_DIR
git init --quiet --bare --template= --object-format="$3"
empty=$(git hash-object -t tree --stdin </dev/null)
in_folder() {
	folder=$1
	shift
	git --work-tree="$folder" --attr-source="$empty" \
		-c core.bare=false -c core.hooksPath=/dev/null -c core.excludesFile=/dev/null -c core.fsmonitor=false \
		-c core.symlinks=true -c core.fileMode=true -c core.autocrlf=false "$@"
}
tree() {
	rm -f "$GIT_DIR/index"
	(cd "$1" && in_folder "$1" add --all --force .)
	git write-tree
}
before=$(tree "$1")
after=$(tree "$2")
in_folder "$2" diff-tree -p --binary --no-renames --full-index "$before" "$after"
`

// Pull pulls the image that holds git. Podman's output goes to out.
func Pull(out io.Writer) error {
	cmd := exec.Command("podman", "pull", image)
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("pulling the image that makes the patch: %w", err)
	}
	return nil
}

// args are podman's arguments that make the patch from view to workspace in format, under gVisor's runsc at
// runtime.
func args(runtime, format, view, workspace string) []string {
	return []string{
		"run", "--rm",
		"--pull", "never",
		"--runtime", runtime,
		// No limits until the caller has cgroup delegation (task 6.5), as for the agent.
		"--runtime-flag", "ignore-cgroups",
		// DirectFS off, as for the agent (design D2).
		"--runtime-flag", "directfs=false",
		// Root in the container may read what the agent made unreadable, and nothing more.
		"--cap-drop", "ALL", "--cap-add", "DAC_READ_SEARCH", "--security-opt", "no-new-privileges",
		"--read-only",
		"--tmpfs", "/tmp:rw,noexec,nosuid,size=2g",
		"--network", "none", "--runtime-flag", "network=none",
		"--mount", "type=bind,src=" + view + ",dst=/before,ro",
		"--mount", "type=bind,src=" + workspace + ",dst=/after,ro",
		image,
		"sh", "-euc", script, "sh", "/before", "/after", format,
	}
}

// Diff returns the patch from view, the workspace as the agent was given it, to workspace, as it
// is now, with object IDs of format, "sha1" or "sha256": the format of the repository the patch is
// applied in. The container's messages go to log.
func Diff(runtime, format, view, workspace string, log io.Writer) ([]byte, error) {
	if format != "sha1" && format != "sha256" {
		return nil, fmt.Errorf("making the patch: unknown object format %q", format)
	}
	var made bytes.Buffer
	cmd := exec.Command("podman", args(runtime, format, view, workspace)...)
	cmd.Stdout, cmd.Stderr = &made, log
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("making the patch: %w", err)
	}
	return made.Bytes(), nil
}
