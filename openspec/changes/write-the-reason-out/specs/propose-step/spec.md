## ADDED Requirements

### Requirement: A change's reason stands on its own
The propose step's agent SHALL be asked for a Why that gives the whole reason without the Task, and for a link to the
Task as where the change comes from.

#### Scenario: Told to write the reason out
- **WHEN** the propose step runs for a Task
- **THEN** its agent is told that the proposal's Why has to give the whole reason to a reader who doesn't open the Task, and that the Task can be edited later
