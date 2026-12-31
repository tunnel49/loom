## RENAMED Requirements

- FROM: `### Requirement: Only an active Task gets a round`
- TO: `### Requirement: Only an active Task or Story gets a round`

## MODIFIED Requirements

### Requirement: Only an active Task or Story gets a round
The flow SHALL start no step and write nothing on an issue that is closed, lacks the label `loom:active` or is neither a Task
nor a Story, and SHALL then succeed and say why. For an issue outside loom it SHALL fail at once and say that it answers on
loom's own issues only.

#### Scenario: A Story gets an answer
- **WHEN** the flow is started for the active Story 876 in loom, whose one comment is by someone with Write in loom, and the step hands back an answer
- **THEN** one sandbox run was started, for the step `discuss` and the issue 876, and the issue has one new comment, with that answer

#### Scenario: An issue that isn't active
- **WHEN** the flow is started for a Task or a Story with a new comment by a person, and the issue is closed or doesn't have the label
- **THEN** no run is started, the issue gets no comment and no reaction, and the flow succeeds and says which of the two it is

#### Scenario: Another type of issue
- **WHEN** the flow is started for a Bug or an issue without a type that has the label, or for a pull request, with a new comment by a person
- **THEN** no run is started, the issue gets no comment and no reaction, and the flow succeeds and says that it works on Tasks and Stories only

#### Scenario: Another repository
- **WHEN** the flow is started for an issue in loom-e2e
- **THEN** no run is started, GitHub is asked for no comment, and the flow fails and says that it answers on loom's own issues only
