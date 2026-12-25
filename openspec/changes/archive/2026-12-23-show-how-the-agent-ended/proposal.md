## Why

What a run of an agent took is only in the last line of its output, deep in the act job's log. Comparing runs
means opening each log. When the agent fails, the run page says `exit status 1` and not why, though Claude
Code gives the reason in that same line.

Task: [loom#441](https://github.com/tunnel49/loom/issues/441), part of
[loom#209](https://github.com/tunnel49/loom/issues/209).

## What Changes

- The run page shows the agent's turns, its time, its tokens and its cost.
- When the agent fails, the error on the run page gives Claude Code's reason beside the exit status.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "The run page says how the agent's run went".

## Impact

- `internal/act`. The workflow files stay as they are.
- `docs/sandbox.md` is brought up to date after the code.

What Claude Code 2.1.352, the pinned version, prints as its last line of output, one JSON object on one line.
Fields left out here don't matter, and their order varies:

- An agent that finished:
  `{"type":"result","subtype":"success","is_error":false,"num_turns":15,"duration_ms":245288,"total_cost_usd":0.2376139,"usage":{"input_tokens":26,"cache_creation_input_tokens":21787,"cache_read_input_tokens":206039,"output_tokens":12981},"result":"the agent's report"}`
- One that reached its limit of turns, with exit status 1 and no `result`:
  `{"type":"result","subtype":"error_max_turns","is_error":true,"num_turns":61,"errors":["Reached maximum number of turns (60)"]}`
- One that Anthropic refused, with exit status 1, no `errors`, and `success` as its `subtype` all the same:
  `{"type":"result","subtype":"success","is_error":true,"num_turns":1,"result":"Failed to authenticate. API Error: 401 Invalid bearer token"}`

The last two have the figures too.
