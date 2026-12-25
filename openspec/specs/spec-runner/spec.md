# spec-runner Specification

## Purpose

Run a spec's scenarios as Go tests: each scenario's GIVEN/WHEN/THEN/AND steps run through step
definitions registered by the test, so the spec is the test. This spec is itself run that way.

## Requirements

### Requirement: Each scenario runs as a test
The spec runner SHALL read every scenario of a spec and run each one as its own test, named by
the scenario, and SHALL report each scenario as passed or failed.

#### Scenario: Two scenarios run as two tests
- **GIVEN** the spec:
  ```markdown
  ### Requirement: Greeting
  The greeter SHALL greet.

  #### Scenario: Greet once
  - **WHEN** I greet
  - **THEN** I am greeted

  #### Scenario: Greet again
  - **WHEN** I greet
  - **THEN** I am greeted
  ```
- **AND** the step `I greet` is defined
- **AND** the step `I am greeted` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Greet once` passed
- **AND** the scenario `Greet again` passed

### Requirement: Steps run in order through their definitions
The spec runner SHALL run a scenario's steps (GIVEN, WHEN, THEN and AND) one after the other, in
the order the scenario lists them, each through the step definition the test registered for it.

#### Scenario: Every kind of step runs, in order
- **GIVEN** the spec:
  ```markdown
  #### Scenario: All kinds
  - **GIVEN** a start
  - **AND** more start
  - **WHEN** something happens
  - **THEN** a result
  - **AND** another result
  ```
- **AND** the step `a start` is defined
- **AND** the step `more start` is defined
- **AND** the step `something happens` is defined
- **AND** the step `a result` is defined
- **AND** the step `another result` is defined
- **WHEN** the spec is run
- **THEN** the scenario `All kinds` passed
- **AND** the steps ran in this order:
  ```text
  a start
  more start
  something happens
  a result
  another result
  ```

### Requirement: A step's arguments come from the step's text
The spec runner SHALL pass a step's values in backticks to its definition as arguments, in
order, and SHALL match the step to its definition by the step's text with each value in
backticks written as `{}`. A fenced block indented under a step SHALL be passed to the step
whole, and SHALL never be read as part of the spec's own scenarios.

#### Scenario: Values in backticks are the step's arguments
- **GIVEN** the spec:
  ```markdown
  #### Scenario: Arguments
  - **WHEN** `alice` sends `hello`
  ```
- **AND** the step `{} sends {}` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Arguments` passed
- **AND** the step `{} sends {}` got the arguments:
  ```text
  alice
  hello
  ```

#### Scenario: A fenced block under a step is passed to it
- **GIVEN** the spec:
  ````markdown
  #### Scenario: Block
  - **GIVEN** the text:
    ```text
    #### Scenario: Not a scenario
    line two
    ```
  ````
- **AND** the step `the text:` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Block` passed
- **AND** the spec has 1 scenario
- **AND** the step `the text:` got the block:
  ```text
  #### Scenario: Not a scenario
  line two
  ```

### Requirement: A step that can't run fails its scenario
The spec runner SHALL fail a scenario at its first step that has no definition or whose
definition fails, SHALL run none of the scenario's later steps, and SHALL name that step, and the
definition's message when it failed, in the scenario's failure.

#### Scenario: A step with no definition
- **GIVEN** the spec:
  ```markdown
  #### Scenario: Undefined
  - **WHEN** something nobody defined
  - **THEN** a result
  ```
- **AND** the step `a result` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Undefined` failed
- **AND** its failure says `no step definition for "something nobody defined"`
- **AND** the step `a result` did not run

#### Scenario: A step whose definition fails
- **GIVEN** the spec:
  ```markdown
  #### Scenario: Failing
  - **WHEN** it breaks
  - **THEN** a result
  ```
