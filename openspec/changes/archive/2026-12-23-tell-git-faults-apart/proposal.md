## Why

When git itself fails in the finalize job, such as on a checkout it can't read, the run page says that the
patch is rejected. That sends whoever reads it to the agent's work, where nothing is wrong. It has
happened: [loom#377](https://github.com/tunnel49/loom/issues/377).

Task: [loom#396](https://github.com/tunnel49/loom/issues/396), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- finalize tells a fault of git's or the checkout's from a patch that git refuses.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: adds the requirement "A fault of git's isn't blamed on the patch".

## Impact

- `internal/result`: `Check` first asks git for the checkout's changes without the patch, of which there are none.
