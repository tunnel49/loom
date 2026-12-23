## Why

The model proxy lets through the beta values seen in ordinary runs of the pinned Claude Code. It sends
two more in rarer ones: `fallback-credit-2026-06-01` when it asks again after an answer that the model
refused to give, and `token-counting-2024-11-01` when it counts the tokens of a large file. The proxy
refuses both. The first ends the step; the second only leaves a refusal in the log.

Task: [loom#420](https://github.com/tunnel49/loom/issues/420), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The proxy forwards these two values. Neither makes Anthropic reach out: the first
  [changes how a repeated request is billed](https://platform.claude.com/docs/en/build-with-claude/fallback-credit),
  the second is for the token count endpoint, which the proxy already forwards.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `model-proxy`: extends the requirement "Only the beta features Claude Code uses".

## Impact

- `internal/modelproxy/filter.lua`.