- **AND** the step `it breaks` is defined to fail with `boom`
- **AND** the step `a result` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Failing` failed
- **AND** its failure says `step "it breaks": boom`
- **AND** the step `a result` did not run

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

### Requirement: A change's scenarios run with the spec's
A test that runs a spec SHALL be able to name OpenSpec changes. The scenarios that a named change has for that
spec SHALL run as the spec's own do, also when the spec isn't there yet. The spec's scenarios under a
requirement that the change modifies or removes SHALL NOT run. A change that the test doesn't name SHALL have
no effect.

#### Scenario: A change adds a scenario
- **GIVEN** the spec:
  ```markdown
  ### Requirement: Greeting
  #### Scenario: Greet once
  - **WHEN** I greet
  ```
- **AND** the change `wave` for the spec:
  ```markdown
  ## ADDED Requirements
  ### Requirement: Waving
  #### Scenario: Wave once
  - **WHEN** I wave
  ```
- **AND** the step `I greet` is defined
- **AND** the step `I wave` is defined
- **WHEN** the spec is run with the change `wave`
- **THEN** the scenario `Greet once` passed
- **AND** the scenario `Wave once` passed

#### Scenario: A change rewrites a requirement
- **GIVEN** the spec:
  ```markdown
  ### Requirement: Greeting
  #### Scenario: Greet once
  - **WHEN** I greet
  ### Requirement: Leaving
  #### Scenario: Leave
  - **WHEN** I leave
  ```
- **AND** the change `bow` for the spec:
  ```markdown
  ## MODIFIED Requirements
  ### Requirement: Greeting
  #### Scenario: Greet once
  - **WHEN** I bow
  ```
- **AND** the step `I greet` is defined
- **AND** the step `I leave` is defined
- **AND** the step `I bow` is defined
- **WHEN** the spec is run with the change `bow`
- **THEN** the scenario `Greet once` passed
- **AND** the scenario `Leave` passed
- **AND** the step `I greet` did not run

#### Scenario: A change removes a requirement
- **GIVEN** the spec:
  ```markdown
  ### Requirement: Greeting
  #### Scenario: Greet once
  - **WHEN** I greet
  ### Requirement: Leaving
  #### Scenario: Leave
  - **WHEN** I leave
  ```
- **AND** the change `stay` for the spec:
  ```markdown
  ## REMOVED Requirements
  ### Requirement: Leaving
  **Reason**: Nobody leaves.
  ```
- **AND** the step `I greet` is defined
- **AND** the step `I leave` is defined
- **WHEN** the spec is run with the change `stay`
- **THEN** the scenario `Greet once` passed
- **AND** the step `I leave` did not run

#### Scenario: A spec that only the change has
- **GIVEN** the change `wave` for the spec:
  ```markdown
  ## ADDED Requirements
  ### Requirement: Waving
  #### Scenario: Wave once
  - **WHEN** I wave
  ```
- **AND** the step `I wave` is defined
- **WHEN** the spec is run with the change `wave`
- **THEN** the scenario `Wave once` passed

#### Scenario: A change that no test names
- **GIVEN** the spec:
  ```markdown
  ### Requirement: Greeting
  #### Scenario: Greet once
  - **WHEN** I greet
  ```
- **AND** the change `wave` for the spec:
  ```markdown
  ## ADDED Requirements
  ### Requirement: Waving
  #### Scenario: Wave once
  - **WHEN** I wave
  ```
- **AND** the step `I greet` is defined
- **AND** the step `I wave` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Greet once` passed
- **AND** the step `I wave` did not run

### Requirement: A named change has to be there
A named change that is archived SHALL add nothing, since the spec holds its scenarios by then. The run SHALL
fail and name the change when it is neither open nor archived, or is open and has nothing for the spec. Where
there is no archive to look in, the run SHALL go on without the change and say that it isn't there.

#### Scenario: An archived change
- **GIVEN** the spec:
  ```markdown
  ### Requirement: Greeting
  #### Scenario: Greet once
  - **WHEN** I greet
  ```
- **AND** the change `greet` is archived
- **AND** the step `I greet` is defined
- **WHEN** the spec is run with the change `greet`
- **THEN** the scenario `Greet once` passed
- **AND** the run passed

#### Scenario: A change that is nowhere
- **GIVEN** the spec:
  ```markdown
  ### Requirement: Greeting
  #### Scenario: Greet once
  - **WHEN** I greet
  ```
- **AND** the change `greet` is archived
- **AND** the step `I greet` is defined
- **WHEN** the spec is run with the change `great`
- **THEN** the run failed and says `great`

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
