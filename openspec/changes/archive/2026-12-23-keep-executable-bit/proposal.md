## Why

The prepare job packs a commit's files with their executable bits, but the agent's workspace gives every
file without. A test that runs one of the repository's scripts then fails there with "Permission
denied", and the agent can't set the bit, since it doesn't own the file.

Task: [loom#416](https://github.com/tunnel49/loom/issues/416), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- A file that is executable in the commit is executable in the agent's workspace.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "Scripts in the commit stay executable".

## Impact

- `internal/workspace`.
