## ADDED Requirements

### Requirement: The factory's runs end with a pull request
Every run of `build.yaml` in `loom` for the flow `build`, `propose` or `task` SHALL be a case of
`The factory's runs end with a pull request`, also a failed one, when it was created in the week and had ended by the week's end. It is
good when a pull request belongs to it, be that open, merged or closed, and whenever it was merged or closed. A run's title names its flow,
repository and issue, and for `build` only the last two. The metric is under `Hand over goals, not tasks`.

#### Scenario: Runs with a pull request
- **GIVEN** the run `loom#41` was created at `2026-12-26T08:00:00Z` and ended as `success` at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#101` was merged at `2026-12-26T12:00:00Z`
- **AND** the pull request `loom#101` was opened at `2026-12-26T08:30:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#101` from the branch `implement/41-count-words`
- **AND** the run `propose tackler#7` was created at `2026-12-26T08:00:00Z` and ended as `success` at `2026-12-26T09:00:00Z`
- **AND** the pull request `tackler#102` was closed without a merge at `2026-12-29T12:00:00Z`
- **AND** the pull request `tackler#102` was opened at `2026-12-26T08:30:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `tackler#102` from the branch `propose/7-count-lines`
- **AND** the run `task weave#8` was created at `2026-12-26T08:00:00Z` and ended as `failure` at `2026-12-26T09:00:00Z`
- **AND** the pull request `weave#103` was opened at `2026-12-26T08:30:00Z` and is still open
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `weave#103` from the branch `implement/8-count-pages`
- **AND** the run `starling#9` was created at `2026-12-26T08:00:00Z` and ended as `success` at `2026-12-26T09:00:00Z`
- **AND** the pull request `starling#104` was opened at `2026-12-26T08:30:00Z` and is still open
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `starling#104` from the branch `implement/9-count-books`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory's runs end with a pull request` has `4` good cases of `4` and isn't measured

#### Scenario: The edges of the week for a run
- **GIVEN** the run `loom#41` was created at `2026-12-20T09:59:59Z` and ended as `failure` at `2026-12-20T11:00:00Z`
- **AND** the run `loom#42` was created at `2026-12-20T10:00:00Z` and ended as `failure` at `2026-12-20T11:00:00Z`
- **AND** the run `loom#43` was created at `2026-12-27T09:00:00Z` and ended as `failure` at `2026-12-27T10:00:00Z`
- **AND** the run `loom#44` was created at `2026-12-27T09:00:00Z` and ended as `failure` at `2026-12-27T10:00:01Z`
- **AND** the run `loom#45` was created at `2026-12-27T09:00:00Z` and hasn't ended
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory's runs end with a pull request` has `0` good cases of `2` and isn't measured

#### Scenario: The runs of a week are scored and sent
- **GIVEN** the run `loom#41` was created at `2026-12-26T08:00:00Z` and ended as `success` at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#101` was opened at `2026-12-26T08:30:00Z` and is still open
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#101` from the branch `implement/41-count-words`
- **AND** there are `4` more runs like `loom#41`
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory's runs end with a pull request` has `1` good cases of `5`, the share `20.0%` and the score `2`
- **AND** the pillar `Hand over goals, not tasks` has the score `2.0`
- **AND** the score of the pillar `Hand over goals, not tasks` rests on one metric only
- **AND** Grafana gets `1` good cases of `5` and the score `2` for the metric `The factory's runs end with a pull request`
- **AND** Grafana gets the score `2.0` for the pillar `Hand over goals, not tasks`

### Requirement: A pull request belongs to a run
A pull request SHALL belong to a run when the factory opened it in the run's repository, from a branch that begins with `implement/` or
`propose/`, the number of the run's issue and `-`, and not before the run was created or after it ended. The run's repository can be any in
`tunnel49`, and not only one of those whose pull requests are counted. In one that GitHub doesn't know there is no pull request.

