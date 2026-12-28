# pillar-scores Specification

## Purpose

Says how the scores of the project's pillars are worked out from our pull requests, so that the same week gives the same numbers
to whoever asks.

## Requirements

### Requirement: The pull requests of one week are counted
The scoring SHALL count the pull requests that were merged, or closed without a merge, in the seven days before the end it is given,
or before now when it is given none. The first moment of the week SHALL belong to it, and its end SHALL NOT. It SHALL count those of
`loom`, `tackler`, `weave`, `temple`, `loom-e2e` and `dialekt` in `tunnel49` together, and miss nothing because GitHub gives a list in
pages.

#### Scenario: The edges of the week
- **GIVEN** the pull request `loom#1` was merged at `2026-12-20T10:00:00Z`
- **AND** there are `4` more pull requests like `loom#1`
- **AND** the pull request `loom#10` was merged at `2026-12-20T09:59:59Z`
- **AND** the pull request `loom#11` was merged at `2026-12-27T10:00:00Z`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Nobody had to approve it` has `5` good cases of `5`, the share `100.0%` and the score `5`

#### Scenario: Every repository
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `tackler#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `weave#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `temple#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom-e2e#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `dialekt#1` was merged at `2026-12-26T09:00:00Z`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Nobody had to approve it` has `6` good cases of `6`, the share `100.0%` and the score `5`

#### Scenario: More than GitHub gives at once
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** there are `249` more pull requests like `loom#1`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Nobody had to approve it` has `250` good cases of `250`, the share `100.0%` and the score `5`

### Requirement: A share becomes a score
A metric's share SHALL be its good cases out of all its cases. A share under 20% SHALL score 1, from 20% 2, from 50% 3, from 80% 4 and
from 95% 5. The exact share SHALL count, and not the one shown, which is rounded to one decimal. A metric with fewer than five cases
SHALL have no share and no score, and the scoring SHALL say that it isn't measured. The two counts SHALL always be shown.

#### Scenario: A share on an edge
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** there are `18` more pull requests like `loom#1`
- **AND** the pull request `loom#100` was merged at `2026-12-26T09:00:00Z`
- **AND** `ada` gave the pull request `loom#100` a review that is now `APPROVED`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Nobody had to approve it` has `19` good cases of `20`, the share `95.0%` and the score `5`

#### Scenario: Fewer than five cases
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** there are `3` more pull requests like `loom#1`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Nobody had to approve it` has `4` good cases of `4` and isn't measured
- **AND** the metric `Designs hold as the factory wrote them` has `0` good cases of `0` and isn't measured

### Requirement: Work leads back to a Story
Every merged pull request SHALL be a case of `Work leads back to a Story`. It is good when an issue that its text names is a Story or
has one above it, at any height and in any repository. The text names an issue in a line that begins with `Closes` or `Refs`, by
number, by repository and number, or by address. A number alone is in the pull request's own repository. One such issue is enough. A
pull request, or an issue that isn't there, leads to none.

#### Scenario: A Story further up
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `loom#1` has the line `Closes tunnel49/loom#848`
- **AND** the issue `loom#848` is a `Task`
- **AND** the issue `loom#848` is under `loom#800`
- **AND** the issue `loom#800` is a `Bug`
- **AND** the issue `loom#800` is under `weave#85`
- **AND** the issue `weave#85` is a `Story`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Work leads back to a Story` has `1` good cases of `1` and isn't measured

#### Scenario: Each way to name an issue
- **GIVEN** the pull request `dialekt#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `dialekt#1` has the line `Refs #471`
- **AND** the issue `dialekt#471` is a `Story`
- **AND** the pull request `loom#2` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `loom#2` has the line `Refs tunnel49/weave#85`
- **AND** the pull request `loom#3` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `loom#3` has the line `Closes https://github.com/tunnel49/weave/issues/85`
- **AND** the issue `weave#85` is a `Story`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Work leads back to a Story` has `3` good cases of `3` and isn't measured

#### Scenario: One of several issues
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `loom#1` has the line `Closes #848`
- **AND** the text of the pull request `loom#1` has the line `Refs #471`
- **AND** the issue `loom#848` is a `Task`
- **AND** the issue `loom#471` is a `Story`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Work leads back to a Story` has `1` good cases of `1` and isn't measured

#### Scenario: No way to a Story
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `loom#1` has the line `Closes #848`
- **AND** the issue `loom#848` is a `Task`
- **AND** the pull request `loom#2` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `loom#2` has the line `This is like #471`
- **AND** the issue `loom#471` is a `Story`
- **AND** the pull request `loom#3` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `loom#3` has the line `Refs #999`
- **AND** the pull request `loom#4` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `loom#4` has the line `Refs #1`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Work leads back to a Story` has `0` good cases of `4` and isn't measured

### Requirement: The factory writes the code
Every merged pull request that changes code SHALL be a case of `The factory writes the code`. It is good when
`tunnel49-loom-finalize[bot]`, the factory, opened it. Code is a file outside the folder `openspec/` whose name ends in `.go`, `.rs`,
`.ts`, `.tsx`, `.mts`, `.cts`, `.js`, `.jsx`, `.mjs`, `.cjs`, `.tf`, `.tofu`, `.sh`, `.bash` or `.py`. A file that was added, deleted or
renamed is changed too.

#### Scenario: Code by the factory and by a person
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1` from the branch `implement/7-count-words`
- **AND** the pull request `loom#1` changed the files:
  ```text
  README.md
  internal/count/count.go
  ```
