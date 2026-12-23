## ADDED Requirements

### Requirement: The agent is told what to leave of its change
When a step's agent gets an OpenSpec change, it SHALL be told, before the change's text, that the change's files may
be missing from its workspace, and that ticking off the tasks and archiving the change aren't part of its work.

#### Scenario: What to leave of a change
- **WHEN** a step runs for an issue that names a change
- **THEN** the model is told both before the change's proposal, and gets the proposal, specs and task list word for word after it

#### Scenario: No change to leave
- **WHEN** a step runs for an issue that names no change
- **THEN** the model gets the issue, and neither of the two is said
