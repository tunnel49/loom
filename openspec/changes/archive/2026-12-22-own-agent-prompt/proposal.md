## Why

A step's agent runs on Claude Code's built-in system prompt. That one is written for someone at a
terminal, and works against much of what the factory wants. Loom needs a decent first prompt of its
own before an agent writes code.

Task: [loom#369](https://github.com/tunnel49/loom/issues/369), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- Every step's agent gets loom's prompt, `config/sandbox/prompt.md`, in place of the built-in one.
- Claude Code's git and pull request instructions are switched off.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "Every step's agent gets loom's prompt".

## Impact

- `internal/act`, `config/sandbox/prompt.md`, `docs/sandbox.md`.
- Not here: the implement step's own instructions
  ([loom#356](https://github.com/tunnel49/loom/issues/356)), and comparing prompts
  ([loom#305](https://github.com/tunnel49/loom/issues/305)).
