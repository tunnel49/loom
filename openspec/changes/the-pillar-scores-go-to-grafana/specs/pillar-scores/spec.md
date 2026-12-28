## ADDED Requirements

### Requirement: Grafana gets the scores when asked
When asked to send, the scoring SHALL send Grafana, in one request, each metric's good cases, all its cases and its score, and each
pillar's score as it is shown. Their time SHALL be the end of the week. A metric or pillar without a score SHALL be sent without one,
never as 0, and a metric's two counts SHALL always be sent. What is printed SHALL be the same as without sending. Nothing SHALL be sent
when nobody asked for it, or when GitHub refused.

#### Scenario: The scores of a week are sent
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
- **AND** there are `4` more pull requests like `loom#200`
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** Grafana gets `5` good cases of `5` and the score `5` for the metric `The factory writes the code`
- **AND** Grafana gets `5` good cases of `15` and the score `2` for the metric `The factory's code holds as it was written`
- **AND** Grafana gets `5` good cases of `5` and the score `5` for the metric `Designs hold as the factory wrote them`
- **AND** Grafana gets the score `2.9` for the pillar `The agent isn't done until the checks pass`
- **AND** Grafana gets `0` good cases of `10` and the score `1` for the metric `Work leads back to a Story`
- **AND** the metric `The factory's code holds as it was written` has `5` good cases of `15`, the share `33.3%` and the score `2`
- **AND** the pillar `The agent isn't done until the checks pass` has the score `2.9`

#### Scenario: What isn't measured has no score in Grafana
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** there are `4` more pull requests like `loom#1`
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** Grafana gets `5` good cases of `5` and the score `5` for the metric `Nobody had to approve it`
- **AND** Grafana gets the score `5.0` for the pillar `Humans spend their time on problems, not on reviewing`
- **AND** Grafana gets `0` good cases of `0` and no score for the metric `Designs hold as the factory wrote them`
- **AND** Grafana gets no score for the pillar `The agent isn't done until the checks pass`
- **AND** Grafana gets no score for the pillar `Hand over goals, not tasks`

#### Scenario: Nobody asked to send
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `Nobody had to approve it` has `1` good cases of `1` and isn't measured
- **AND** Grafana gets nothing

#### Scenario: GitHub refuses and nothing is sent
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** GitHub refuses every request after the first `1` and says `API rate limit exceeded`
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** the scoring fails, gives no score and says `API rate limit exceeded`
- **AND** Grafana gets nothing

### Requirement: What is sent says how a metric was counted
Each number of a metric SHALL be sent with a mark of the way the metric is counted, a whole number. The mark SHALL go up by one whenever a
change makes the same week give other numbers for that metric. A pillar's score has no mark of its own: its metrics are sent with the
pillar's name and at the same time, and have theirs.

#### Scenario: A metric is counted in a new way
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** there are `4` more pull requests like `loom#1`
- **AND** the metric `Nobody had to approve it` is now counted in the way `99`
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** Grafana gets `5` good cases of `5` and the score `5` for the metric `Nobody had to approve it`
- **AND** Grafana gets the way of counting `99` for the metric `Nobody had to approve it`

### Requirement: A refusal by Grafana is shown
Grafana has taken the numbers only when it answers with the status 200 and rejects none of them. When it refuses, or can't be reached,
the scoring SHALL still print the scores, and SHALL then fail and say why, with Grafana's own message. The key SHALL never be printed,
also when Grafana's message holds it.

#### Scenario: Grafana refuses the key
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** Grafana answers with the status `403` and the body `{"message": "a-grafana-key has no right to write metrics"}`
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** the sending fails and says `has no right to write metrics`
- **AND** nothing that is printed holds `a-grafana-key`

#### Scenario: Grafana takes only some of the numbers
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** Grafana answers with the status `200` and the body `{"partialSuccess": {"rejectedDataPoints": "2", "errorMessage": "sample too old"}}`
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** the sending fails and says `sample too old`

#### Scenario: Grafana is down
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** Grafana can't be reached
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** the sending fails and says `Grafana couldn't be reached`

### Requirement: What can't be sent is refused at once
Only the week that ends now SHALL be sent. When the scoring is asked to send and is given an end of the week, or lacks Grafana's address,
user or key, it SHALL be refused before GitHub or Grafana is asked, and say why.

#### Scenario: An earlier week can't be sent
- **WHEN** the pillars are scored and sent for the week that ends at `2026-12-20T10:00:00Z`
- **THEN** the scoring is refused and says `only the week that ends now can be sent`
- **AND** GitHub was asked at most `0` times
- **AND** Grafana gets nothing

#### Scenario: A setting for Grafana is missing
- **GIVEN** the setting `GRAFANA_KEY` is missing
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** the scoring is refused and says `GRAFANA_KEY`
- **AND** GitHub was asked at most `0` times
- **AND** Grafana gets nothing
