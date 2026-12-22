## Why

Since 2026-12-16 an open issue put on the Weave board gets no Status there (39 of them on
2026-12-22). The project's workflow that set a first Status was turned off, because it put every
issue in Todo, and nothing replaced it.

Task: [loom#361](https://github.com/tunnel49/loom/issues/361).

## What Changes

- intake gives the Status Backlog to every open issue on the project that has none, whoever added
  it. A Status that is set is never changed.

## Capabilities

### New Capabilities

- `project-intake`: what intake does with the issues on the project. It adds the requirement
  "Open issues on the project have a Status".

### Modified Capabilities

None.

## Impact

- `scripts/intake.sh`, run by the `intake` workflow. Its App already has Projects write, so no
  permission changes.
- The first sweep after the merge gives the issues that have no Status today theirs.
