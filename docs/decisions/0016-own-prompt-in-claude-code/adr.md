# Factory agents run on our own prompt, in Claude Code

**Decided:** our prompt, `config/sandbox/prompt.md`, replaces Claude Code's built-in system prompt. Claude
Code stays the harness, kept as lean as it allows.

**For your change**
- The step's instructions and its issue come after the prompt. What only one step needs goes there.
- Keep the prompt under 1,000 words. That is a ceiling, not a length to fill.
- What the agent is told about a repo is in `FACTORY.md`
  ([0024](../0024-factory-agents-get-factory-md/adr.md)).
- A new version of Claude Code can change what else reaches the model: check it at each update.

**Turned down**
- Our text after the built-in prompt: the built-in one still applies, and much of it is wrong for an agent
  that runs alone.
- Another harness, such as [FreeHand](https://github.com/microsoft/FreeHand): its principles can be used
  without it.

**Look again when** another harness does the same work clearly better or cheaper
([0020](../0020-established-practices-not-vendors/adr.md)).

**Evidence:** 2026-12-22, [what still reaches the model](evidence.md) and
[the sources](../../sources.md#agent-instructions-and-prompts-adrs-0016-and-0017).
