## Why

The step `propose` writes the OpenSpec change of a Task. Every step of the factory runs in a Temporal flow, and this one
has none, so it can't be used.

Task: [loom#527](https://github.com/tunnel49/loom/issues/527), part of
[loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- A flow `propose` in `build/` runs the step `propose` on a Task and ends with a link to its pull request.
- When the step wrote no change, the flow ends as failed and says where the reason is.

## Capabilities

### New Capabilities

- `change-writing`: the flow that writes a Task's change.

### Modified Capabilities

None.

## Impact

- `build/` alone, and `docs/factory-loop.md`. The form of `build.yaml` takes the name of any flow in `build/`, so no
  workflow file changes.
- `build/` already starts a step's run, follows it, stops it, and reads which pull request it opened. The flow is
  those parts for one step, and leaves how a build works as it is.
- The step's agent is told to write nothing when the Task takes more than one change, or rests on a choice that nobody
  has made. Its patch is then empty and the step's run fails. GitHub's answer for a run says only that it failed, not
  why. The agent's reason is at the end of the log of the run's job `act`.
- The flow doesn't check whether the change is already on `main` or in an open pull request. A step can't push to a
  branch that exists, so a second run opens nothing.
- It waits for no person and starts no other step.
