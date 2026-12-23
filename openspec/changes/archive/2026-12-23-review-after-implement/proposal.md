## Why

The factory's pull requests wait for a person, and nothing has looked at them before. The sandbox has a review step,
but somebody has to start it by hand with the right commit.

Task: [loom#449](https://github.com/tunnel49/loom/issues/449), part of
[loom#169](https://github.com/tunnel49/loom/issues/169) and of the flow in
[loom#410](https://github.com/tunnel49/loom/issues/410).

## What Changes

- After `implement`, a build runs the step `review` on the commit that finalize pushed. The build's page links the
  pull request and the review, and says how many findings weigh `block` and `soon`.
- The review stops nothing: whatever comes of it, the build ends as it would have without it.
- Temporal's page of a build says in words what each step is, and where the build is.

The review doesn't wait for the pull request's checks. That wait is
[loom#444](https://github.com/tunnel49/loom/issues/444), and the findings are useful to whoever reads the pull request
before it is there.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: adds "A build has its change reviewed" and "Temporal's page says what a build does".

## Impact

- `build/`, and `sandbox.yaml`'s runs as before: the build reads their artifacts `pull-request` and `review`, which its
  token may already do.
- Only loom-e2e's changes are reviewed, since findings are public. The list of repos is in `build/build.go`.
- About ten more Actions in Temporal for each build, $0.0006.
- `docs/factory-loop.md`.
