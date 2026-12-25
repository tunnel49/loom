## Why

The agent can change the files it is given and add new ones, but it can't delete, rename or move one. So no change
that moves code or removes a command can be built by the factory. The cause is the sticky bit that every folder with
a writable file gets: in such a folder only a file's owner can remove it, and the agent doesn't own the commit's files.

Task: [loom#456](https://github.com/tunnel49/loom/issues/456), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- In a folder that the definition opens whole, as `/internal/` does, the agent can delete, rename and move files and
  folders.
- A folder of which the definition opens only some files, as `/docs/*.md` does, stays as it is: the agent can change
  those files and add others, and remove none.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "The agent can delete and rename files where the definition opens a folder".

## Impact

- `internal/workspace`, `docs/sandbox.md`. No step's definition changes: finalize already holds a deleted path to the
  policy, as it does a changed one.
- Some tests in `internal/workspace` expect the sticky bit on a folder that is opened whole. They say what holds until
  now, and change with this.
- Claude Code's Edit and Write save a file by renaming a new one over it where they can, and write into the old one
  where they can't. In a folder opened whole they now can, so the file they leave is a new one, owned by the agent.
- The tests that start the agent's container need Podman and gVisor. They skip themselves in the agent's sandbox
  and run in ci.
