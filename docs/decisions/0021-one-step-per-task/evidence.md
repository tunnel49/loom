Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0021 — A factory run is one Task, built in one implement step

Date: 2026-12-23 · Status: accepted as a starting point to test. Replaces
[ADR 0019](../0019-one-step-per-scenario/adr.md)

## Context
ADR 0019 gave each scenario of a change its own implement step. A main reason for splitting work at
all is to keep changes reviewable and analysable, not to make them faster or cheaper. Three things
speak against the scenario as the unit:

- **OpenSpec already divides a change differently,** in its task list (`tasks.md`). A step per scenario
  divides it a second time and leaves that list unused.
- **The task list is probably no good unit for a step either.** Its items order the work. They aren't
  written as pieces with a boundary and a result of their own.
- **Scenarios don't always divide the code.** [#321](https://github.com/tunnel49/loom/pull/321) has four
  scenarios and one fix. The first step would do all of it, and the other three would have nothing to
  change.

A Task does have a boundary: it is one change with one intent, in one pull request
([conventions.md](../../conventions.md#issues)). We also decide how big it is.

One study points the same way on cost. [What Do Additional Agents
Buy?](https://arxiv.org/abs/2612.28759) (University of Cambridge and Google Cloud AI Research, December
2026) compares one agent with teams of agents on tasks solved, cost and time. With the newest models it
tested, one well-tuned agent matched or beat the teams, usually cheaper and faster. With two
weaker models teams did better at searching documents, but not on code. The study didn't test steps in
sequence that each build one scenario, and it doesn't cover how easy a change is to review.

In four small local trials an agent built 2 to 6 scenarios in one step, correctly each time. Nothing was
compared, and the trials didn't measure how easy the changes were to review. The details are on
[#305](https://github.com/tunnel49/loom/issues/305#issuecomment-7982815282).

## Decision
- **One implement step per Task.** The step's scope is the whole change: all the frozen scenarios of one
  small OpenSpec change.
- **This increases the need to keep each Task tightly bounded.** With no smaller steps inside a run, the
  Task alone sets how much the agent takes on and how much a person reviews. A Task too big to review
  in one go is split into several Tasks, not into more steps.
- **This is a starting point to test, not a settled answer.** One step per scenario and one step per
  item in the task list are the variants to compare it with
  ([ADR 0018](../0018-compare-on-real-work/adr.md)).

The rest of ADR 0019 carries over unchanged, with the reasons given there:

- **One run delivers one change:** one Task, one small OpenSpec change, one pull request.
- **A separate agent writes the behaviour tests** from the frozen scenarios. It can't see the
  implementation. The implementing agent builds against those tests and may add unit tests of its own.
- **The implementing agent isn't told to work test-first,** until our own A/B runs say otherwise.
- **One run at a time per repo.** A run may use several sandboxes at once and handles that itself.

This is about the factory's agents. Loom's own development stays spec-first and test-first
(`CLAUDE.md`, `openspec/config.yaml`).

## Consequences
- How well this works depends on how Tasks are written. No check stops one that is too big.
- **It may also change how Tasks are sized.** What size works, for the agent and for the reviewer, is
  open, and something to learn from the runs. This record sets no limit.
- A run no longer needs several implement steps to build on each other. The behaviour test step still has
  to hand its tests to the implement step.
- A run leaves one patch for the whole Task, so a fault can be traced to the Task but not to a scenario.
  The comparison should show whether that matters
  ([how to measure it](https://github.com/tunnel49/loom/issues/305#issuecomment-7982729975)).
- The implement step's instructions still ask for one scenario, which fits the proof of concept. They
  change before the first Task with several.
- A better result for another way of splitting changes this decision.
- Not decided: whether a run waits for a person to approve the scenarios
  ([docs/factory-loop.md](../../factory-loop.md#not-decided-yet)).
