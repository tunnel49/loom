Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0016 — Factory agents run on our own prompt, in Claude Code

Date: 2026-12-22 · Status: accepted (chosen 2026-12-22). The first baseline is
`config/sandbox/prompt.md` ([#369](https://github.com/tunnel49/loom/issues/369))

## Context
The sandbox runs Claude Code on a step's instructions (`internal/act`,
[docs/sandbox.md](../../sandbox.md)). Claude Code puts its own system prompt in front of them. That
prompt is written for Claude Code in general, and much of it works against what the factory wants
from an agent that runs alone. Before the sandbox writes any code, its agents need a baseline of
our own.

Options considered:

| Option | Why, or why not |
|---|---|
| Add ours after the built-in prompt | The built-in one still applies, conflicts included |
| **Replace the built-in prompt, keep Claude Code** | Our text decides; the tools, the login and the sandbox work stay as they are |
| Another harness, such as [FreeHand](https://github.com/microsoft/FreeHand) | What we want from it is its principles, a thin harness and a short prompt, and those can be used without it |

How well we know these sources: [docs/sources.md](../../sources.md#agent-instructions-and-prompts-adrs-0016-and-0017).

## Decision
- Our baseline prompt **replaces** Claude Code's built-in system prompt for every factory agent.
  The step's own instructions and its issue come after it, as today.
- **Claude Code stays the harness,** kept as lean as it allows. We don't adopt FreeHand.
  This is today's choice, not a commitment to the vendor
  ([ADR 0020](../0020-established-practices-not-vendors/adr.md)).
- **The repo's `CLAUDE.md` stays loaded.** It is instructions, not harness, and the repos are
  trusted to follow our conventions.
  *Replaced 2026-12-23 by [ADR 0024](../0024-factory-agents-get-factory-md/adr.md): the agent gets
  `FACTORY.md` instead.*
- The first baseline is **under 1,000 words**. That is a ceiling, not a length to fill, and doesn't
  count the step's instructions or `CLAUDE.md`. Getting much shorter takes tuning, which comes later.
- **No agent writes code in the sandbox until the baseline is in place.** It only has to be a
  good enough starting point. How later ones are made:
  [ADR 0017](../0017-instructions-from-a-specification/adr.md).

## Consequences
- What the built-in prompt did well is ours to notice and replace.
- Some of Claude Code's text still reaches the model: a line saying what it is, the tools'
  descriptions, a block about the machine, and a line telling the model that `CLAUDE.md` overrides
  default behaviour (measured on 2.1.352). A new version of Claude Code can change this, so a
  version bump checks it again.
- A `CLAUDE.md` that asks for something a step can't do gets fixed in its repo, rather than
  overruled by the prompt. `loom-e2e`'s is the first: it asks for a spec change with every change
  in behaviour, and the implement step can't change specs.
