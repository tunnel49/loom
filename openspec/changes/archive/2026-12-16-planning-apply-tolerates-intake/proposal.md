# Proposal

## Why

A planning run ([run 49854737890](https://github.com/tunnel49/loom/actions/runs/49854737890),
issue [#221](https://github.com/tunnel49/loom/issues/221)) stopped at Apply with "The current
state no longer matches the plan you approved". The plan listed one open issue to put on the
project; intake's 15-minute sweep put it there before the operator approved, so Apply's fresh
plan differed and nothing was applied, not even the new Idea issue type.

intake adds open issues to the project without approval (ADR 0013). Which of the two adds an
item doesn't need to stay fixed by the operator's approval, so the approved plan shouldn't hold
the project items.

## What Changes

- Apply of a planning run goes ahead when the only difference from the approved plan is in the
  project items to add; it adds the open issues still missing at that moment.
- Any other difference (issue types, the project, Status options, views) still stops Apply
  before it changes anything.

## Capabilities

### New Capabilities

- `planning-run`: what a planning run's Apply holds to from the plan the operator approved.

## Impact

`scripts/lib/plan.sh` (what the seal covers), `scripts/planning.sh` (the items step),
`tests/run.sh`, `docs/setup.md`.
