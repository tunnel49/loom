## Why

The factory needs something that carries a change from step to step and survives the job it runs in
being lost. A step already runs by itself (`sandbox.yaml`), but only by hand, and nothing follows it.

Task: [loom#407](https://github.com/tunnel49/loom/issues/407), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- Adds a Temporal workflow, a build, that runs the step `implement` on one issue: it starts the
  step's GitHub run, follows it to its end, and stops it when it takes too long.

## Capabilities

### New Capabilities

- `change-build`: how the factory builds one change. Adds "A build runs the step on its issue", "A
  build starts its step at most once" and "A step doesn't outlive its build".

### Modified Capabilities

None.

## Impact

- A Go module of its own, `build/`, so that Temporal's SDK and its about 75 modules stay out of
  loom's; ci tests it.
- Not here: what starts a build and where its Worker runs.
