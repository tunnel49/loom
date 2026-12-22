## Context

`internal/workspace`, `internal/container`, `internal/patch` and `internal/envelope` each do their
part and are tested on their own, the container under gVisor in ci. The act job joins them.

## Decisions

**The fixed command finds the files it may write and adds a line to each.** So one command works
for any definition, and a step that opens nothing writable gives an empty patch. Alternative: a
command in the definition, a new opening in the format for something only the trial needs.

**The job's command runs through `sudo -u "$USER"`, its settings passed on by name.** The runner
user joined the workspace group after the job's process started, and a new login is what gives a
process the group. `--preserve-env` takes names only, so no token is in a command line, where other
processes and sudo's log would see it.

**For now git makes the patch on the job's machine, not in a container of its own.**
`docs/sandbox.md` wants a throwaway container for both git steps. `internal/patch` already keeps
the workspace from configuring git, and the command is loom's own, so the container can wait. It
has to be there before a real agent runs.
