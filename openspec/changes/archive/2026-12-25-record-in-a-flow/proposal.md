## Why

The step `record` writes the decision record for a decision that an issue has settled. Every step of the factory runs in a
Temporal flow, and Google refuses a sandbox run that no flow started. This step has no flow, so it can't be used, and
records are still written by hand.

Task: [loom#537](https://github.com/tunnel49/loom/issues/537), part of
[loom#471](https://github.com/tunnel49/loom/issues/471).

## What Changes

- A flow `record` in `build/` runs the step `record` on an issue and ends with a link to its pull request.
- When the step wrote no record, the flow ends as failed and says where the reason is.

## Capabilities

### New Capabilities

- `decision-recording`: the flow that has a settled decision recorded.

### Modified Capabilities

None.

## Impact

- `build/` alone, and `docs/factory-loop.md`. The form of `build.yaml` takes the name of any flow in `build/`, so no
  workflow file changes.
- The flow `propose` already runs one step on an issue, and ends with the step's pull request or says that nothing was
  written. This one is the same with another step and other words, and leaves that one as it is.
- The step's agent is told to write nothing when the issue doesn't settle the choice, or settles more than one. Its patch
  is then empty and the step's run fails. The agent's reason is at the end of the log of the run's job `act`.
- The flow doesn't check whether the decision has a record already, or an open pull request with one. A step can't push
  to a branch that exists, so a second run opens nothing.
- It waits for no person and starts no other step. A person merges the pull request, which makes the decision.
