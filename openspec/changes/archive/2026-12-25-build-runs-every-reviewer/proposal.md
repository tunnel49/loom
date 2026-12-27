## Why

A build runs one review, whose name is written in the code. One reviewer alone let through three of the 28 earlier pull
requests that failed when they first ran, and three together let through none. To use several, a build has to run each one
there is.

Task: [loom#488](https://github.com/tunnel49/loom/issues/488), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- A build runs every step whose definition on loom's `main` has findings as its result, one after the other, on the commit it
  made. After that, a new reviewer is a new file in `config/sandbox/` and nothing else.
- The run page has a line for each reviewer.
- The flow `review` runs the same reviewers.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: modifies "A build has its change reviewed".

## Impact

- `build/` and `docs/factory-loop.md`. No workflow file changes: the job has loom's `main` checked out, with `config/sandbox/`
  beside `build/`, and a definition names its result as `result: findings`.
- `build/` is a Go module of its own and can't use the packages in `internal/` of the root's module. It has
  `gopkg.in/yaml.v3` at hand.
- It is built after `review-loom-too` ([loom#526](https://github.com/tunnel49/loom/issues/526)) and
  `show-the-failed-step` ([loom#551](https://github.com/tunnel49/loom/issues/551)). The requirement modified here is written as
  the first leaves it, and Temporal's page goes on as the second leaves it, with a bar named after each reviewer.
- The sandbox runs one step at a time, so the reviewers run one after the other. The 30 minutes are for each.
- What the list of reviewers holds is read once in a build, so a build that goes on after a lost job runs the same ones.
- A build that is open in Temporal when this is merged may not be able to go on. It is merged while none is open.
