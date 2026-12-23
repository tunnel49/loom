## Why

The factory is to merge its own pull requests in some repositories, without a person's approval. An App that
may skip the approval does it ([weave#38](https://github.com/tunnel49/weave/issues/38)). GitHub only sees
that the App merges, not what, so a workflow has to decide what gets on `main`.

Task: [loom#429](https://github.com/tunnel49/loom/issues/429).

## What Changes

- A new workflow in loom squash merges the pull request of one finished sandbox run, as the App
  `tunnel49-loom-merge`. It is started with the ID of that run and nothing else.
- It merges only when every condition in the spec holds. Otherwise it merges nothing and says which one
  doesn't, and the pull request needs a person's approval as any other.
- It decides at once. It doesn't wait for ci, and it doesn't update a branch that is behind.
- Loom's `main` holds the list of factory repositories. It starts empty, so nothing is merged yet.

It runs no agent, and no code from the repository it merges in.

## Capabilities

### New Capabilities

- `factory-merge`: which of the factory's pull requests are merged without a person's approval, and how.

### Modified Capabilities

None. `merge.yaml`, which merges on an operator's approval, stays as it is.

## Impact

- A new workflow, `.github/workflows/factory-merge.yaml`. The App trusts it by that path, so the path is
  fixed here.
- Go code for it, `docs/sandbox.md`, `docs/factory-loop.md`, and a setting for the App's client ID.
- Decision [0026](../../../docs/decisions/0026-an-app-merges-in-factory-repos/adr.md), which comes with this change.
- Needs [loom#427](https://github.com/tunnel49/loom/issues/427): the run's artifact `pull-request` holds the
  `repository`, the `number` of the pull request, the `commit` that finalize pushed, the `step` and the
  `issue`.
- The App itself is [loom#428](https://github.com/tunnel49/loom/issues/428). It is made once this workflow is
  on `main`. Until then a start with an empty list ends in a refusal, before any sign-in.
- What starts it is a change of its own: the build in Temporal
  ([loom#410](https://github.com/tunnel49/loom/issues/410)).
