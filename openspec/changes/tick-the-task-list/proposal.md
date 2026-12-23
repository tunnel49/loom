## Why

The agent that builds a change is told the change's task list as text, and doesn't have the file. So it can't tick what it
did, though it tries to: every one of the first five runs that built a change says so in its report, collected in
[loom#510](https://github.com/tunnel49/loom/issues/510). The agent of
[loom PR 553](https://github.com/tunnel49/loom/pull/553) says the same. Whoever archives the change has to tick the tasks
instead, for work that somebody else did.

Task: [loom#567](https://github.com/tunnel49/loom/issues/567), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The implement step's agent finds the `tasks.md` of the change it builds, and can change it.
- The step fails when its patch does anything to a `tasks.md` but turn `[ ]` into `[x]`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `implement-step`: modifies "The implement step's agent finds no more than its work takes", and adds "The implement
  step's agent ticks what it did".

## Impact

- `config/sandbox/implement.yaml` and `internal/prepare`, `docs/sandbox.md` and `docs/factory-loop.md`.
- It is built after `open-the-changes-specs`, which has prepare open the change's specs in the definition it hands on, by
  the change's name. The task list is opened the same way, for change, when the step's policy allows it. The requirement
  modified here is written as that change leaves it.
- It is built after the change that lets a step's definition hold checks in CEL. Finalize reads the policy and the checks
  from loom's `main` and isn't told which change was built. So the policy allows `/openspec/changes/*/tasks.md`, and the
  check holds for each of them. No version of the definition opens the file without the check.
- The step's instructions stay as they are. The agent is told each file of its change with its path, and
  looks for the task list unasked.
- A task that isn't ticked wasn't done, or the agent couldn't tell. Nothing in the factory ticks it later.
