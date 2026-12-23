## Why

The spec runner runs one `spec.md`. While a change is being built, its scenarios are in the change's own folder, and
they reach `openspec/specs/` only when the change is archived, after the merge. So the pull request that builds a change
can pass although nothing ran the scenarios it was built for.

Task: [loom#494](https://github.com/tunnel49/loom/issues/494), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- A test that runs a spec can name changes. Their scenarios for that spec then run with the spec's own, and take the
  place of those that the change rewrites or removes.
- A spec that only a named change has, since it is new, runs too.
- Once a change is archived, its scenarios are in the spec, and its name in a test has no effect.
- A change that no test names is left alone. `main` holds changes that nobody has built yet.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `spec-runner`: adds the requirements "A change's scenarios run with the spec's" and "A named change has to be there".

## Impact

- `internal/specrun`, with the standard library alone. A test that names no change works as before.
- For the spec `openspec/specs/words/spec.md`, a change's part is `openspec/changes/<change>/specs/words/spec.md`. It has
  the headings `## ADDED Requirements`, `## MODIFIED Requirements` and `## REMOVED Requirements`, with requirements
  under them as in a spec. A modified requirement stands there whole, under the name it has in the spec.
- An archived change is in `openspec/changes/archive/`, in a folder named by a date, a hyphen and the change's name.
- `TestSpec` in `internal/specrun` names this change, so that ci runs these scenarios on the pull request that builds
  it. The sentences they add need definitions there. The files of a change aren't in the agent's workspace, so
  plain Go tests show the same, as in `internal/specrun/specrun_test.go`.
- Tackler's copy of the runner stays as it is.
