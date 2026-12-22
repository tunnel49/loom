## Why

The act job's user has passwordless sudo and can reach Docker, which is as good as root, for the
whole job. Only setup needs them. An agent that escaped gVisor would have both.

Task: [loom#343](https://github.com/tunnel49/loom/issues/343), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- Once its machine is set up, the act job removes its own sudo and stops Docker, and goes on only
  when both are gone.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "The agent runs on a machine without sudo or Docker".

## Impact

- `.github/actions/sandbox-setup`, `.github/workflows/sandbox.yaml`, `internal/act`.
- ci runs its Go tests after the same removal, so its container tests show that the sandbox works
  without sudo and Docker.
- Not here: the model proxy and the real agent.
