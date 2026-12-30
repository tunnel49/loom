## MODIFIED Requirements

### Requirement: What is sent says how a metric was counted
Each number of a metric SHALL be sent with a mark of the way the metric is counted, a whole number. The mark SHALL go up by one whenever a
change makes the same week give other numbers for that metric. One change is excepted: the mark of `The factory may change every file of it`
SHALL stay when a definition of the step `implement` is added or its list changes. A pillar's score has no mark of its own: its metrics are
sent with the pillar's name and at the same time, and have theirs.

#### Scenario: A metric is counted in a new way
- **GIVEN** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** there are `4` more pull requests like `loom#1`
- **AND** the metric `Nobody had to approve it` is now counted in the way `99`
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** Grafana gets `5` good cases of `5` and the score `5` for the metric `Nobody had to approve it`
- **AND** Grafana gets the way of counting `99` for the metric `Nobody had to approve it`

### Requirement: The factory may change every file of it
Every case of `The factory writes the code` SHALL be one of `The factory may change every file of it` too, whoever opened it. It is good
when `policy.allow` in one definition, `config/sandbox/implement.yaml` or a `config/sandbox/implement-<sandbox>.yaml`, matches every file it
changes outside `openspec/`. The definitions SHALL be those of the checkout that the scoring runs from, for each repository and an
earlier week too. The metric is under `Expand span and batch by improving the machinery`.

#### Scenario: Files that the factory may change and one that it may not
- **GIVEN** the step `implement` is defined as:
  ```yaml
  policy:
    allow: ["/cmd/", "/docs/*.md"]
  ```
- **AND** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#1` changed the files:
  ```text
  cmd/count/main.go
  docs/usage.md
  openspec/specs/count-words/spec.md
  ```
- **AND** the pull request `tackler#2` was merged at `2026-12-26T09:00:00Z`
- **AND** `tunnel49-loom-finalize[bot]` opened the pull request `tackler#2` from the branch `implement/7-count-words`
- **AND** the pull request `tackler#2` changed the files:
  ```text
  .github/workflows/ci.yaml
  cmd/count/main.go
  ```
- **AND** the pull request `loom#3` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#3` changed the files:
  ```text
  docs/usage.md
  ```
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory may change every file of it` has `1` good cases of `2` and isn't measured

#### Scenario: The list has become longer
- **GIVEN** the step `implement` is defined as:
  ```yaml
  policy:
    allow: ["/cmd/", "/docs/*.md", "/.github/workflows/"]
  ```
- **AND** the pull request `tackler#2` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `tackler#2` changed the files:
  ```text
  .github/workflows/ci.yaml
  cmd/count/main.go
  ```
- **AND** there are `4` more pull requests like `tackler#2`
- **AND** the pull request `loom#3` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#3` changed the files:
  ```text
  scripts/count.sh
  ```
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory may change every file of it` has `5` good cases of `6`, the share `83.3%` and the score `4`
- **AND** the pillar `Expand span and batch by improving the machinery` has the score `4.0`
- **AND** the score of the pillar `Expand span and batch by improving the machinery` rests on one metric only
- **AND** Grafana gets `5` good cases of `6` and the score `4` for the metric `The factory may change every file of it`
- **AND** Grafana gets the score `4.0` for the pillar `Expand span and batch by improving the machinery`

#### Scenario: Either definition allows every file
- **GIVEN** the step `implement` is defined as:
  ```yaml
  policy:
    allow: ["/cmd/", "/docs/*.md"]
  ```
- **AND** the step `implement-other` is defined as:
  ```yaml
  policy:
    allow: ["/crates/", "/docs/*.md"]
  ```
- **AND** the pull request `dialekt#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `dialekt#1` changed the files:
  ```text
  crates/count/src/lib.rs
  docs/usage.md
  openspec/specs/count-words/spec.md
  ```
- **AND** there are `4` more pull requests like `dialekt#1`
- **AND** the pull request `loom#2` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#2` changed the files:
  ```text
  cmd/count/main.go
  docs/usage.md
  ```
- **WHEN** the pillars are scored and sent at `2026-12-27T10:00:00Z`
- **THEN** Grafana gets `6` good cases of `6` and the score `5` for the metric `The factory may change every file of it`
- **AND** Grafana gets the way of counting `1` for the metric `The factory may change every file of it`

#### Scenario: Only two definitions together allow every file
- **GIVEN** the step `implement` is defined as:
  ```yaml
  policy:
    allow: ["/cmd/", "/docs/*.md"]
  ```
- **AND** the step `implement-other` is defined as:
  ```yaml
  policy:
    allow: ["/crates/", "/docs/*.md"]
  ```
- **AND** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **AND** the pull request `loom#1` changed the files:
  ```text
  cmd/count/main.go
  crates/count/src/lib.rs
  ```
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the metric `The factory may change every file of it` has `0` good cases of `1` and isn't measured

### Requirement: Without the factory's list there are no scores
When `config/sandbox/implement.yaml` isn't there, or when it or any `config/sandbox/implement-<sandbox>.yaml` can't be read, isn't a valid
definition or allows no file, the scoring SHALL be refused before GitHub or Grafana is asked, and SHALL name that file.

#### Scenario: No list of the files
- **GIVEN** the step `implement` is defined as:
  ```yaml
  policy:
    allow: []
  ```
- **AND** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the scoring is refused and says `config/sandbox/implement.yaml`
- **AND** GitHub was asked at most `0` times

#### Scenario: Another definition allows no file
- **GIVEN** the step `implement` is defined as:
  ```yaml
  policy:
    allow: ["/cmd/"]
  ```
- **AND** the step `implement-other` is defined as:
  ```yaml
  policy:
    allow: []
  ```
- **AND** the pull request `loom#1` was merged at `2026-12-26T09:00:00Z`
- **WHEN** the pillars are scored for the week that ends at `2026-12-27T10:00:00Z`
- **THEN** the scoring is refused and says `config/sandbox/implement-other.yaml`
- **AND** GitHub was asked at most `0` times
