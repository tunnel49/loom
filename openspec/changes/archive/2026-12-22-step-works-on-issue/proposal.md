## Why

The sandbox runs a real agent on `main`, but only on loom itself, and the agent gets nothing but its
step's fixed instructions. For the factory's first run, a step works on another repo, and an issue
there says what to build.

Task: [loom#355](https://github.com/tunnel49/loom/issues/355), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- A step started by hand takes a repo of loom's organization and an issue in it. It works on that
  repo's `main`, and its agent gets the issue's title and text beside the step's instructions.
- An issue that wasn't last written by an operator stops the run before the agent starts.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "A step can work on an issue" and "Only an operator's issue reaches the
  agent".
- `step-artifacts`: "The prepare job hands on the step's commit" is about any repo of the
  organization, and hands on the issue too.

## Impact

- `internal/prepare`, `internal/act`, `.github/workflows/sandbox.yaml` (the form, and `issues: read`
  for the prepare job).
- Not here: a step that implements an issue
  ([loom#356](https://github.com/tunnel49/loom/issues/356)), an issue's comments, private repos.
