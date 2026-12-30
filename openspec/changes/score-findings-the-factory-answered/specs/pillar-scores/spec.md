## ADDED Requirements

### Requirement: The factory answers what its reviewers found
Every review thread that `tunnel49-loom-finalize[bot]`, the factory, began on a pull request of the week, merged or closed, SHALL be a case of
`The factory answers what its reviewers found`, whoever opened the pull request. It is good when an answer of the factory's in it begins with
`The agent says that this is **fixed**`. A person's answer SHALL NOT make it good, nor SHALL resolving it. The metric is under
`The agent sees and acts wherever a human can`.

#### Scenario: Findings with every kind of answer
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` began the thread `A` on the pull request `loom#1` with `The count is off by one`
- **AND** `tunnel49-loom-finalize[bot]` answered in the thread `A` with `The agent says that this is **fixed**, in abc1234`
- **AND** `tunnel49-loom-finalize[bot]` began the thread `B` on the pull request `loom#1` with `An empty file is counted`
- **AND** `tunnel49-loom-finalize[bot]` answered in the thread `B` with `The agent says that this is **for a person**, in abc1234`
- **AND** `tunnel49-loom-finalize[bot]` answered in the thread `B` with `The agent says that this is **fixed**, in abc1234`
- **AND** `ada` answered in the thread `B` with `Thank you`
- **AND** `tunnel49-loom-finalize[bot]` began the thread `C` on the pull request `loom#1` with `The name is wrong`
- **AND** `tunnel49-loom-finalize[bot]` answered in the thread `C` with `The agent says that this is **for a person**, in abc1234: nobody but you can say "The agent says that this is **fixed**"`
- **AND** `tunnel49-loom-finalize[bot]` began the thread `D` on the pull request `loom#1` with `An error is lost`
- **AND** `ada` answered in the thread `D` with `The agent says that this is **fixed**, in abc1234`
- **AND** the thread `D` is resolved
- **AND** the pull request `tackler#2` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` began the thread `E` on the pull request `tackler#2` with `A test is missing`
- **AND** the thread `E` is on a whole file
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory answers what its reviewers found` has `2` good cases of `5`, the share `40.0%` and the score `2`
- **AND** the pillar `The agent sees and acts wherever a human can` has the score `2.0`
- **AND** the score of the pillar `The agent sees and acts wherever a human can` rests on one metric only
- **AND** Grafana gets `2` good cases of `5` and the score `2` for the metric `The factory answers what its reviewers found`
- **AND** Grafana gets the score `2.0` for the pillar `The agent sees and acts wherever a human can`

#### Scenario: Threads and comments that aren't cases
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `ada` began the thread `A` on the pull request `loom#1` with `The count is off by one`
- **AND** `tunnel49-loom-finalize[bot]` answered in the thread `A` with `The agent says that this is **fixed**, in abc1234`
- **AND** `tunnel49-loom-finalize[bot]` wrote the comment `An empty file is counted` on the pull request `loom#1`
- **AND** the pull request `loom#2` was merged at `2026-12-19T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` began the thread `B` on the pull request `loom#2` with `The name is wrong`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory answers what its reviewers found` has `0` good cases of `0` and isn't measured

### Requirement: Every finding is counted and none is shown
The scoring SHALL miss no thread, and no answer in one, because GitHub gives a list in pages. Nothing that a comment says SHALL be printed, also
not when the scoring fails, since the job's log is public.

#### Scenario: More findings than GitHub gives at once
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` began the thread `A` on the pull request `loom#1` with `The count is off by one`
- **AND** there are `124` more threads like `A`
- **AND** `tunnel49-loom-finalize[bot]` began the thread `B` on the pull request `loom#1` with `An empty file is counted`
- **AND** `tunnel49-loom-finalize[bot]` answered in the thread `B` with `The agent says that this is **fixed**, in abc1234`
- **AND** there are `124` more threads like `B`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory answers what its reviewers found` has `125` good cases of `250`, the share `50.0%` and the score `3`
- **AND** nothing that is printed holds `The count is off by one`
- **AND** nothing that is printed holds `The agent says`

#### Scenario: GitHub refuses while the findings are read
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` began the thread `A` on the pull request `loom#1` with `The count is off by one`
- **AND** there are `249` more threads like `A`
- **AND** GitHub refuses every request after the first `6` and says `API rate limit exceeded`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the scoring fails, gives no score and says `API rate limit exceeded`
- **AND** nothing that is printed holds `The count is off by one`

## MODIFIED Requirements

### Requirement: A week takes few requests
A workflow's token has 1,000 requests an hour for each repository, which the factory's other runs share. So the scoring SHALL take
at most 200 for a week with 400 merged pull requests, each with an issue of its own, 100 of them the factory's with five findings each.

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
- **AND** `tunnel49-loom-finalize[bot]` began the thread `A` on the pull request `loom#1000` with `The count is off by one`
- **AND** `tunnel49-loom-finalize[bot]` answered in the thread `A` with `The agent says that this is **fixed**, in abc1234`
- **AND** there are `4` more threads like `A`
- **AND** there are `99` more pull requests like `loom#1000`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Work leads back to a Story` has `400` good cases of `400`, the share `100.0%` and the score `5`
- **AND** the metric `The factory's code holds as it was written` has `100` good cases of `100`, the share `100.0%` and the score `5`
- **AND** the metric `The factory answers what its reviewers found` has `500` good cases of `500`, the share `100.0%` and the score `5`
- **AND** GitHub was asked at most `200` times
