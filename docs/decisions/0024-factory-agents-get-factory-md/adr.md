# The factory's agents get FACTORY.md and no CLAUDE.md

**Decided:** what a factory agent is told about a repository is that repository's `FACTORY.md`. Its
`CLAUDE.md` is for work outside the factory and is never loaded for the agent. This replaces the point in
[ADR 0016](../0016-own-prompt-in-claude-code/adr.md) that `CLAUDE.md` stays loaded.

**For your change**
- `FACTORY.md` holds only facts about the code: where things are, how to build and test, and the rules
  for the code. How we work goes in `CLAUDE.md`, which includes the file with the line `@FACTORY.md`.
- A step's definition opens `/FACTORY.md`; the agent then gets the text in its message.
- A repository without the file doesn't stop a run. The act job's log says that there is none.

**Turned down**
- One `CLAUDE.md` that fits both: the repositories should also work for someone who isn't the factory,
  and that person needs rules the agent can't follow.
- `CLAUDE.md` where there is no `FACTORY.md`: it brings those rules back.

**Look again when** the work package ([#388](https://github.com/tunnel49/loom/issues/388)) carries these
facts, or Claude Code can load a file of another name.

**Evidence:** 2026-12-23. On [loom-e2e#41](https://github.com/tunnel49/loom-e2e/issues/41), 5 of the
agent's 7 tool calls went to an OpenSpec change that only `CLAUDE.md` and `openspec/config.yaml` ask for.
Claude Code 2.1.352 sent the model neither a root `CLAUDE.md` nor a subfolder's with
`CLAUDE_CODE_DISABLE_CLAUDE_MDS=1`, and both without it; a test in `internal/act` repeats this.
