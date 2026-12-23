## Why

A step's jobs call Cloud KMS again when it fails for a moment ([loom PR 422](https://github.com/tunnel49/loom/pull/422)),
but the spec doesn't say so. The factory's step that built it can't change specs.

Task: [loom#402](https://github.com/tunnel49/loom/issues/402).

## What Changes

- The spec says what happens when Cloud KMS is unavailable, refuses a call or never answers, with the
  scenarios from #402. "Cloud KMS refuses" is called "Cloud KMS refuses a call" here, since the spec
  already has a scenario of that name.
- No code changes: the tests came with PR 422. Their comments now name this spec.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-artifacts`: a short Cloud KMS outage doesn't cost a run.

## Impact

`openspec/specs/step-artifacts/spec.md`, and comments in `internal/envelope/retry_test.go`.
