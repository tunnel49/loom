## ADDED Requirements

### Requirement: A spec uses only steps from the glossary
The repository's step glossary, `openspec/glossary.md`, SHALL list each step a spec may use,
written with `{}` for each value in backticks, and what it means. The spec runner SHALL fail a
scenario at its first step that isn't in the glossary, run none of its later steps, and say
`step "<step with {}>" is not in the glossary`. A spec run with no glossary (the runner's own
specs under test) is not checked; every spec in `openspec/specs/` is.

#### Scenario: A step from the glossary runs
- **GIVEN** the glossary:
  ```markdown
  ## demo
  - `{} sends {}`: the first person sends the second value.
  ```
- **AND** the spec:
  ```markdown
  #### Scenario: Listed
  - **WHEN** `alice` sends `hello`
  ```
- **AND** the step `{} sends {}` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Listed` passed

#### Scenario: A step outside the glossary
- **GIVEN** the glossary:
  ```markdown
  ## demo
  - `a result`: the result is there.
  ```
- **AND** the spec:
  ```markdown
  #### Scenario: Outside
  - **WHEN** something outside
  - **THEN** a result
  ```
- **AND** the step `a result` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Outside` failed
- **AND** its failure says `step "something outside" is not in the glossary`
- **AND** the step `a result` did not run

### Requirement: Every step definition is in the glossary
The spec runner SHALL fail a run whose test registers a step definition that the glossary
doesn't list, and SHALL name that step in the run's failure, so a new step comes in only through
a reviewed edit of the glossary.

#### Scenario: A step definition outside the glossary
- **GIVEN** the glossary:
  ```markdown
  ## demo
  - `a result`: the result is there.
  ```
- **AND** the spec:
  ```markdown
  #### Scenario: Listed
  - **THEN** a result
  ```
- **AND** the step `a result` is defined
- **AND** the step `an unlisted step` is defined
- **WHEN** the spec is run
- **THEN** the run failed
- **AND** its failure says `step definition "an unlisted step" is not in the glossary`

### Requirement: A glossary entry says what its step means
Each glossary entry SHALL be a Markdown list item: the step in backticks, then `: ` and what the
step means, as in ``- `the step {} is defined`: the test registers a definition for that step
that passes.`` The spec runner SHALL fail a run whose glossary has an entry with no meaning, and
SHALL name that step in the run's failure.

#### Scenario: An entry with no meaning
- **GIVEN** the glossary:
  ```markdown
  ## demo
  - `a result`
  ```
- **AND** the spec:
  ```markdown
  #### Scenario: Listed
  - **THEN** a result
  ```
- **AND** the step `a result` is defined
- **WHEN** the spec is run
- **THEN** the run failed
- **AND** its failure says `glossary entry "a result" has no meaning`
