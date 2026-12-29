## MODIFIED Requirements

### Requirement: The split step goes by loom's definitions
The split step's agent SHALL be given loom's conventions on issues for what a Story, a Task and a change are. The step's own
instructions SHALL NOT define them.

#### Scenario: Told loom's definitions of a Story and a Task
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `What a Story, a Task and a Change are, from the conventions of loom`
- **AND** the agent is told `## Issues`
