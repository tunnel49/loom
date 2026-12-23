# Provisional: an agent builds the OpenSpec change its issue names, and can run its scenarios

**Decided:** the issue names the OpenSpec change to build. The agent gets the change's proposal, specs and task list
in its message, from the commit it works on. It also finds that change's specs as files, to read and to run. An
issue that names no change is given as it is. This replaces
[0025](../0025-provisional-the-issue-names-its-change/adr.md), which kept the files closed.

**For your change**
- The change is merged to the target's `main` before the run.
- The agent that builds gets neither `design.md` nor the issue's text. What it must hold to goes in the proposal or
  the specs.
- One run does the whole task list, so every task is one the agent can do in its sandbox.
- The rest of `openspec/changes/` stays closed to that agent, and it can change nothing in `openspec/`.

**Turned down**
- Keeping the specs closed: only ci could then run the scenarios, after the agent is done.
- Opening all of `openspec/changes/`: it holds other work, and one agent spent 5 of its 7 tool calls there.
- Copying the change into the issue: the copy and the change came to differ.

**Look again when** an agent loses time in the opened files, or a factory pull request archives its change itself
([#460](https://github.com/tunnel49/loom/issues/460)).

**Evidence:** 2026-12-23. The factory built two changes in loom from the message alone
([#440](https://github.com/tunnel49/loom/issues/440), [#441](https://github.com/tunnel49/loom/issues/441)). Opening
the specs hasn't been tried. It can't wait, since the first change whose scenarios run needs it
([#284](https://github.com/tunnel49/loom/issues/284)).
