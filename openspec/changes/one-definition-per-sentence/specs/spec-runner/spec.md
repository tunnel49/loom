## ADDED Requirements

### Requirement: A sentence has one definition
Every spec of the repository that runs SHALL run with the same definitions, whichever package its code is in. The run SHALL
fail when two definitions are given for a sentence, and say which, whether or not a scenario uses it.

#### Scenario: A sentence that is defined twice
- **GIVEN** the spec:
  ```markdown
  #### Scenario: Greet
  - **WHEN** I greet
  ```
- **AND** the step `I greet` is defined
- **AND** the step `I wave` is defined
- **AND** the step `I wave` is defined to fail with `no hand moved`
- **WHEN** the spec is run
- **THEN** the run failed and says `I wave`
- **AND** the step `I greet` did not run
