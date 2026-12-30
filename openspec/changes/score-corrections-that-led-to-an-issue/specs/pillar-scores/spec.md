## ADDED Requirements

### Requirement: An issue names the pull request that went wrong
Every case of `The factory's code holds as it was written` that isn't good SHALL be a case of `An issue names the pull request that went
wrong`. It is good when an issue of any type, in any of the six repositories, names it in its title or text and was filed after the
pull request was opened and before the week's end. A comment or another pull request that names it SHALL NOT count. The metric is under
`Fix the machinery, not the output`.

#### Scenario: Pull requests that went wrong, with an issue and without
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1` from the branch `implement/7-count-words`
- **AND** the pull request `loom#1` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the pull request `loom#1` also has a commit by `ada`
- **AND** the pull request `loom#2` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#2` from the branch `implement/8-count-lines`
- **AND** the pull request `loom#2` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the pull request `loom#3` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#3` from the branch `implement/9-count-pages`
- **AND** the pull request `loom#3` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the issue `loom#11` was filed at `2026-12-26T12:00:00Z`
- **AND** the title of the issue `loom#11` is `The agent of #1 didn't count empty lines`
- **AND** the issue `weave#12` was filed at `2026-12-26T12:00:00Z`
- **AND** the text of the issue `weave#12` has the line `Seen in loom#2`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `An issue names the pull request that went wrong` has `2` good cases of `3` and isn't measured

#### Scenario: Pull requests that didn't go wrong
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1` from the branch `implement/7-count-words`
- **AND** the pull request `loom#1` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the pull request `loom#2` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#2` from the branch `implement/8-count-lines`
- **AND** the pull request `loom#2` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** `ada` merged main into the pull request `loom#2`
- **AND** the issue `loom#11` was filed at `2026-12-26T12:00:00Z`
- **AND** the text of the issue `loom#11` has the line `Follows from #1 and #2`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `An issue names the pull request that went wrong` has `0` good cases of `0` and isn't measured

#### Scenario: Only an issue filed later counts
- **GIVEN** the pull request `loom#1` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#1` was opened at `2026-12-10T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1` from the branch `implement/7-count-words`
- **AND** the pull request `loom#1` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the issue `loom#11` was filed at `2026-12-12T09:00:00Z`
- **AND** the text of the issue `loom#11` has the line `Seen in #1`
- **AND** the pull request `loom#2` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#2` was opened at `2026-12-24T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#2` from the branch `implement/12-count-lines`
- **AND** the pull request `loom#2` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the text of the pull request `loom#2` has the line `Closes #12`
- **AND** the issue `loom#12` was filed at `2026-12-24T08:00:00Z`
- **AND** the text of the issue `loom#12` has the line `Built in #2`
- **AND** the pull request `loom#3` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#3` was opened at `2026-12-24T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#3` from the branch `implement/9-count-pages`
- **AND** the pull request `loom#3` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the issue `loom#13` was filed at `2026-12-24T09:00:00Z`
- **AND** the text of the issue `loom#13` has the line `Seen in #3`
- **AND** the issue `loom#14` was filed at `2026-12-27T10:00:00Z`
- **AND** the text of the issue `loom#14` has the line `Seen in #3`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `An issue names the pull request that went wrong` has `1` good cases of `3` and isn't measured

#### Scenario: The principle has a score
- **GIVEN** the pull request `loom#1` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1` from the branch `implement/7-count-words`
- **AND** the pull request `loom#1` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** there are `4` more pull requests like `loom#1`
- **AND** the issue `loom#11` was filed at `2026-12-26T12:00:00Z`
- **AND** the title of the issue `loom#11` is `Empty lines are missing in #1`
- **AND** the text of the issue `loom#11` has the line `The agent never saw an empty file`
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** the metric `An issue names the pull request that went wrong` has `1` good cases of `5`, the share `20.0%` and the score `2`
- **AND** the pillar `Fix the machinery, not the output` has the score `2.0`
- **AND** the score of the pillar `Fix the machinery, not the output` rests on one metric only
- **AND** Grafana gets `1` good cases of `5` and the score `2` for the metric `An issue names the pull request that went wrong`
- **AND** Grafana gets the score `2.0` for the pillar `Fix the machinery, not the output`
- **AND** nothing that is printed holds `Empty lines are missing`
- **AND** nothing that is printed holds `never saw an empty file`

