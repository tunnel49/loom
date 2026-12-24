## Why

An agent that works for more than about five minutes loses everything it made. The act job signs in to Google Cloud
before the agent starts, and has Cloud KMS encrypt the result after it has ended. The token of that sign-in is derived
from GitHub's, and lasts only as long as that one does, which is five minutes. The job was written as if it lasted an
hour. In the run for loom#459 on 2026-12-23 the agent finished well after 405 seconds, Cloud KMS answered 401, and the
patch was gone. The bigger a Task is, the surer it is to be lost.

Task: [loom#604](https://github.com/tunnel49/loom/issues/604), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The act job has Cloud KMS wrap the keys for its result and its report before the agent starts, and makes no call to it
  after. When Cloud KMS refuses, the job now fails before the agent has cost anything.
- What is uploaded keeps its form, so prepare and finalize stay as they are.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-artifacts`: adds the requirement "A long run's result isn't lost".

## Impact

- `internal/envelope` and `internal/act`. `envelope.Seal` makes a fresh data key, has Cloud KMS wrap it and encrypts
  with it, all in one call. The first two have to be possible ahead of the third. Each file still gets a data key of its
  own, used once.
- Until they are used, the keys are only in the memory of the act job's own process, which already holds the model's
  token there. They are never given to the agent's container or the one that makes the patch, written to disk or printed.
- Findings are handed on in the same way as a patch, so they are covered too.
- `docs/sandbox.md`.
- The comment in `.github/workflows/sandbox.yaml` that says the sign-in is good for an hour is corrected by hand, in the
  pull request that archives this change. No other workflow file changes.
