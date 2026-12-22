## Why

GitHub's runner acts on every line of a job's output written as a workflow command. The act job
prints what the agent's container prints, so an agent could put errors of its own on the run page,
or stop the runner from reading the job's.

Task: [loom#341](https://github.com/tunnel49/loom/issues/341), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The output of the act job's containers is in its log as text only.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-artifacts`: adds the requirement "The containers' output is only text in the job's log".

It takes over the agent's part of "Nothing from the agent acts on the workflow" in the open change
`add-agent-sandbox`, which keeps the rest: `run-tests`' output, job outputs and non-public reads.

## Impact

- `internal/act`. The workflow doesn't change.
- How: GitHub's own `::stop-commands::` with a random token, as decided in D9 of
  `add-agent-sandbox`; so this change has no design of its own.
