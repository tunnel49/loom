## Why

The agent's container has no network and holds no credential, so Claude Code can't reach the model
from it. It needs a proxy outside the container that adds the credential itself.

Task: [loom#347](https://github.com/tunnel49/loom/issues/347), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- A model proxy that runs outside the agent's container. The agent reaches it through a socket; it
  forwards requests for the messages endpoints to Anthropic with the model credential added, and
  refuses every other request.

## Capabilities

### New Capabilities

- `model-proxy`: which model requests the agent's proxy forwards to Anthropic, and how the
  credential is added.

### Modified Capabilities

None. The two requirements move here from the open change `add-agent-sandbox`, which keeps the
rules about what a request may ask Anthropic to do.

## Impact

- New package `internal/modelproxy`, which runs Envoy's official image.
- Nothing starts the proxy yet. Not here, each a later Task: refusing requests that make Anthropic
  reach out (server tools, MCP servers, URL sources, unknown beta headers), the act job starting
  the proxy with the organization secret `CLAUDE_CODE_OAUTH_TOKEN`, and the real agent.
