## Why

A step's definition can open a whole folder, as `implement` does with `/internal/`, but the agent can
add files only to a folder that already holds one. `internal/` holds only folders, so `mkdir
internal/new` gives "Permission denied", and a scenario that needs a new package or command can't be
built.

Task: [loom#400](https://github.com/tunnel49/loom/issues/400), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The agent can add folders in every folder that its step's definition makes writable.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "The agent can add folders where the definition opens a folder".

## Impact

- `internal/workspace`, `internal/definition`. The policy of `implement` already allows such files.