- **AND** the pull request `tackler#2` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `tackler#2` changed the files:
  ```text
  tofu/main.tofu
  ```
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory writes the code` has `1` good cases of `2` and isn't measured

#### Scenario: No code
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#1` changed the files:
  ```text
  .github/workflows/ci.yaml
  docs/usage.md
  openspec/changes/count-words/try.py
  ```
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory writes the code` has `0` good cases of `0` and isn't measured

### Requirement: The factory's work holds as it was written
Every pull request that the factory opened, merged or closed, SHALL be a case of `Designs hold as the factory wrote them` when its
branch begins with `propose/`, and of `The factory's code holds as it was written` when its branch begins with `implement/` and it
changes code. It is good when it was merged and each commit is the factory's. A commit with more than one parent merges `main` and
SHALL NOT count, whoever made it. One whose author GitHub doesn't know is someone else's.

#### Scenario: Designs that held and that didn't
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1` from the branch `propose/7-count-words`
- **AND** the pull request `loom#2` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#2` from the branch `propose/8-count-lines`
- **AND** the pull request `loom#2` also has a commit by `ada`
- **AND** the pull request `loom#3` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#3` from the branch `propose/9-count-pages`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Designs hold as the factory wrote them` has `1` good cases of `3` and isn't measured

#### Scenario: Main merged into the branch
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1` from the branch `implement/7-count-words`
- **AND** the pull request `loom#1` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** `ada` merged main into the pull request `loom#1`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory's code holds as it was written` has `1` good cases of `1` and isn't measured

#### Scenario: Pull requests that don't belong to either
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1` from the branch `implement/7-count-words`
- **AND** the pull request `loom#2` was merged at `2026-12-26T09:00:00Z`
- **AND** `ada` opened the pull request `loom#2` from the branch `propose/8-count-lines`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory's code holds as it was written` has `0` good cases of `0` and isn't measured
- **AND** the metric `Designs hold as the factory wrote them` has `0` good cases of `0` and isn't measured

### Requirement: Nobody had to approve it
Every merged pull request SHALL be a case of `Nobody had to approve it`. It is good when no person approved it. A person's review with
the state `APPROVED` is an approval, and so is one with the state `DISMISSED`, which an approval gets when a later push takes it away.
An App's review SHALL NOT count.

#### Scenario: Reviews of every kind
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `ada` gave the pull request `loom#1` a review that is now `APPROVED`
- **AND** the pull request `loom#2` was merged at `2026-12-26T09:00:00Z`
- **AND** `ada` gave the pull request `loom#2` a review that is now `DISMISSED`
- **AND** the pull request `loom#3` was merged at `2026-12-26T09:00:00Z`
- **AND** `ada` gave the pull request `loom#3` a review that is now `COMMENTED`
- **AND** the pull request `loom#4` was merged at `2026-12-26T09:00:00Z`
- **AND** `some-reviewer[bot]` gave the pull request `loom#4` a review that is now `APPROVED`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Nobody had to approve it` has `2` good cases of `4` and isn't measured

### Requirement: A refusal gives no scores
When GitHub refuses a request or can't be reached, at whatever point, the scoring SHALL give no metric and no score, not even from
what it had read. It SHALL fail and say why: that GitHub refused, with GitHub's own message, or that it couldn't be reached.

#### Scenario: The limit is reached on the way
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `loom#1` has the line `Refs #471`
- **AND** the issue `loom#471` is a `Story`
- **AND** GitHub refuses every request after the first `1` and says `API rate limit exceeded`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the scoring fails, gives no score and says `API rate limit exceeded`

### Requirement: A week takes few requests
A workflow's token has 1,000 requests an hour for each repository, which the factory's other runs share. So the scoring SHALL take
at most 200 for a week with 400 merged pull requests, each with an issue of its own, 100 of them the factory's.

#### Scenario: A week as large as the one counted by hand
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `loom#1` has the line `Closes #5001`
- **AND** the issue `loom#5001` is a `Task`
- **AND** the issue `loom#5001` is under `weave#85`
- **AND** the issue `weave#85` is a `Story`
- **AND** there are `299` more pull requests like `loom#1`
- **AND** the pull request `loom#1000` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1000` from the branch `implement/6001-count-words`
- **AND** the pull request `loom#1000` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the text of the pull request `loom#1000` has the line `Closes #6001`
- **AND** the issue `loom#6001` is a `Task`
- **AND** the issue `loom#6001` is under `weave#85`
- **AND** there are `99` more pull requests like `loom#1000`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Work leads back to a Story` has `400` good cases of `400`, the share `100.0%` and the score `5`
- **AND** the metric `The factory's code holds as it was written` has `100` good cases of `100`, the share `100.0%` and the score `5`
- **AND** GitHub was asked at most `200` times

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
