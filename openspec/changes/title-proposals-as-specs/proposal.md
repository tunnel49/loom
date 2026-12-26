## Why

The step `propose` titles its pull request `docs: propose ` and the Task's title. What it puts up for approval is a spec,
which the factory builds from and the tests run, not documentation. The title also becomes the commit on `main`, where the
change is agreed on and no longer a proposal.

Task: [loom#628](https://github.com/tunnel49/loom/issues/628), part of
[loom#626](https://github.com/tunnel49/loom/issues/626).

## What Changes

- The step's pull request is titled `spec: ` and the Task's title, such as `spec: count words`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: modifies "A proposal's pull request leaves its Task open".

## Impact

- `internal/finalize` and `docs/sandbox.md`. The title is still shortened to 60 characters, and nothing else about the
  pull request changes.
- The check `pr-title` accepts the type `spec` since [loom#627](https://github.com/tunnel49/loom/issues/627), which is on
  `main` before this is built.
