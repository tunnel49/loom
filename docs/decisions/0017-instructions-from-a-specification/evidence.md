Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0017 — Agent instructions start from a specification and principles

Date: 2026-12-22 · Status: accepted (chosen 2026-12-22)

## Context
The factory's agents need instructions: a baseline prompt
([ADR 0016](../0016-own-prompt-in-claude-code/adr.md)), each step's own, and skills. The first draft of a
baseline was a list of rules, with nothing saying what the rules were meant to achieve. Such a list
can't be judged, and it only grows. Models also treat whatever they are told as a requirement, so
each extra line costs something.

Anthropic already has a
[guide to writing skills](https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices)
and a skill for it, skill-creator. What we took from them and from the studies behind the principles,
and which principles are our own, is in
[docs/sources.md](../../sources.md#agent-instructions-and-prompts-adrs-0016-and-0017).

## Decision
This is the method for when instructions are ordinary work in the factory: agents write, test and
review them, like any other change. The first baseline comes before that. It is a starting point that
only has to be good enough, and isn't held to all of this.

- **The specification comes first:** what must be true when the agent is done, and how anyone could
  see it. No instruction text is written before that.
- **We use Anthropic's guide and skill-creator as they are,** and don't write a skill of our own for
  this. They are today's established practice, and can be replaced
  ([ADR 0020](../0020-established-practices-not-vendors/adr.md)). Our principles are given beside the skill,
  as instructions, and not put inside it.
- **The principles:**
  1. Start from the outcome.
  2. Give the goal and the reason, not the method.
  3. Everything mentioned becomes a requirement, so name only what should be acted on.
  4. Write only what the agent can't know or would get wrong.
  5. Leave out what the setup (the sandbox, the checks) already ensures.
  6. Say each thing once, without contradictions.
  7. Say when to stop: "I couldn't, because…" is a valid result.
- **The principles hold no metrics.** Whether one text works better than another is a separate
  question: [ADR 0018](../0018-compare-on-real-work/adr.md).

## Consequences
- An instruction text is reviewed against its specification, and a line that serves nothing in it
  goes.
- skill-creator drafts before it writes tests. So the specification is written down, and the test
  cases chosen, before it is asked for a draft.
- Where instructions shared by several repos live is not decided here
  ([#110](https://github.com/tunnel49/loom/issues/110),
  [#364](https://github.com/tunnel49/loom/issues/364)).
