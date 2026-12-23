## Why

A step's agent gets its issue's whole text, with links, notes and what is only true after the merge. It
should be told what its change needs and nothing else, in a text that can be read before the run.

Task: [loom#433](https://github.com/tunnel49/loom/issues/433), part of
[loom#388](https://github.com/tunnel49/loom/issues/388).

## What Changes

- The agent gets the issue's work package, an artifact attached to it, word for word, and nothing else from
  the issue.
- A run on an issue without exactly one work package, or whose package hasn't the fixed structure, stops before the agent starts.
- Whoever wrote the package's newest version needs Write in loom, in place of who last wrote the issue.
- The implement step's agent is asked to build the whole package, which can hold several scenarios, or none.
- The package holds the change's task list, and `openspec/config.yaml` says how to write one that an agent can
  work from.
- Record 0025 says where an agent's instructions come from and which half of `openspec/` it can read.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: modifies "A step can work on an issue" and "The agent is told about the repository by its
  FACTORY.md alone", adds "Only a work package from someone with Write in loom reaches the agent" and "A work
  package has a fixed structure", and removes "Only an issue from someone with Write in loom reaches the agent".
- `implement-step`: renames and modifies "The implement step builds one scenario".

## Impact

- `internal/prepare`, `config/sandbox/implement.yaml`, `openspec/config.yaml`.
- An issue without a work package can't be given to a step any more.
