## ADDED Requirements

### Requirement: Scenarios keep to the glossary's sentences
Where the specs' folder has a file `glossary.md`, the spec runner SHALL fail a scenario that has a sentence which isn't
listed there, SHALL run none of its steps, and SHALL name the sentence. The run SHALL fail when a test defines a sentence
that isn't listed, and say which. A listed sentence that no test defines SHALL fail only the scenarios that use it.

#### Scenario: A scenario in the glossary's sentences
- **GIVEN** the glossary:
  ```markdown
  - `{} greets {}`: the first says hello to the second.
  - `nobody waves`: no hand was seen to move.
  ```
- **AND** the spec:
  ```markdown
  #### Scenario: Greet
  - **WHEN** `alice` greets `bob`
  ```
- **AND** the step `{} greets {}` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Greet` passed
- **AND** the run passed

#### Scenario: A sentence that isn't in the glossary
- **GIVEN** the glossary:
  ```markdown
  - `I greet`: I say hello.
  ```
- **AND** the spec:
  ```markdown
  #### Scenario: Greet and wave
  - **WHEN** I greet
  - **THEN** I wave
  ```
- **AND** the step `I greet` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Greet and wave` failed
- **AND** its failure says `"I wave" isn't in the glossary`
- **AND** the step `I greet` did not run

#### Scenario: A sentence that only the glossary has
- **GIVEN** the glossary:
  ```markdown
  - `I greet`: I say hello.
  - `I wave`: I move my hand.
  ```
- **AND** the spec:
  ```markdown
  #### Scenario: Greet
  - **WHEN** I greet
  #### Scenario: Wave
  - **WHEN** I wave
  ```
- **AND** the step `I greet` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Greet` passed
- **AND** the scenario `Wave` failed
- **AND** its failure says `no step definition for "I wave"`

#### Scenario: A definition that isn't in the glossary
- **GIVEN** the glossary:
  ```markdown
  - `I greet`: I say hello.
  ```
- **AND** the spec:
  ```markdown
  #### Scenario: Greet
  - **WHEN** I greet
  ```
- **AND** the step `I greet` is defined
- **AND** the step `I wave` is defined
- **WHEN** the spec is run
- **THEN** the run failed and says `I wave`
