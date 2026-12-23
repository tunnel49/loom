# An agent's task comes from its issue's work package

**Decided:** a factory agent is told what the issue and the action say, and nothing else. The issue's part is
one document attached to it, the artifact named `Work package`, given word for word. It has a
fixed structure: goal, scenarios (or "done when"), tasks and limits. The action's part is the
step's definition. The repository is only the file system the agent works in.

**For your change**
- What the agent must know about its change goes in the artifact, also what follows from a decision. What holds
  for every run of a step goes in its definition.
- The scenarios and the task list stand in the artifact. Automation is to copy them there from the approved
  OpenSpec change, and a run is to stop when they differ. Nobody edits the copy.
- Every task is one the agent can do in its sandbox, since it gets the list and does all of it in one run.
- A step may open `openspec/specs/`, how things work today. It never opens `openspec/changes/`.
- `FACTORY.md` stays beside the package ([0024](../0024-factory-agents-get-factory-md/adr.md)).

**Turned down**
- The issue names the change and the agent reads it: the task would then not be in the issue.
- The issue's text, or a section of it: other things come along, or its end is unclear.
- A file dropped into the text: no versions or known author, and automation can't upload it.
- A model's summary: it can drop or bend a limit.

**Look again when** GitHub changes issue artifacts (public preview), or
[#305](https://github.com/tunnel49/loom/issues/305) has compared runs with and without `openspec/specs/`.

**Evidence:** 2026-12-23, [#388](https://github.com/tunnel49/loom/issues/388).
