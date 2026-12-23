# Design

## A repository without a FACTORY.md

The run goes on, and the job's log says that there is none.

- **Not a failure.** The file holds what helps the agent, not what keeps the run safe or its result
  right: the issue says what to build, and ci and review check it. No repository has the file when this
  merges, so failing would stop every run until each has one.
- **Not `CLAUDE.md` instead.** That would bring back the rules this change keeps away, in exactly the
  repositories where nobody has sorted them yet.

## How the text reaches the agent

Claude Code doesn't load a file named `FACTORY.md` by itself, so act puts it in the message, between the
step's instructions and the issue. act reads it from its own copy of the agent's view, so the step's
definition decides, as for any other file. The work package (loom#388) can take this over later.

## Keeping CLAUDE.md out

Leaving `CLAUDE.md` out of the definition isn't enough: the implement step opens all of `internal/` and
`cmd/`, and Claude Code loads a `CLAUDE.md` in a subfolder once the agent reads a file there.
`CLAUDE_CODE_DISABLE_CLAUDE_MDS=1` turns both off (tried on the pinned 2.1.352). The agent can still open
such a file itself, like any other.
