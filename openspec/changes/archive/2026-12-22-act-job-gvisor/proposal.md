## Why

The act job opens the workspace and pulls the agent's image, but its machine can't start the
agent's container: gVisor and the workspace group are set up only in ci, for the container tests.

Task: [loom#334](https://github.com/tunnel49/loom/issues/334), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The act job sets up gVisor and the workspace group on its machine before it opens the workspace.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "The act job sets up gVisor on its machine".

## Impact

- ci's setup step moves to an action of its own, which ci and the act job both use.
- Not here: starting a container in the act job, building the agent's view, the patch; stopping
  Docker and removing sudo once setup is done.
