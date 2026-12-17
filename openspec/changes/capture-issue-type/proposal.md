# Proposal

## Why

Signal and Idea are the same kind of issue: captured, not yet work. Both wait in Backlog, have
no sub-issues and turn into planned issues; nothing in Loom treats them differently. What tells
them apart is what each is owed: a Signal (something observed) is owed triage, an Idea
(something wanted) is owed nothing. Issue [#252](https://github.com/tunnel49/loom/issues/252)
makes them one issue type, **Capture**, with an issue field, **Capture kind** (Signal, Idea),
that tells the two apart. Labels are only for state automation reads or writes, so the kind is a
field. This change is the Task [#253](https://github.com/tunnel49/loom/issues/253): planning
declares and applies issue fields as it does issue types.

## What Changes

- `config/planning.json` gains the Capture issue type and an `issue_fields` list with Capture
  kind (single select: Signal, Idea).
- planning plans and applies the org's issue fields: creates a declared field that's missing,
  updates one that differs (keeping its options' values on issues), and reports fields and
  options GitHub has that the config doesn't name, never deleting them.
- A field whose data type differs from the config stops the run: GitHub can't change a field's
  type.
- Signal and Idea stay enabled until their open issues are retyped; a later PR on #252 disables
  them.
- The planning App needs Issue fields (write), the readonly App Issue fields (read).

## Capabilities

### New Capabilities

- `planning-issue-fields`: the org's issue fields follow `config/planning.json`.

## Impact

`config/planning.json`, `scripts/planning.sh`, `tests/run.sh`, `tests/fake-gh/gh`,
`apps/planning.json`, `apps/readonly.json`, `docs/setup.md`, `docs/conventions.md`.
