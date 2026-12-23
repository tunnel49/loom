## Why

A command that the agent runs and that never ends, such as a test that deadlocks, holds the act job
for about 12 minutes. When the command passes its time limit, Claude Code moves it to the background,
and at the end it waits for it, for up to 10 minutes. Two or three of them in a run reach the job's
limit of 30 minutes, and then the whole run is lost.

Task: [loom#391](https://github.com/tunnel49/loom/issues/391), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- A command that passes its time limit is stopped, and the agent goes on.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "A command that hangs is stopped".

## Impact

- `internal/act`: one more of Claude Code's own settings, `CLAUDE_CODE_DISABLE_BACKGROUND_TASKS`. With it
  the agent can't start a command in the background through its Bash tool either; a shell's `&` still works.
