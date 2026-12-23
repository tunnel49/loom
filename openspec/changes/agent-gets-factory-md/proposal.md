## Why

A repository's `CLAUDE.md` is also for work outside the factory, so it asks for OpenSpec changes, pull
requests and decision records. The factory's agent can do none of that, but it tries. It needs only
facts about the code, which a repository keeps in `FACTORY.md`.

Task: [loom#389](https://github.com/tunnel49/loom/issues/389), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The agent gets the text of the repository's `FACTORY.md` in its message, when its step opens that
  file. No `CLAUDE.md` is loaded for it any more.
- The implement step opens `FACTORY.md` instead of `CLAUDE.md`, and `openspec/specs/` instead of all of
  `openspec/`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "The agent is told about the repository by its FACTORY.md alone". "A step can
  work on an issue" no longer says that a step without an issue gets its instructions alone.
- `implement-step`: "The implement step opens the code and nothing else for change" names the new files.

## Impact

- `internal/act`, `config/sandbox/implement.yaml`, a decision record that replaces a point of ADR 0016.
- Until a repository has its `FACTORY.md`, its agent works without one.
- Not here: the `FACTORY.md` files, and the work package
  ([loom#388](https://github.com/tunnel49/loom/issues/388)).
