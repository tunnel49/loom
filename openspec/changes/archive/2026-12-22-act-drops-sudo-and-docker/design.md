## Context

The removal is decided in docs/sandbox.md, "Inside the act job". Tried on a hosted runner
(Ubuntu 26.04, [run](https://github.com/tunnel49/loom/actions/runs/51099344877) and the one after
it, 2026-12-22): the user's sudo comes from `/etc/sudoers.d/runner` alone, its password is locked,
systemd refuses it to start Docker again, and rootless Podman still works.

## Decisions

**The removal is the first thing the act command's own process does, not a step of its own.** The
command gets the workspace group by being started through `sudo -u "$USER"`, which has to happen
while there still is sudo. So a script, started that way, removes both and then becomes the
command. Alternative: a step after setup; it would leave the command without the group.

**The act command checks the result itself.** It tries sudo and Docker before it opens anything,
and stops if either answers. The runner image is GitHub's and changes weekly: a second grant or
another socket would otherwise go unnoticed. Alternative: the script checks; then a workflow that
doesn't call the script would run the agent with both.
