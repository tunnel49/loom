## ADDED Requirements

### Requirement: A decision record waits for a person
The workflow SHALL NOT merge a pull request that the step `record` opened, whatever repository it is in.

#### Scenario: A run of the record step
- **WHEN** the workflow is started with a run of the step `record`, and every other condition holds
- **THEN** nothing is merged, and the run page says that a person has to approve a decision
