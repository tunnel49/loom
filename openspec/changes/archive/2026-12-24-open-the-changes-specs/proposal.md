## Why

The agent that builds a change gets the change's scenarios as text in its message. Their files aren't in its workspace,
so the spec runner has nothing to run there. Whether the code does what the scenarios say shows only in ci, after the
agent is done.

Task: [loom#496](https://github.com/tunnel49/loom/issues/496), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- The workspace of an agent that is told a change also holds that change's specs, to read and to run.
- The rest of `openspec/changes/` stays as the step's definition has it. The step `implement` opens nothing there, so
  its agent finds neither the change's proposal, design and task list as files nor any other change.
- The agent's message stays as it is.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "The agent finds its change's specs".
- `implement-step`: modifies "The implement step's agent finds no more than its work takes".

## Impact

- `internal/prepare`. It knows the name of the change, and hands on the step's definition, by which the act job fills
  the workspace. The act job isn't told the name.
- A change's specs are the files `openspec/changes/<change>/specs/*/spec.md`.
- No definition in `config/sandbox/` changes. The finalize job reads the step's definition from loom's `main`, so what a
  patch may change stays the same.
- The step `propose` writes its change, and isn't told one. It works as before.
- `docs/sandbox.md` and `docs/factory-loop.md`.
