## Why

The workflow that builds a change exists, but nothing starts it and no Worker runs it.

Part of [loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- Adds a workflow file with a form, repository and issue: an operator starts a build with it. Its one
  job runs the Worker and stays until the build has ended.
- A build that a lost job left behind is finished by the next job for that repository.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: adds "An operator starts a build with a form", "One build at a time per repository"
  and "A build survives the job that runs it".

## Impact

- `.github/workflows/build.yaml`, a command in `build/`, ci (Temporal's local server for the tests).
- Needs a namespace in Temporal Cloud, and its API key in a new environment `build` that only `main`
  can use.