#### Scenario: Pull requests that belong to no run
- **GIVEN** the run `loom#41` was created at `2026-12-26T08:00:00Z` and ended as `failure` at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#101` was opened at `2026-12-26T08:30:00Z` and is still open
- **AND** `ada` opened the pull request `loom#101` from the branch `implement/41-count-words`
- **AND** the run `loom#42` was created at `2026-12-26T08:00:00Z` and ended as `failure` at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#102` was opened at `2026-12-26T07:59:59Z` and is still open
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#102` from the branch `implement/42-count-lines`
- **AND** the run `loom#43` was created at `2026-12-26T08:00:00Z` and ended as `failure` at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#103` was opened at `2026-12-26T09:00:01Z` and is still open
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#103` from the branch `implement/43-count-pages`
- **AND** the run `loom#44` was created at `2026-12-26T08:00:00Z` and ended as `failure` at `2026-12-26T09:00:00Z`
- **AND** the pull request `tackler#104` was opened at `2026-12-26T08:30:00Z` and is still open
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `tackler#104` from the branch `implement/44-count-books`
- **AND** the run `loom#5` was created at `2026-12-26T08:00:00Z` and ended as `failure` at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#105` was opened at `2026-12-26T08:30:00Z` and is still open
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#105` from the branch `implement/51-count-shelves`
- **AND** the run `lom#46` was created at `2026-12-26T08:00:00Z` and ended as `failure` at `2026-12-26T09:00:00Z`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory's runs end with a pull request` has `0` good cases of `6`, the share `0.0%` and the score `1`

### Requirement: Some runs are no cases
A cancelled run, a run for `loom-e2e`, and a run of `task` that succeeded without a pull request SHALL NOT be cases of
`The factory's runs end with a pull request`. A run that was run again SHALL be one case, which was created when it first was and ended when
its last attempt did.

#### Scenario: Runs that count and runs that don't
- **GIVEN** the run `loom#41` was created at `2026-12-26T08:00:00Z` and ended as `success` at `2026-12-26T09:00:00Z`
- **AND** the run `propose loom#42` was created at `2026-12-26T08:00:00Z` and ended as `success` at `2026-12-26T09:00:00Z`
- **AND** the run `task loom#43` was created at `2026-12-26T08:00:00Z` and ended as `failure` at `2026-12-26T09:00:00Z`
- **AND** the run `task loom#44` was created at `2026-12-26T08:00:00Z` and ended as `success` at `2026-12-26T09:00:00Z`
- **AND** the run `loom#45` was created at `2026-12-26T08:00:00Z` and ended as `cancelled` at `2026-12-26T09:00:00Z`
- **AND** the run `loom-e2e#46` was created at `2026-12-26T08:00:00Z` and ended as `success` at `2026-12-26T09:00:00Z`
- **AND** the run `review loom#47` was created at `2026-12-26T08:00:00Z` and ended as `success` at `2026-12-26T09:00:00Z`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory's runs end with a pull request` has `0` good cases of `3` and isn't measured

#### Scenario: A run that was run again
- **GIVEN** the run `loom#41` was created at `2026-12-26T08:00:00Z` and ended as `failure` at `2026-12-26T09:00:00Z`
- **AND** the run `loom#41` was run again and ended as `success` at `2026-12-26T12:00:00Z`
- **AND** the pull request `loom#101` was opened at `2026-12-26T11:30:00Z` and is still open
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#101` from the branch `implement/41-count-words`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory's runs end with a pull request` has `1` good cases of `1` and isn't measured

## MODIFIED Requirements

### Requirement: A week takes few requests
A workflow's token has 1,000 requests an hour for each repository, which the factory's other runs share. So the scoring SHALL take
at most 200 for a week with 400 merged pull requests, each with an issue of its own, 100 of them the factory's, and with 125 of the
factory's runs.

#### Scenario: A week as large as the one counted by hand
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `loom#1` has the line `Closes #5001`
- **AND** the issue `loom#5001` is a `Task`
- **AND** the issue `loom#5001` is under `weave#85`
- **AND** the issue `weave#85` is a `Story`
- **AND** there are `299` more pull requests like `loom#1`
- **AND** the pull request `loom#1000` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#1000` was opened at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1000` from the branch `implement/6001-count-words`
- **AND** the pull request `loom#1000` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the text of the pull request `loom#1000` has the line `Closes #6001`
- **AND** the issue `loom#6001` is a `Task`
- **AND** the issue `loom#6001` is under `weave#85`
- **AND** there are `99` more pull requests like `loom#1000`
- **AND** the run `loom#6001` was created at `2026-12-26T08:00:00Z` and ended as `success` at `2026-12-26T09:30:00Z`
- **AND** there are `124` more runs like `loom#6001`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Work leads back to a Story` has `400` good cases of `400`, the share `100.0%` and the score `5`
- **AND** the metric `The factory's code holds as it was written` has `100` good cases of `100`, the share `100.0%` and the score `5`
- **AND** the metric `The factory's runs end with a pull request` has `1` good cases of `125`, the share `0.8%` and the score `1`
- **AND** GitHub was asked at most `200` times
