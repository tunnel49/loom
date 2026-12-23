## Why

The implement step can change only `cmd/` and `internal/`. All of tackler's code changes since 2026-12-20 also
needed files elsewhere, first of all in `tests/`, so the factory could have built none of them.

Task: [loom#454](https://github.com/tunnel49/loom/issues/454), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The implement step also opens `tests/`, `tofu/`, `config/`, `images/`, `apps/`, `README.md` and the pages directly
  in `docs/` for change.
- A definition that opens one file by its name opens that file alone. Until now the agent could also add files
  beside it. With `README.md` open, that would be the root of the repository, where a program built there or a
  `git init` would get the whole patch rejected.

`.github/`, `openspec/`, `go.mod`, `go.sum`, `docs/decisions/`, `FACTORY.md` and `CLAUDE.md` stay closed for change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `implement-step`: "The implement step opens the code and nothing else for change" becomes "The implement step
  opens the code, its configuration and its documentation", with more folders. What the agent can only read is a requirement of its own.
- `agent-sandbox`: "The agent can add folders where the definition opens a folder" also says what a file opened by
  its name opens.

## Impact

- `config/sandbox/implement.yaml`, `internal/definition`, `internal/workspace`, `docs/sandbox.md`.
- `openspec/config.yaml`: a change that the factory builds can now have documentation in its task list.
- The same definition serves every repository. A pattern that matches nothing there opens nothing.
- `config/sandbox/` holds the steps' own definitions. A change to them counts only once a person has approved it on
  loom's `main`, where every run reads them.
- A first run on tackler needs the App `tunnel49-loom-finalize` installed there.
