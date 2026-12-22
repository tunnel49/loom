## Why

The commit can be packed for the act job and encrypted with Loom's Cloud KMS key, but no job does
either, so nothing hands the act job a workspace.

Task: [loom#326](https://github.com/tunnel49/loom/issues/326), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The prepare job exists: it uploads a step's commit and definition, both encrypted, as its run's
  artifact.

## Capabilities

### New Capabilities

- `step-artifacts`: how a step's artifacts are handed on and kept from third parties. It gets the
  requirement "Every artifact is encrypted", moved here from the change `add-agent-sandbox`, and
  "The prepare job hands on the step's commit".

### Modified Capabilities

None.

## Impact

- A workflow for the prepare job, and the code it runs.
- The Cloud KMS key and the workload identity provider from
  [tackler#213](https://github.com/tunnel49/tackler/issues/213) get their first user.
- A step definition that opens nothing, `trial`, so the job can run before a real step has one.
- Not here: the act job reading the artifact, and any real step's definition.
