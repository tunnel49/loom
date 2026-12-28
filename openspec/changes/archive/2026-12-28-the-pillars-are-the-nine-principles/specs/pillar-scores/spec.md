## REMOVED Requirements

### Requirement: A pillar's score needs two measured metrics
**Reason**: One measured metric is enough now, and the pillars it names are gone.
**Migration**: "The pillars are the nine principles" and "One measured metric is enough for a pillar's score" take its place.

## ADDED Requirements

### Requirement: The pillars are the nine principles
The pillars SHALL be the nine principles of hyper-agentic engineering, in the order below.
`Work leads back to a Story` is under `Define and enforce the qualities you care about`,
`Designs hold as the factory wrote them` and `The factory's code holds as it was written` under
`The agent isn't done until the checks pass`, `Nobody had to approve it` under
`Humans spend their time on problems, not on reviewing`, and `The factory writes the code` under `No human reads or writes code`.

#### Scenario: A week with too few cases for any score
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the pillars are shown in this order:
  ```text
  Expand span and batch by improving the machinery
  Hand over goals, not tasks
  The agent sees and acts wherever a human can
  Fix the machinery, not the output
  Define and enforce the qualities you care about
  The agent isn't done until the checks pass
  Value flows faster as span and batch grow
  Humans spend their time on problems, not on reviewing
  No human reads or writes code
  ```
- **AND** the metric `Work leads back to a Story` has `0` good cases of `1` and isn't measured
- **AND** the pillar `Define and enforce the qualities you care about` has no score
- **AND** the pillar `Hand over goals, not tasks` has no score

### Requirement: One measured metric is enough for a pillar's score
A pillar's score SHALL be the harmonic mean of the scores of its measured metrics, shown with one decimal. Beside it SHALL stand how many
measured metrics it rests on, and with a single one also a warning that it rests on one metric only. All nine pillars SHALL
always be shown. One without a measured metric, or without any metric, SHALL have no score, and the scoring SHALL say so.

#### Scenario: Two measured metrics and one
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1` from the branch `implement/7-count-words`
- **AND** the pull request `loom#1` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** there are `4` more pull requests like `loom#1`
- **AND** the pull request `loom#100` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#100` from the branch `implement/8-count-lines`
- **AND** the pull request `loom#100` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** there are `9` more pull requests like `loom#100`
- **AND** the pull request `loom#200` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#200` from the branch `propose/9-count-pages`
- **AND** `ada` gave the pull request `loom#200` a review that is now `APPROVED`
- **AND** there are `4` more pull requests like `loom#200`
- **AND** the pull request `loom#300` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#300` from the branch `propose/10-count-books`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Designs hold as the factory wrote them` has `5` good cases of `6`, the share `83.3%` and the score `4`
- **AND** the metric `The factory's code holds as it was written` has `5` good cases of `15`, the share `33.3%` and the score `2`
- **AND** the pillar `The agent isn't done until the checks pass` has the score `2.7`
- **AND** the score of the pillar `The agent isn't done until the checks pass` rests on `2` measured metrics
- **AND** the metric `Work leads back to a Story` has `0` good cases of `10`, the share `0.0%` and the score `1`
- **AND** the pillar `Define and enforce the qualities you care about` has the score `1.0`
- **AND** the score of the pillar `Define and enforce the qualities you care about` rests on one metric only
- **AND** the metric `Nobody had to approve it` has `5` good cases of `10`, the share `50.0%` and the score `3`
- **AND** the pillar `Humans spend their time on problems, not on reviewing` has the score `3.0`
- **AND** the score of the pillar `Humans spend their time on problems, not on reviewing` rests on one metric only
- **AND** the metric `The factory writes the code` has `5` good cases of `5`, the share `100.0%` and the score `5`
- **AND** the pillar `No human reads or writes code` has the score `5.0`
- **AND** the score of the pillar `No human reads or writes code` rests on one metric only

#### Scenario: One of a pillar's two metrics is measured
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1` from the branch `implement/7-count-words`
- **AND** the pull request `loom#1` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** there are `4` more pull requests like `loom#1`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Designs hold as the factory wrote them` has `0` good cases of `0` and isn't measured
- **AND** the metric `The factory's code holds as it was written` has `5` good cases of `5`, the share `100.0%` and the score `5`
- **AND** the pillar `The agent isn't done until the checks pass` has the score `5.0`
- **AND** the score of the pillar `The agent isn't done until the checks pass` rests on one metric only
