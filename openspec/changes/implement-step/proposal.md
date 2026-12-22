## Why

The sandbox runs a real agent on an issue in any repository, but its only step is `trial`, which adds
a line to a README. The factory's first run needs a step that builds something.

Task: [loom#356](https://github.com/tunnel49/loom/issues/356), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- Adds the step `implement`: its agent builds the one scenario an issue holds, with tests, in a Go
  repository laid out as [loom-e2e](https://github.com/tunnel49/loom-e2e) is.
- The act job may take 30 minutes instead of 10.

## Capabilities

### New Capabilities

- `implement-step`: what the implement step's agent is asked for, can see and can change. Adds "The
  implement step builds one scenario" and "The implement step opens the code and nothing else for
  change".

### Modified Capabilities

None.

## Impact

- `config/sandbox/implement.yaml`, `.github/workflows/sandbox.yaml`, tests in `internal/act`, docs.
- Not here: checking the patch ([loom#357](https://github.com/tunnel49/loom/issues/357)) and opening
  the pull request ([loom#358](https://github.com/tunnel49/loom/issues/358)).
