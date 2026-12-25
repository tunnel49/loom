## Why

A step that works on a finished commit, such as the review after a build, is told the change that was built there. It
finds it only in `openspec/changes/<change>/`. The factory's pull request is about to archive its change in the same commit
([loom#460](https://github.com/tunnel49/loom/issues/460)). The change is in `openspec/changes/archive/` then, and every review
after a build would stop before its agent starts.

Task: [loom#501](https://github.com/tunnel49/loom/issues/501), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- Every step but `implement` also finds its issue's change in the archive of the commit it works on.
- `implement` still stops at an archived change, so nothing is built twice.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: modifies "An issue can name the change to build", and adds "A step after the build finds an archived
  change".

## Impact

- `internal/prepare` and `docs/sandbox.md`.
- OpenSpec archives a change as `openspec/changes/archive/<date>-<change>/`, with the date as `2026-12-23` and the same
  files in it. The name of a change starts with a letter and may hold digits and dashes, so another change's name can end
  in this one's: `2026-12-23-merge-pull-requests` isn't the change `pull-requests`.
- The step `propose` writes its change and isn't told one. It works as before.
- Where a step's workspace holds the specs of its change, it holds an archived one's at their paths in the archive.
