## ADDED Requirements

### Requirement: Every line of a scenario is read
The spec runner SHALL fail a scenario, and run none of its steps, when the scenario has no steps or holds a
line that is neither empty, nor a step written `- **WORD** text` on one line, nor part of the one fenced block
a step may have under it. The failure SHALL name the line. A scenario ends at the next scenario, or at a
heading of a higher level.

#### Scenario: A line that isn't written as a step
- **GIVEN** the spec:
  ```markdown
  #### Scenario: Star
  - **WHEN** it runs
  * **THEN** a result
  ```
- **AND** the step `it runs` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Star` failed
- **AND** its failure says `the line "* **THEN** a result" isn't written as a step`
- **AND** the step `it runs` did not run

#### Scenario: A step that goes on on the next line
- **GIVEN** the spec:
  ```markdown
  #### Scenario: Wrapped
  - **WHEN** it runs
  - **THEN** a result
    that goes on
  ```
- **AND** the step `it runs` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Wrapped` failed
- **AND** its failure says `the line "  that goes on" isn't written as a step`
- **AND** the step `it runs` did not run

#### Scenario: A block that is no step's
- **GIVEN** the spec:
  ````markdown
  #### Scenario: Two blocks
  - **WHEN** it runs
    ```text
    one
    ```
    ```text
    two
    ```
  ````
- **AND** the step `it runs` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Two blocks` failed
- **AND** its failure says `isn't a step's`
- **AND** the step `it runs` did not run

#### Scenario: A block that isn't closed
- **GIVEN** the spec:
  ````markdown
  #### Scenario: Open block
  - **WHEN** it runs
    ```text
    one
  - **THEN** a result
  ````
- **AND** the step `it runs` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Open block` failed
- **AND** its failure says `isn't closed`
- **AND** the step `it runs` did not run

#### Scenario: A scenario with no steps
- **GIVEN** the spec:
  ```markdown
  #### Scenario: Empty
  ```
- **WHEN** the spec is run
- **THEN** the scenario `Empty` failed
- **AND** its failure says `the scenario has no steps`
