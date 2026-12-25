## Why

In loom and tackler, whose object IDs are SHA-256, finalize refuses every patch that holds a binary file,
changed or new: `cannot apply binary patch to 'x.bin' without full index line`. The act job makes each patch in
a SHA-1 repository of its own, and git takes a binary change only when the patch's object IDs have the format of
the repository it is applied in. The agent's other changes are lost with it.

Task: [loom#442](https://github.com/tunnel49/loom/issues/442), for the bug
[loom#378](https://github.com/tunnel49/loom/issues/378).

## What Changes

- The act job makes the patch in the object format of the step's commit.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: adds the requirement "A binary change is taken in every repository".

## Impact

- `internal/prepare`, `internal/act` and `internal/patch`.
- The workflow files stay as they are. The act job has the commit's files but not its repository or its ID, so
  what it has to know of either comes from the prepare job, which has the checkout. All the files that prepare
  leaves in its `UPLOAD_DIR` reach act's `ARTIFACT_DIR`, and each one is encrypted.
- The script in `internal/patch` names git's empty tree by its SHA-1 ID. In a SHA-256 repository that ID is
  another one; `internal/result` gets it from git.
- The tests that make a patch in its container need Podman and gVisor. They skip themselves in the agent's
  sandbox and run in ci.
