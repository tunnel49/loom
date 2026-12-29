## Why

An agent that writes an OpenSpec Change can't check it: its image has no OpenSpec. Loom's ci is the first to run `openspec validate --all --strict`,
on the pull request, and by then the agent has ended and can't correct anything. `openspec/config.yaml` even has to tell agents OpenSpec's limit of
500 characters for a requirement, because they can't run the check that knows it.

Task: [loom#998](https://github.com/tunnel49/loom/issues/998), part of [loom#975](https://github.com/tunnel49/loom/issues/975).

## What Changes

- The agent's image has the command `openspec`, which works with no network and gives the result that ci gives on the same files.
- A test fails when the image and ci don't have the same Deno, OpenSpec and packages.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`

## What the image gets

- OpenSpec goes into the base in `images/agent/` that all Steps share. No Step's definition and no argument of the container is needed for it, so an
  image for another language that is built on that base has it too. Everything that the image has today stays in it.
- Everything the build needs for this is in `images/agent/`, since the image is built from that folder alone. `deno.json` and `deno.lock` there are
  exact copies of those in `config/openspec/`, which stay as they are. Their `minimumDependencyAge` keeps out a version younger than 7 days when a
  new one is chosen.
- Deno is the release that ci has, checked against the SHA-256 of its zip file:
  `https://github.com/denoland/deno/releases/download/v2.9.9/deno-x86_64-unknown-linux-gnu.zip`
- It is pinned for x86_64 only, as in ci. On another machine the build of the image stops and says so.
- No file in `.github/` changes.

## What ci runs

Ci runs `scripts/openspec.sh`. The agent that builds this Change doesn't find that file in its sandbox, so this is what counts in it. Its pins of
Deno are two lines, each at the start of a line:

```bash
DENO_VERSION=2.9.9
DENO_SHA256=96d071a7efe3104f3aab665ea4cfd7be8268a9b0e1ecdb4648b0108da91dd909
```

It starts OpenSpec in the current folder like this, where `$config` is `config/openspec` and `$cache/packages` holds the packages:

```bash
export DENO_DIR="$cache/packages" DENO_NO_PACKAGE_JSON=1 DENO_NO_UPDATE_CHECK=1 OPENSPEC_TELEMETRY=0
"$deno" run --quiet --no-prompt --frozen --config "$config/deno.json" --lock "$config/deno.lock" \
  --allow-read=".,$HOME/.config/openspec" --ignore-env --allow-env=OPENSPEC_TELEMETRY \
  --allow-sys=uid,gid,homedir npm:@fission-ai/openspec@2.3.0/openspec "$@"
```

The image's `openspec` starts it with the same environment, permissions and arguments, so that both accept and refuse the same. It hands on its own
arguments and OpenSpec's exit code. The version of OpenSpec in it is the one in `deno.json`.

## What to know when building it

- The container mounts empty folders over `/tmp` and `/home/agent`, so nothing that `openspec` needs can be in either. The agent runs as the user
  64000 and has to be able to read all of it.
- `images/agent/` has a `package.json` for Claude Code, which Deno must not take for its own: hence `DENO_NO_PACKAGE_JSON`, in the build too.
- Today's image has `curl` and `python3`, and no `unzip`.
- The lock file was written with `deno install --frozen=false --entrypoint npm:@fission-ai/openspec@<version>/openspec`. The image's build only
  reads it: with `--frozen`, a package that it doesn't list stops the build.
- In the agent's container the folder with Deno's packages is read-only. Nothing in the repository shows that Deno has been tried like that.
- OpenSpec's exact words about a requirement that is too long aren't in the repository, nor whether they are in its plain output or only with
  `--json`. The test looks for the spec's name and for the number 500, and prints the whole output when it fails, so that one run of ci shows them.
- The tests that build or run the image need Podman or gVisor. They skip themselves in the agent's sandbox and run in ci. The test of the pins skips
  only the part on `scripts/openspec.sh` where that file is missing, and says so. With `LOOM_CONTAINER_TESTS` set, as in ci, it fails there instead.

## Impact

- `images/agent/`, the tests in `internal/container` and `docs/sandbox.md`.
- [loom#996](https://github.com/tunnel49/loom/issues/996) is done before this is built.
- A newer Deno or OpenSpec is from now on taken in two places in the same pull request, `images/agent/` beside `scripts/openspec.sh` or
  `config/openspec/`. The test says so when one is forgotten.
- **After the merge, by hand:** a pull request puts the new image's digest in `config/sandbox/agent-image`. Agents have OpenSpec from then on. Two texts
  that say that the agent can't run OpenSpec's check become wrong with it: the rule on 500 characters in `openspec/config.yaml`, and "Testing" in the
  description of a proposal's pull request (`internal/finalize`).
- Not in it: telling a Step to use `openspec`, and a hook that runs it.
  [Decision 0043](../../../docs/decisions/0043-a-hook-earns-its-place/adr.md) wants the logs to show first that a hook would help.
