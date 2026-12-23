## Why

Every step of the factory runs in a Temporal flow. The form of `build.yaml` can start only one flow, the one that builds a
change, and the factory can't write workflow files. So every new flow would need a workflow file made by hand.

Task: [loom#476](https://github.com/tunnel49/loom/issues/476), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The form takes the name of a flow, and starts a build when it is left as it is.
- The code in `build/` knows its flows by name, so that a new one is Go code alone.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: adds "The form starts any of the factory's flows", and modifies "One build at a time per repository" and
  "A build survives the job that runs it".

## Impact

- `.github/workflows/build.yaml`, `build/` and `docs/factory-loop.md`. Made by hand, since half of it is a workflow file.
- A flow gets the rights of the job as it is: it can read the code, start sandbox runs and write to issues.
- A build that is open in Temporal when this is merged goes on: it keeps its name there.
