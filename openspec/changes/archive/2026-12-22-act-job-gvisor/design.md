## Context

The setup needs root for the group and its mapping, so it is a workflow step and not part of the
act command, which runs unprivileged (docs/sandbox.md, "Inside the act job").

## Decisions

**One action, `.github/actions/sandbox-setup`, for ci and the act job.** ci's container tests then
run on a machine set up by the very code the act job uses, which is what shows that the setup
works: the act job itself runs on `main` only. Alternative: a script under `scripts/` that both
workflows call, which can't hand on outputs by name.

**It hands on what it made as outputs** (`runsc`, `workspace-gid`), not as variables set for every
later step, so a workflow shows which step uses them.
