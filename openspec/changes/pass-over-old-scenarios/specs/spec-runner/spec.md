## ADDED Requirements

### Requirement: Old scenarios are passed over
A file `old-scenarios.md` beside a spec SHALL name the spec's scenarios that aren't written to be run, one on each
line that starts with `- `. The spec runner SHALL run none of their steps and SHALL report them as passed over,
neither passed nor failed. It SHALL run every other scenario. The run SHALL fail when the list names a scenario
that neither the spec nor a named change has, and say which.

#### Scenario: A new scenario beside an old one
- **GIVEN** the spec:
  ```markdown
  #### Scenario: Old
  - **WHEN** it was said in some other way, and at length
  #### Scenario: New
  - **WHEN** I greet
  ```
- **AND** the list of old scenarios:
  ```markdown
  - Old
  ```
- **AND** the step `I greet` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Old` was passed over
- **AND** the scenario `New` passed
- **AND** the run passed

#### Scenario: A scenario in prose that isn't on the list
- **GIVEN** the spec:
  ```markdown
  #### Scenario: Old
  - **WHEN** it was said in some other way
  #### Scenario: Newer
  - **WHEN** it is said in yet another way
  ```
- **AND** the list of old scenarios:
  ```markdown
  - Old
  ```
- **WHEN** the spec is run
- **THEN** the scenario `Old` was passed over
- **AND** the scenario `Newer` failed

#### Scenario: A name that the spec doesn't have
- **GIVEN** the spec:
  ```markdown
  #### Scenario: New
  - **WHEN** I greet
  ```
- **AND** the list of old scenarios:
  ```markdown
  - Rewritten since
  ```
- **AND** the step `I greet` is defined
- **WHEN** the spec is run
- **THEN** the run failed and says `Rewritten since`
