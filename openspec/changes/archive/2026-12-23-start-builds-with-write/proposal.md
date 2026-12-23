## Why

The form that starts a build asks for the role Admin or Maintain. For the sandbox's steps Write in loom
is enough (decision 0007), and a build only starts such a step and follows it. So someone who may start
the step can't start its build, and neither can a Claude session, whose account has Write.

Task: [loom#425](https://github.com/tunnel49/loom/issues/425), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- Anyone with Write in loom can start a build. The form's own check goes: GitHub already refuses to start
  a workflow for anyone with less.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`: "An operator starts a build with a form" becomes "A form starts a build", and says who may.

## Impact

- `.github/workflows/build.yaml`, `docs/factory-loop.md`.
