## ADDED Requirements

### Requirement: A proposal waits for a person
The workflow SHALL NOT merge a pull request that the step `propose` opened, whatever repository it is in.

#### Scenario: A run of the propose step
- **WHEN** the workflow is started with a run of the step `propose`, and every other condition holds
- **THEN** nothing is merged, and the run page says that a person has to approve a proposal
