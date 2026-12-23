## Why

The workflow that builds a change exists, but nothing starts it and no Worker runs it.

Task: [loom#409](https://github.com/tunnel49/loom/issues/409), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- Adds a workflow file with a form, repository and issue: an operator starts a build with it. Its one
  job runs the Worker and stays until the build has ended.
- After each build the job shows what Temporal billed (spec `temporal-use`).
- A build that a lost job left behind is finished by the next job for that repository.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: adds "An operator starts a build with a form", "One build at a time per repository"
  and "A build survives the job that runs it".

## Impact

- `.github/workflows/build.yaml`, a command in `build/`.
- Needs a namespace in Temporal Cloud, named on loom's `environment` branch, and its API key in Google
  Secret Manager, which only a run on `main` in the GitHub environment `build` can read
  ([tackler#358](https://github.com/tunnel49/tackler/issues/358)).
- Corrects where decision 0022 says that key is.
