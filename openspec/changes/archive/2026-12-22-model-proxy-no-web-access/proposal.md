## Why

The agent's container has no network, but a model request can make Anthropic's servers reach out for
the agent: a web search, a fetched page, an MCP server, an image given as a URL. With a subscription
token no Console setting turns these off, so the model proxy has to refuse them.

Task: [loom#349](https://github.com/tunnel49/loom/issues/349), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The model proxy forwards a request only if its tools, files and beta features are of the kinds the
  pinned Claude Code sends, none of which makes Anthropic reach out. It refuses any other, and says
  why.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `model-proxy`: adds "Nothing that makes Anthropic reach out" and "Only the beta features Claude
  Code uses". Both move here from the open change `add-agent-sandbox`, reworded as allow-lists.

## Impact

- `internal/modelproxy`: a request filter in Envoy, and a vendored JSON decoder for it.
- Nothing starts the proxy yet. The act job starting it with the real token is the next Task.
