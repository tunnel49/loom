## Why

A change is approved with the reason it gives, and its Task can be edited afterwards. A reason that leans on the Task
can therefore come to say something else than what was approved, or nothing. The step `propose` writes changes, and its
agent isn't told to write the reason out.

Task: [loom#545](https://github.com/tunnel49/loom/issues/545), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The instructions of the step `propose` get one more paragraph, word for word:

> The proposal's Why gives the whole reason by itself, for a reader who doesn't open the Task. The Task can be edited later, and the reason that was approved must not change with it. Link the Task as where the change comes from.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `propose-step`: adds "A change's reason stands on its own".

## Impact

- `config/sandbox/propose.yaml`. The paragraph comes after the one that says what the building agent gets.
- Loom's own rule for changes written by hand is in `openspec/config.yaml` already.
