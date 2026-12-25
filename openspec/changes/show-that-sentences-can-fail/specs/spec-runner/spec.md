## ADDED Requirements

### Requirement: Sentences about an outcome can fail
For each sentence under a heading `After the run`, the glossary SHALL have a counterexample: a scenario that ends in it.
The run of the counterexamples SHALL fail and name the sentence when there is none. A counterexample SHALL run with the
specs' definitions, and SHALL be reported as failed unless its last step fails and every step before it passes. One with
a sentence that no test defines yet SHALL be passed over.

#### Scenario: A sentence that can fail
- **GIVEN** the glossary:
  ```markdown
  ### The run
  - `nobody greets`: nobody says hello.
  ### After the run
  - `I am greeted`: somebody said hello to me.

  #### Scenario: Silence
  - **WHEN** nobody greets
  - **THEN** I am greeted
  ```
- **AND** the step `nobody greets` is defined
- **AND** the step `I am greeted` is defined to fail with `nobody said hello`
- **WHEN** the glossary's counterexamples are run
- **THEN** the run passed
- **AND** the steps ran in this order:
  ```text
  nobody greets
  I am greeted
  ```

#### Scenario: A definition that always agrees
- **GIVEN** the glossary:
  ```markdown
  ### The run
  - `nobody greets`: nobody says hello.
  ### After the run
  - `I am greeted`: somebody said hello to me.

  #### Scenario: Silence
  - **WHEN** nobody greets
  - **THEN** I am greeted
  ```
- **AND** the step `nobody greets` is defined
- **AND** the step `I am greeted` is defined
- **WHEN** the glossary's counterexamples are run
- **THEN** the scenario `Silence` failed
- **AND** its failure says `I am greeted`

#### Scenario: A counterexample that fails too early
- **GIVEN** the glossary:
  ```markdown
  ### The run
  - `nobody greets`: nobody says hello.
  ### After the run
  - `I am greeted`: somebody said hello to me.

  #### Scenario: Silence
  - **WHEN** nobody greets
  - **THEN** I am greeted
  ```
- **AND** the step `nobody greets` is defined to fail with `somebody came`
- **AND** the step `I am greeted` is defined to fail with `nobody said hello`
- **WHEN** the glossary's counterexamples are run
- **THEN** the scenario `Silence` failed
- **AND** its failure says `somebody came`

#### Scenario: A sentence with no counterexample
- **GIVEN** the glossary:
  ```markdown
  ### After the run
  - `I am greeted`: somebody said hello to me.
  ```
- **AND** the step `I am greeted` is defined
- **WHEN** the glossary's counterexamples are run
- **THEN** the run failed and says `I am greeted`

#### Scenario: A sentence that has no definition yet
- **GIVEN** the glossary:
  ```markdown
  ### The run
  - `nobody greets`: nobody says hello.
  ### After the run
  - `I am greeted`: somebody said hello to me.

  #### Scenario: Silence
  - **WHEN** nobody greets
  - **THEN** I am greeted
  ```
- **AND** the step `nobody greets` is defined
- **WHEN** the glossary's counterexamples are run
- **THEN** the scenario `Silence` was passed over
- **AND** the run passed
