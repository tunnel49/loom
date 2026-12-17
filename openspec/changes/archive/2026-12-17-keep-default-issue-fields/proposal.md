# Proposal

## Why

GitHub gives every organization four issue fields: Effort, Priority, Start date and Target
date. planning reports each as "not in config/planning.json" on every run, a warning on the
happy path. The owner chose to keep them as they are rather than delete them
([#252](https://github.com/tunnel49/loom/issues/252), Task
[#255](https://github.com/tunnel49/loom/issues/255)). Their data types and options are
GitHub's, and nothing in Loom uses them yet, so the config names them without restating them.

Every open Signal and Idea is now Capture, so the two types are disabled.

## What Changes

- An issue field declared by name only is kept as GitHub has it: planning neither reports it
  nor changes it.
- `config/planning.json` declares Effort, Priority, Start date and Target date by name, and
  sets Signal and Idea to `enabled: false`.

## Capabilities

### Modified Capabilities

- `planning-issue-fields`: adds "A field declared by name only is kept as it is".

## Impact

`config/planning.json`, `scripts/planning.sh`, `tests/run.sh`, `docs/setup.md`,
`docs/conventions.md`.
