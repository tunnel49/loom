## Why

The factory's agents share the limits of one Claude subscription with everything else that uses it. Claude Code
says in every run how much of them is used, but only in the middle of the act job's log. So nobody sees that the
next run may hit a limit, and nothing can read it without searching the log.

Task: [loom#480](https://github.com/tunnel49/loom/issues/480), part of
[loom#209](https://github.com/tunnel49/loom/issues/209).

## What Changes

- The run page shows how much of the 5-hour limit and of the weekly limit is used, and when each resets.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "The run page says how much of Claude's limits is used".

## Impact

- `internal/act`. The workflow files stay as they are.
- It is a notice of its own, beside the one with the figures of the agent's run (the change
  `show-how-the-agent-ended`), which comes at the end of the run and can be missing when this one isn't.
- `docs/sandbox.md` is brought up to date after the code.

What Claude Code 2.1.352, the pinned version, prints, one JSON object on one line among the others. It comes after
the model's first answer, and sometimes again later in the run, with newer figures. Fields left out here don't matter:

`{"type":"rate_limit_event","rate_limit_info":{"status":"allowed","unifiedWindows":{"five_hour":{"utilization":0.19,"resetsAt":1798060800,"status":"allowed"},"seven_day":{"utilization":0.71,"resetsAt":1798264800,"status":"allowed"}}}}`

`utilization` is the share that is used, and `resetsAt` is in seconds since 1970. Anthropic doesn't document
`unifiedWindows`, so a later version may leave it out or change it.
