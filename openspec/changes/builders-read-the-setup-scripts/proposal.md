## Why

`tests/run.sh` tests the setup scripts in `scripts/`. The agents of the steps `implement` and `fix` can change what these tests
use, in `tests/`, `config/` and `apps/`, but don't find `scripts/`. Without that folder all 44 tests fail, whatever the agent
changed, so it can't tell a fault of its own from these.

Task: [loom#996](https://github.com/tunnel49/loom/issues/996), part of [loom#975](https://github.com/tunnel49/loom/issues/975).

## What Changes

- The agents of `implement` and `fix` find everything under `scripts/`, can read and run it, and can't change it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `implement-step`. `fix-step` stays as it is: it already says that `fix` opens and allows the same as `implement`.

## Impact

- `config/sandbox/implement.yaml` and `config/sandbox/fix.yaml`, tests in `internal/`, and `docs/sandbox.md`. No other code
  changes.
- The new pattern is `/scripts/`, under `readable` alone. `writable` and `policy.allow` stay as they are. The slash at its
  beginning matters: a folder `scripts/` elsewhere in a repository stays closed.
- Every repository gets the same definitions. One with a `scripts/` in its root has that folder opened for reading too, and in
  one without it the pattern opens nothing.
- `tests/run.sh` also needs `jq`, which the agent's image doesn't have. With `scripts/` and without `jq`, 42 of the 44 tests
  still fail. Another Task adds it, and this Change leaves the image as it is.
- The definitions count from the first run after the merge. The agent that builds this Change doesn't find `scripts/` yet, so
  its tests bring scripts of their own. Those that start the agent's container need Podman and gVisor, skip themselves in its
  sandbox and run in ci.
- The open Change `build-rust-repositories` modifies the same requirement. Once one of the two is archived, a person has to
  bring the other up to date before it is built. Until then its run stops before the agent starts.
