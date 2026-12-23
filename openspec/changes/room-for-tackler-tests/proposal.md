## Why

The agent's home folder holds 500 MB, and Go's build cache is in it. A run of all of tackler's tests fills it:
from a cold start the cache takes 620 MB, without the tests that need OpenTofu. So the agent can't see whether its
change in tackler broke something.

Task: [loom#455](https://github.com/tunnel49/loom/issues/455), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The agent's home folder holds 2 GB.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "The agent's home folder has room for a large build".

## Impact

- `internal/container`, `docs/sandbox.md`.
- The folder stays in memory. The machine that the act job gets has 16 GB.
- `/tmp` stays at 1 GB: the same run takes 485 MB there. The container `run-tests` stays as it is too, since no
  step uses it.
- The tests that start the agent's container need Podman and gVisor. They skip themselves in the agent's sandbox
  and run in ci.