#### Scenario: A large week in which every pull request of the factory's was corrected
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the text of the pull request `loom#1` has the line `Closes #5001`
- **AND** the issue `loom#5001` was filed at `2026-12-24T09:00:00Z`
- **AND** the issue `loom#5001` is a `Task`
- **AND** the issue `loom#5001` is under `weave#85`
- **AND** the issue `weave#85` is a `Story`
- **AND** there are `299` more pull requests like `loom#1`
- **AND** the pull request `loom#1000` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#1000` was opened at `2026-12-21T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1000` from the branch `implement/6001-count-words`
- **AND** the pull request `loom#1000` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the pull request `loom#1000` also has a commit by `ada`
- **AND** the text of the pull request `loom#1000` has the line `Closes #6001`
- **AND** the issue `loom#6001` was filed at `2026-12-21T08:00:00Z`
- **AND** the issue `loom#6001` is a `Task`
- **AND** the issue `loom#6001` is under `weave#85`
- **AND** there are `99` more pull requests like `loom#1000`
- **AND** the issue `loom#7001` was filed at `2026-12-21T10:00:00Z`
- **AND** the text of the issue `loom#7001` has the line `Seen in #1000`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `An issue names the pull request that went wrong` has `1` good cases of `100`, the share `1.0%` and the score `1`
- **AND** GitHub was asked at most `200` times

### Requirement: What names a pull request
An issue names a pull request by its address, such as `https://github.com/tunnel49/loom/pull/1`, also when more follows it, such as `/files`;
by its repository and number, `tunnel49/loom#1` or `loom#1`; or, from an issue in the same repository, by `#1` alone. A number without `#`,
such as `PR 1`, SHALL NOT name one.

#### Scenario: Each way to name a pull request
- **GIVEN** the pull request `loom#1` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1` from the branch `implement/7-count-words`
- **AND** the pull request `loom#1` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the pull request `loom#2` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#2` from the branch `implement/8-count-lines`
- **AND** the pull request `loom#2` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the pull request `loom#3` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#3` from the branch `implement/9-count-pages`
- **AND** the pull request `loom#3` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the pull request `loom#4` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#4` from the branch `implement/10-count-books`
- **AND** the pull request `loom#4` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the issue `loom#11` was filed at `2026-12-26T12:00:00Z`
- **AND** the text of the issue `loom#11` has the line `Seen in #1`
- **AND** the issue `weave#12` was filed at `2026-12-26T12:00:00Z`
- **AND** the text of the issue `weave#12` has the line `Seen in tunnel49/loom#2`
- **AND** the issue `weave#13` was filed at `2026-12-26T12:00:00Z`
- **AND** the text of the issue `weave#13` has the line `Seen in https://github.com/tunnel49/loom/pull/3`
- **AND** the issue `weave#14` was filed at `2026-12-26T12:00:00Z`
- **AND** the text of the issue `weave#14` has the line `Seen in https://github.com/tunnel49/loom/pull/4/files`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `An issue names the pull request that went wrong` has `4` good cases of `4` and isn't measured

#### Scenario: What doesn't name it
- **GIVEN** the pull request `loom#1` was closed without a merge at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `loom#1` from the branch `implement/7-count-words`
- **AND** the pull request `loom#1` changed the files:
  ```text
  internal/count/count.go
  ```
- **AND** the issue `weave#11` was filed at `2026-12-26T12:00:00Z`
- **AND** the text of the issue `weave#11` has the line `Seen in #1`
- **AND** the issue `loom#12` was filed at `2026-12-26T12:00:00Z`
- **AND** the text of the issue `loom#12` has the line `Seen in PR 1`
- **AND** the issue `loom#13` was filed at `2026-12-26T12:00:00Z`
- **AND** the text of the issue `loom#13` has the line `Seen in #10 and https://github.com/tunnel49/loom/pull/10`
- **AND** the issue `loom#14` was filed at `2026-12-26T12:00:00Z`
- **AND** the text of the issue `loom#14` has the line `Seen in someone/loom#1 and https://github.com/someone/loom/pull/1`
- **AND** the pull request `loom#20` was merged at `2026-12-27T09:00:00Z`
- **AND** the text of the pull request `loom#20` has the line `Corrects #1`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `An issue names the pull request that went wrong` has `0` good cases of `1` and isn't measured
