## ADDED Requirements

### Requirement: The propose step goes by loom's definitions
The propose step's agent SHALL be given loom's conventions on issues for what a Story, a Task and a change are. The step's own
instructions SHALL NOT define them.

#### Scenario: Told loom's definitions of a Task and a change
- **GIVEN** the issue names the change `count-words`
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent is told `What a Story, a Task and a change are, from the conventions of loom`
- **AND** the agent is told `## Issues`
