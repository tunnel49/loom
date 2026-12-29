## Why

The steps `implement` and `fix` can change the code in `build/`, but don't open the folder `build/testdata/`. Eight tests
of `build/` read the definitions in `build/testdata/one-reviewer`, so they fail in the agent's sandbox, whatever the agent
changed. It can't tell a fault of its own from these. This showed in the report of
[loom PR 801](https://github.com/tunnel49/loom/pull/801).

Task: [loom#802](https://github.com/tunnel49/loom/issues/802), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The agents of `implement` and `fix` find what is under `build/testdata/` and can change it, as they can with test data
  under `internal/`. The policy of both steps allows it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `implement-step`: modifies "The implement step opens the module in build/". `fix-step` stays as it is: it already says that
  `fix` opens and allows the same as `implement`.

## Impact

- `config/sandbox/implement.yaml` and `config/sandbox/fix.yaml`, tests in `internal/`, and `docs/sandbox.md`. No other code
  changes.
- The new pattern is `/build/testdata/`, under `writable` and `policy.allow`. What is writable can be read too, so `readable`
  stays as it is. `/build/` as a whole stays out of the lists: it would open `build/go.mod`, `build/go.sum` and
  `build/vendor/` for change.
- Every repository gets the same definitions. Where there is no `build/testdata/`, the pattern opens nothing.
- The definitions count from the first run after the merge. The agent that builds this change doesn't find `build/testdata/`
  yet, so the eight tests still fail in its sandbox. That is no fault of its change.
- The tests of `build/` that need Temporal's server still skip themselves in the sandbox and run in ci. So do the tests that
  start the agent's container, which need Podman and gVisor.
