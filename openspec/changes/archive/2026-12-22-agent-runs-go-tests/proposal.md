## Why

An agent that writes Go code and its tests can't run them. `go test` builds the test program in
`/tmp`, and nothing in `/tmp` may run in the agent's container. `/tmp` is also too small: building
one test that uses `net/http` from a cold start fills its 100 MB.

Task: [loom#354](https://github.com/tunnel49/loom/issues/354), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The agent can build, run and test a Go module in its own container, with no network, as the
  tests' container already can.

This opens nothing new: the agent can already run a program that it puts in `/workspace`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "The agent builds and tests Go itself".

## Impact

- `internal/container`: `/tmp` and the agent's home folder allow exec, and `/tmp` holds 1 GB.
- The tests' container stays for steps whose agent sees only part of the repository.
- Not here: modules with dependencies, which the image doesn't hold.
