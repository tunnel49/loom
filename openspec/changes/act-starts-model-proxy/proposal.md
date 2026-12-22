## Why

The model proxy is built, but nothing starts it, so nothing in the sandbox can reach the model yet.
Nobody has seen it work with the real token and the real Anthropic either.

Task: [loom#351](https://github.com/tunnel49/loom/issues/351), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The act job starts the model proxy with the subscription token and points Claude Code in the
  agent's container at it. The step's fixed command also asks the model one fixed question, so each
  run shows that the way to the model works.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `model-proxy`: adds "Claude Code in the agent's container reaches the model".
- `agent-sandbox`: "The act job runs the step in the agent's container" says that the fixed command
  also asks the model a question.
- `step-artifacts`: "The containers' output is only text in the job's log" covers the proxy's log.

## Impact

- `internal/act`, `internal/container`, `internal/modelproxy`, `.github/workflows/sandbox.yaml`.
- The act job gets the organization secret `CLAUDE_CODE_OAUTH_TOKEN`. Each run uses a little of the
  subscription.
- A real agent on a scenario is the next Task.
