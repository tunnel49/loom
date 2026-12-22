## Why

Git makes the step's patch on the act job's own machine, where the job's tokens are, and it reads
files the agent wrote. That is enough while the command is loom's own, not once a real agent runs.

Task: [loom#339](https://github.com/tunnel49/loom/issues/339), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The act job makes the patch in a container of its own, once the agent's has stopped.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-artifacts`: adds the requirement "The patch is made in a container of its own".

What a patch records (links as links, no `.git`) is a requirement of the open change
`add-agent-sandbox` and stays as it is.

## Impact

- `internal/patch` and `internal/act`. The workflow doesn't change.
- The act job pulls one more image, a public one that holds git.
- Not here, each a later Task: the model proxy and the real agent, and stopping Docker and
  removing sudo after setup.
