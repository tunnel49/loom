## Why

After each build, the report on Temporal's use shows how many Actions the builds took and what they cost at list price. Every try of an
Activity is an Action. When a build's history doesn't tell the tries of an Activity, the report works them out from the time that passed
and the interval between two tries. That is a guess, and nothing in the report tells it from a counted number. It also comes out too high when
the tries themselves take time. So the report's test of a cancelled build fails on a slow machine: with tries that took 0.4 seconds longer, it
got 5 Actions where there were 4.

Temporal's local server showed on 2026-12-30 what a history holds. It has the number of tries of every Activity that ended by itself, also of
one that ran out of time. It has none for an Activity that still goes on, and can lack them for good when the Activity was cancelled or its
build was stopped, whether a try was running or the next one was waited for. Those are few, since a step's Activity runs in one long try and
only a failure gives it another. [Temporal's page on Actions](https://docs.temporal.io/cloud/actions) calls
what a history gives an estimate too, and has the exact totals only on its usage page and in its Billing API, which needs a role that can
also change billing.

Task: [loom#1183](https://github.com/tunnel49/loom/issues/1183), part of [loom#1182](https://github.com/tunnel49/loom/issues/1182).

## What Changes

- The report counts the tries that a build's history records, and no others. What it worked out from time, interval and the most tries allowed
  is gone.
- Below its table, the report always has one fixed sentence that says which tries it may lack.

## Limits to hold to

- An Activity whose history records no try yet counts as nothing, also while it still goes on. The report after a later build counts it.
- No number gets a mark of its own for tries that may be missing.
- When an issue warns about cost, and what it says, stays as it is, and goes by the counted numbers alone.
- What else the report counts, such as starts, timers and signals, stays as it is.
- ci refuses a changed line of Go code that no test runs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `temporal-use`

## Impact

- `build/use.go` and `build/use_test.go`.
- The numbers for this month and for all builds can be lower than in the report before, since builds that were cancelled earlier are counted
  the new way too.
- No page in `docs/` says how tries are counted, so none changes.
