## ADDED Requirements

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
