## Why

A sandbox run started by hand is titled "Agent · Run a step in the sandbox", the workflow's own
name, so the run list doesn't say what any of them worked on.

Task: [loom#375](https://github.com/tunnel49/loom/issues/375), part of
[loom#374](https://github.com/tunnel49/loom/issues/374).

## What Changes

- A sandbox run started by hand is titled by its step and issue.
- `docs/conventions.md` says how workflow runs are titled.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "A run's title says what it works on".

## Impact

- `.github/workflows/sandbox.yaml`, `docs/conventions.md`.
