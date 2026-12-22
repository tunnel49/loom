## Why

Every sandbox run starts cold and the tests' container has no network, so whatever a test run
needs must already be in the agent's image. Today that image holds only Claude Code, so no
repository's tests can run in it. The factory's first run targets a small Go app.

Task: [loom#332](https://github.com/tunnel49/loom/issues/332), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The agent's image has the Go toolchain, pinned like its other parts, so a Go module that uses
  only the standard library builds and runs its tests there with no network.

Not in this change: modules with dependencies (they need a module cache or a proxy), and moving
the act job to the new image, which takes a digest that exists only once `main` has built it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "Go tests run without a network".

## Impact

- `images/agent/`: a larger image, by the size of the Go toolchain.
- `docs/sandbox.md`: what the image holds.
