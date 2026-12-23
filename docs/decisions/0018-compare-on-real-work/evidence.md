Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0018 — Prompts and pipelines are compared on real work, and no person picks

Date: 2026-12-22 · Status: accepted (chosen 2026-12-22)

## Context
There are several ways to split a change into steps, and to word an agent's instructions. Little of
the published evidence measures what matters here, so Loom compares them itself, in A/B runs
([#305](https://github.com/tunnel49/loom/issues/305)). The first plan had a person rank some of the
diffs without knowing which run made them, and used a small fixed set of tasks. The first keeps a
person in the loop that the factory is meant to do without. The second favours whatever is tuned to
those few tasks.

Moving judgement from people to checks is the direction
[Hyper-Agentic Engineering](https://hyperagentic.org/) argues for. What we know of it and of the other
sources: [docs/sources.md](../../sources.md#the-direction).

## Decision
This applies once instructions go through the factory like any other change. The first baseline is a
starting point that only has to be good enough, and doesn't have to win a comparison first.

- **Nobody picks between diffs by hand.** A run is scored on the hidden acceptance tests, lines
  changed, tokens and minutes. Once review agents read the code, their findings can count too.
- **A shorter prompt gets a small advantage,** weighted much lower than any other measure.
- **Prompts are compared mostly on the work we actually do,** our own Tasks, not on a small fixed
  benchmark.
- **Variants are equal and compared blind.** A variant is one combination of prompt, model and tool
  version, under a neutral label. Whoever scores isn't told which one is older or in use. A model
  change is just another variant.
- **Runs are kept in an archive,** so that a later variant can be compared with earlier ones. What has
  already been run isn't run again.
- Comparing instructions is separate from writing them
  ([ADR 0017](../0017-instructions-from-a-specification/adr.md)).

## Consequences
- Nothing writes hidden acceptance tests yet: the implementing agent writes its own
  ([ADR 0021](../0021-one-step-per-task/adr.md)). Until a separate agent does, a run can't be scored on
  whether its code is right.
- Until review agents exist, nothing in the score says whether code is easy to read or fits the code
  around it, beyond how many lines changed.
- Real Tasks differ from each other, so one result says little. It takes many to tell two prompts
  apart.
- Still open, on [#305](https://github.com/tunnel49/loom/issues/305#issuecomment-7970872035): how
  the runs are set up, what the archive keeps and where it lives, the weights, and whether a public
  benchmark is kept in reserve for big changes such as a new model.
