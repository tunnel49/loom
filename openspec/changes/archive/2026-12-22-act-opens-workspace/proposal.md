## Why

The prepare job uploads a step's commit encrypted, but no job reads it: the act job runs in a
workflow of its own and only gets the agent's image. Before anything can run on the commit, the act
job has to open what prepare packed.

Task: [loom#328](https://github.com/tunnel49/loom/issues/328), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The act job runs after the prepare job, in the same workflow run, and unpacks the commit's files
  from that run's encrypted artifact.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-artifacts`: adds the requirement "The act job opens the workspace prepare packed".

## Impact

- One workflow with both jobs replaces the workflows `prepare` and `act`.
- The Cloud KMS key's grant for the environment `act`
  ([tackler#213](https://github.com/tunnel49/tackler/issues/213)) gets its first user, and the first
  decryption with the real key.
- Not here: the step's definition, which the act job reads once it builds the agent's view; gVisor
  on the job's machine; running a command; the patch.
