## Why

The sandbox's containers have no loopback interface, so tests that start a server on localhost
(Go's `httptest`, any fake API) fail when the agent asks for the tests, though they pass in ci.
Loom's own tests do. The same gap would stop the relay `docs/sandbox.md` plans in the agent's
container.

Task: [loom#320](https://github.com/tunnel49/loom/issues/320), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The tests' container and the agent's get a loopback interface of their own, and still no other
  network.

## Capabilities

### New Capabilities

- `agent-sandbox`: adds the requirement "Localhost works inside the sandbox's containers". The
  capability's other requirements are in the open change `add-agent-sandbox`; this one adds to
  them and changes none.

### Modified Capabilities

None.

## Impact

- `internal/runtests` and `internal/container`: how `runsc` is started.
- `docs/sandbox.md` and `add-agent-sandbox`'s design, which describe the containers' network.
