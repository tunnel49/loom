## Why

A later workflow is to merge the factory's pull requests, and only the very commit that finalize pushed
([weave#38](https://github.com/tunnel49/weave/issues/38)). Anyone with write access can push more to the
branch, and the pull request's author stays the same. Today finalize only prints the pull request's address.

Task: [loom#427](https://github.com/tunnel49/loom/issues/427).

## What Changes

- A run of the sandbox that opens a pull request hands on which one it is, the full ID of the commit it
  pushed, and the step and issue it is for, as the run's artifact `pull-request`.
- That artifact isn't encrypted. All it says is public on the pull request, and a workflow that reads it
  then needs no key. The rule that every artifact is encrypted gets this one exception.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: adds "The run hands on its pull request".
- `step-artifacts`: "Every artifact is encrypted" leaves out the one that names the pull request.

## Impact

`internal/finalize`, `internal/result`, `.github/workflows/finalize.yaml`, `docs/sandbox.md`.
