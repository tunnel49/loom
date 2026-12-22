## Why

The act job has everything the agent's container needs, but starts none, so nothing shows that a
step's definition, its view of the workspace, the container and the patch work together outside
ci's tests.

Task: [loom#337](https://github.com/tunnel49/loom/issues/337), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The act job runs a fixed command, standing in for the agent, in the agent's container on the
  view that the step's definition gives, and hands back the command's changes as an encrypted
  patch.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "The act job runs the step in the agent's container".
- `step-artifacts`: adds the requirement "The act job hands back the step's patch".

What the view holds, what the agent may change in it and what a patch records are requirements of
the open change `add-agent-sandbox`, built and tested there; this one adds to them and changes none.

## Impact

- `cmd/act`, `internal/act` and the act job in `.github/workflows/sandbox.yaml`, whose command now
  runs with the workspace group.
- `config/sandbox/trial.yaml` opens a little, so that a real run has a view and a patch.
- Not here, each a later Task: the model proxy and the real agent, making the patch in a container
  of its own, stopping Docker and removing sudo after setup, and any job that reads the patch.
