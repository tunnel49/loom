## Why

The Temporal workflow in `build/` is a Go module of its own. The implement step doesn't open it, and the prepare job
gets the dependencies of the module in the root only. So the factory can't build any change to it.

Task: [loom#457](https://github.com/tunnel49/loom/issues/457), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The prepare job hands on the dependencies of every Go module whose `go.mod` the step opens.
- The implement step opens the code in `build/` for change, and its module files and dependencies for reading.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-artifacts`: modifies "The Go modules a commit needs come with it".
- `implement-step`: adds the requirement "The implement step opens the module in build/".

## Impact

- `internal/prepare`, `config/sandbox/implement.yaml`, `docs/sandbox.md`.
- The dependencies of `build/` go in `build/vendor/`, where Go looks for them by itself. A pattern `/build/` under
  `writable` would open them for change too, and an exception can't close a folder inside one that is opened whole.
  `/build/*.go` and `/build/cmd/` open all the code there is and leave the dependencies closed.
- Every repository gets the same definition. A pattern that matches nothing there opens nothing.
- Adding a dependency is still made by hand, since `go.mod` stays closed for change.
- The tests in `build/` that need Temporal's server skip themselves in the agent's sandbox and run in ci, as do those
  in `internal/act` that need Podman and gVisor.
- The definition counts from the first run after the merge. The agent that builds this change doesn't find `build/`.
