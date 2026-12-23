# 0019 — A factory run is one change, built one scenario at a time

Date: 2026-12-20 · Status: replaced by [ADR 0021](../0021-one-step-per-task/adr.md), 2026-12-23
(chosen 2026-12-19 and 2026-12-20; written down 2026-12-22)

## Context
The factory on Temporal ([docs/factory-loop.md](../../factory-loop.md)) needs a rule for how much one
run takes on, how it is split between agents, and who writes the tests. Loom's own development is
test-first, so the obvious choice was to tell the agents to work that way as well.
[#305](https://github.com/tunnel49/loom/issues/305) gathered the evidence:

- [Birgitta Böckeler's experiment](https://martinfowler.com/articles/exploring-gen-ai/tdd-in-the-agent-loop.html),
  a small one, found no gain from telling an agent to work test-first, at several times the tokens.
- Giving an agent acceptance tests as its target does make its code more often correct.
- An agent that tests its own code shares its own blind spots. In one study, most failures were code
  that passed the agent's own tests and failed the held-out ones.
- Not all of it points the same way: in that same study, an agent that wrote its own tests first still
  beat one that didn't.

[docs/sources.md](../../sources.md#splitting-the-work-and-testing-it-adrs-0018-and-0021) says how well we
know each source, and which parts of this decision have none.

## Decision
- **One run delivers one change:** one Task, one small OpenSpec change, one pull request.
- **Inside it, one implement step per scenario.** Each step's whole scope is one frozen scenario.
- **A separate agent writes the behaviour tests** from the frozen scenarios. It can't see the
  implementation. The implementing agent builds against those tests and may add unit tests of its own.
- **The implementing agent isn't told to work test-first,** until our own A/B runs say otherwise.
- **One run at a time per repo.** A run may use several sandboxes at once and handles that itself.

This is about the factory's agents. Loom's own development stays spec-first and test-first
(`CLAUDE.md`, `openspec/config.yaml`).

## Consequences
- The proof of concept starts smaller: a single implement step for one scenario, whose agent writes
  its own tests. The behaviour test step and the step per scenario come after it.
- A repo's changes wait for each other. Running several at once adds more pain than value for now.
- Each choice is a default to test against another: the whole change in one step, and one agent
  writing both tests and code ([ADR 0018](../0018-compare-on-real-work/adr.md)). A better result there
  changes this decision.
- Not decided: whether a run waits for a person to approve the scenarios
  ([docs/factory-loop.md](../../factory-loop.md#not-decided-yet)).
