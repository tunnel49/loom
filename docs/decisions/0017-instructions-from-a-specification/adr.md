# Agent instructions start from a specification and principles

**Decided:** before any instruction is written, it is written down what must be true when the agent is done,
and how anyone could see it.

**For your change**
- Use Anthropic's guide and skill-creator as they are. Give our principles beside them:
  1. Start from the outcome.
  2. Give the goal and the reason, not the method.
  3. Everything mentioned becomes a requirement, so name only what should be acted on.
  4. Write only what the agent can't know or would get wrong.
  5. Leave out what the sandbox and the checks already ensure.
  6. Say each thing once, without contradictions.
  7. Say when to stop: "I couldn't, because…" is a valid result.
- Choose the test cases before the first draft.
- A line that serves nothing in the specification goes, once that is shown ([0037](../0037-removing-an-instruction-takes-a-case/adr.md)).

**Turned down**
- A list of rules: nothing says what it should achieve, so it can't be judged and only grows.
- A skill of our own for writing instructions: a good one exists.

**Look again when** comparisons ([0018](../0018-compare-on-real-work/adr.md)) show that a principle doesn't
help.

**Evidence:** 2026-12-22, [the reasoning](evidence.md) and
[the sources](../../sources.md#agent-instructions-and-prompts-adrs-0016-and-0017).
