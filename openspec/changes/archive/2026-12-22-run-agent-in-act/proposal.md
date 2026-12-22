## Why

Everything around the agent works on `main`: the workspace, its container, the way to the model, the
patch. But the command in the container is still a fixed one of loom's, so no agent has done any work
there yet.

Task: [loom#353](https://github.com/tunnel49/loom/issues/353), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The act job runs Claude Code, unattended, on the instructions in the step's definition. It takes
  the place of the fixed command.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: "The act job runs the step in the agent's container" runs an agent instead of a
  fixed command; adds "A step's definition says what its agent does".
- `model-proxy`: "Claude Code in the agent's container reaches the model" is about the agent, not
  the fixed command's question.

## Impact

- `internal/act`, `internal/definition`, `internal/prepare`, `internal/modelproxy` (one more beta
  value of Claude Code's), `config/sandbox/trial.yaml`.
- Each run uses the subscription for a whole agent, not one question.
- Not here: running a repo's tests in the agent's container
  ([loom#354](https://github.com/tunnel49/loom/issues/354)), another repo and its issue
  ([loom#355](https://github.com/tunnel49/loom/issues/355)).
