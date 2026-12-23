## Why

The scenarios of a change are approved in its OpenSpec change, but the factory's agent only gets its issue's
text. Whoever writes the issue has to copy the scenarios there, and the copies drift apart.

Task: [loom#433](https://github.com/tunnel49/loom/issues/433), part of
[loom#388](https://github.com/tunnel49/loom/issues/388).

## What Changes

- An issue can name an OpenSpec change under a heading `## Change`. The step's agent then gets the change's
  proposal, specs and task list from the commit it works on, in place of the issue's text.
- A run whose issue names a change that isn't in the commit stops before the agent starts.
- The act job's log shows all that the agent is told.
- `openspec/config.yaml` says how to write a change that an agent can build from.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "An issue can name the change to build" and "The log shows what the agent is told".
- `implement-step`: renames and modifies "The implement step builds one scenario".

## Impact

- `internal/prepare`, `internal/act`, `config/sandbox/implement.yaml`, `openspec/config.yaml`.
- A change that the factory builds is on `main` before its code, in a pull request of its own.
