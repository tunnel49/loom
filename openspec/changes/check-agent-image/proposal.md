## Why

The agent's image is published from loom's `main` with build provenance, but the sandbox doesn't
read it yet: an image pushed by another branch, workflow or repository would run just as well.

Task: [loom#322](https://github.com/tunnel49/loom/issues/322), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The agent's image is pulled, and so run, only after its provenance has been checked to name
  loom, `main` and the image workflow.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "Only an image built on loom's main runs". Its scenario
  "An image from elsewhere" moves here from the open change `add-agent-sandbox`, which keeps the
  publishing side.

## Impact

- `internal/container`: what happens before the agent's image is pulled.
- `docs/sandbox.md` and `add-agent-sandbox`, which describe the check.
- Not here: the pinned digest on `main` and the registry login, which come with the act job.
