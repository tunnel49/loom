**Replaced by [0029](../0029-provisional-the-agent-can-run-its-scenarios/adr.md)**, 2026-12-23.

# Provisional: an agent builds the OpenSpec change its issue names

**Decided:** the issue names the OpenSpec change to build, and nothing is copied into the issue. When the run
starts, the change's proposal, specs and task list are put into the agent's message, from the commit it
works on. An issue that names none is given as it is.

**For your change**
- The change is merged to the target's `main` before the run.
- The agent gets neither `design.md` nor the issue's text then. What it must hold to goes in the proposal or the specs.
- One run does the whole task list, so every task is one the agent can do in its sandbox.
- A step may open `openspec/specs/`, how things work today. `openspec/changes/` stays closed.

**Turned down**
- A work package attached to the issue, with goal, scenarios, tasks and limits: built and tried, and it was
  the OpenSpec change over again, with automation to copy it and a check for when the two differ.
- The same package under a heading in the issue: the same copy, with a less clear end.
- Letting the agent look the change up: `openspec/changes/` also holds other work in progress.

**Look again when** the first run on a named change in loom-e2e is done, or an agent's report asks for
something that only the issue or the design held.

**Evidence:** 2026-12-23. None for giving an agent a whole change: no run has done it. It couldn't wait, because
the scenarios have to reach the agent somehow and copying them had already gone wrong. Tried: the attached
package, and an open `openspec/changes/`, which cost
[loom-e2e#41](https://github.com/tunnel49/loom-e2e/issues/41) 5 of its 7 tool calls
([#388](https://github.com/tunnel49/loom/issues/388)).
