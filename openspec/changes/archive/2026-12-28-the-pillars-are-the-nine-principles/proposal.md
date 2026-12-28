## Why

The command `pillars` groups its five metrics under Intake, Building and Trust, three of five pillars that we made up ourselves. What we
want to become good at is [hyper-agentic engineering](https://hyperagentic.org/#principles), which has nine principles, and ours don't
match them. So no score says how well we follow those, or where to put the effort.

A pillar with a single measured metric also gets no score, although one number says more than none. With the numbers that were counted by
hand for the week up to 2026-12-27, Trust had none for that reason.

More metrics, a dashboard and Grafana will build on the pillars' names, so they have to be the right ones first.

Task: [loom#953](https://github.com/tunnel49/loom/issues/953), part of [weave#85](https://github.com/tunnel49/weave/issues/85).

## What Changes

- The pillars are the nine principles, by their names and in their order. All nine are always shown, also those that have no metric yet.
- Each of the five metrics goes under one of the nine. The metrics keep their names, and are counted and scored as today.
- One measured metric is enough for a pillar's score, which is still the harmonic mean of those that are measured. Beside the score stands how
  many they are, and with a single one a warning.
- The word pillar stays, in the command, the package and the spec: a pillar is now one of the principles.

What the command prints, here with the numbers that were counted by hand:

```markdown
The pillars from 2026-12-20 10:00 to 2026-12-27 10:00 UTC

| Pillar | Metric | Good cases | All cases | Share | Score |
|---|---|---|---|---|---|
| Define and enforce the qualities you care about | Work leads back to a Story | 329 | 375 | 87.7% | 4 |
| The agent isn't done until the checks pass | Designs hold as the factory wrote them | 4 | 10 | 40.0% | 2 |
| The agent isn't done until the checks pass | The factory's code holds as it was written | 28 | 70 | 40.0% | 2 |
| Humans spend their time on problems, not on reviewing | Nobody had to approve it | 0 | 375 | 0.0% | 1 |
| No human reads or writes code | The factory writes the code | 63 | 204 | 30.9% | 2 |

| Pillar | Score | Measured metrics |
|---|---|---|
| Expand span and batch by improving the machinery | none, it has no metric yet | 0 |
| Hand over goals, not tasks | none, it has no metric yet | 0 |
| The agent sees and acts wherever a human can | none, it has no metric yet | 0 |
| Fix the machinery, not the output | none, it has no metric yet | 0 |
| Define and enforce the qualities you care about | 4.0 | 1, the score rests on one metric only |
| The agent isn't done until the checks pass | 2.0 | 2 |
| Value flows faster as span and batch grow | none, it has no metric yet | 0 |
| Humans spend their time on problems, not on reviewing | 1.0 | 1, the score rests on one metric only |
| No human reads or writes code | 2.0 | 1, the score rests on one metric only |
```

- The metrics are in the order of their pillars, so `The factory writes the code` now comes last.
- A pillar that has metrics, none of them measured, has `none, none of its metrics is measured` as its score, as today, and `0` beside it.
- The heading, and the row of a metric that isn't measured, stay as they are.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `pillar-scores`: removes "A pillar's score needs two measured metrics". "The pillars are the nine principles" and "One measured metric is enough
  for a pillar's score" are added and take its place. The other requirements hold.

It is removed and not modified, because its name would no longer be true, and the test that runs the spec can't follow a requirement to a new name.

## New sentences

The scenarios run as tests, and no sentence of the glossary speaks of the pillars' order or of how many metrics a score rests on. These
three are new, for the section "Sentences about the pillars", under "After the run":

- `the pillars are shown in this order:`: the command succeeded, and the table of the pillars' scores has exactly these, one on each line.
- `the score of the pillar {} rests on {} measured metrics`: the command succeeded, and beside that pillar's score stands that number, with no
  warning.
- `the score of the pillar {} rests on one metric only`: the command succeeded, and beside that pillar's score stand the number 1 and the
  warning.

## Impact

- `internal/pillars` and the section "Score the pillars" in `docs/usage.md`. What is asked of GitHub doesn't change, and no other program reads the
  output yet.
- The test that runs the spec, `TestSpec` in `internal/pillars`, names this change too, beside the one it names today. The code of the new
  sentences goes where that of the other sentences about the pillars is at the time of the build.
- **Before the build, by hand:** the three sentences are added to `openspec/specs/glossary.md`, which neither the agent that wrote this proposal nor the
  one that builds it can change. Their code can't be there first, since it reads what this change prints. So the building agent writes it, to the
  meanings above.

Not in this change: new metrics, another way of counting one, and sending the scores anywhere.
