## Why

Tackler's stage 2 now keeps the Weave project's title, short description, Status options and
views. loom's planning run sets the same things from its own config, so the two would undo each
other: it replaces the view By type on every Apply, and deletes views its config doesn't name.

Task: [loom#344](https://github.com/tunnel49/loom/issues/344), part of
[tackler#168](https://github.com/tunnel49/tackler/issues/168).

## What Changes

- A planning run leaves the project's title, short description, Status options and views as they
  are, whatever they are.

## Capabilities

### New Capabilities

- `planning-project`: what a planning run does with the Weave project's own settings. It adds the
  requirement "The project's settings and views are left alone".

### Modified Capabilities

None.

## Impact

- `scripts/planning.sh` and `config/planning.json`. The config keeps the title only as the
  project's name in messages and for a project planning creates.
- Not here, each a later Task: the issue types and fields, the project's items and its built-in
  workflows, which stay with planning until Tackler takes them over.
