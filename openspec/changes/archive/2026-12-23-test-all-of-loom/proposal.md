## Why

The implement step's agent can't build or test most of loom. In its container 9 of loom's packages don't
build, for want of the one module loom needs; the tests of two packages run git, which its image lacks; and
15 tests read files that the step doesn't open. So it can't see whether its change broke something.

Task: [loom#431](https://github.com/tunnel49/loom/issues/431), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The prepare job hands on the Go modules that the commit's `go.mod` names, beside the commit's files, when
  the step opens `go.mod`. When one can't be had, the run stops there.
- The agent's image has git.
- The implement step opens the modules, and `.github/`, `config/` and `images/`, for reading.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-artifacts`: the modules a commit needs come with it.
- `agent-sandbox`: the agent builds and tests a Go module that needs others, and tests that run git.
- `implement-step`: the agent can read what loom's tests read.

## Impact

- `internal/prepare`, `images/agent/Containerfile`, `config/sandbox/implement.yaml`, `docs/sandbox.md`.
- The image is used once a later pull request pins it in `config/sandbox/agent-image`. Until then the agent
  has the modules but not git.
- The module in `build/` stays closed to the step, and a change that adds a module is still made by hand.
