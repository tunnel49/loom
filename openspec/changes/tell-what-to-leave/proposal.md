## Why

An agent that builds an OpenSpec change gets the change's proposal, specs and task list in its message, each after its
path. In both runs so far the agent took ticking off `tasks.md` at that path as its job. The file isn't in its
workspace. One agent tried to edit it anyway, the other reported the ticking as not done, and a reviewer read about
something that isn't needed.

Task: [loom#465](https://github.com/tunnel49/loom/issues/465), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- Between the line that names the change and the change's proposal, the message says:

  > Its proposal, specs and task list are below, and their files may be missing from your workspace. Ticking off the
  > tasks and archiving the change aren't part of your work.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "The agent is told what to leave of its change".

## Impact

- `internal/prepare`. Its tests hold the whole message, and change with it.
- It says "may be missing" because every step on an issue that names a change gets this message, and a step's
  definition can open those files.
- The message doesn't say who ticks off the tasks and archives the change, so it stays true when that changes.
