## MODIFIED Requirements

### Requirement: The split step makes the Tasks that its Story needs
The split step's agent SHALL be told its Story and the Story's sub-issues. It SHALL be asked for every Task that the Story
needs and the sub-issues don't cover, each of them for this repository, understood by itself, with what it contributes to the
Story and the limits that the Story sets for it. A Task SHALL NOT be asked for a value of its own. The agent SHALL run on
Opus 5.6.

#### Scenario: What the split agent is asked
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `Hand back every Task that the Story needs, however many`
- **AND** the agent is told `Each Task is for this repository, and someone who has read neither the Story nor the other Tasks understands it`
- **AND** the agent is told `gives: what the Task contributes to the Story, also when people get something only once all of the Story's Tasks are done`
- **AND** the agent is told `Every limit that the Story sets is in each Task that it holds for`
- **AND** the agent is told the issue's title and text
- **AND** the agent is told `The issue has no sub-issues.`
- **AND** the agent runs on the model `claude-opus-5-6`

## ADDED Requirements

### Requirement: The split step goes by loom's definitions
The split step's agent SHALL be given loom's conventions on issues for what a Story, a Task and a change are. The step's own
instructions SHALL NOT define them.

#### Scenario: Told loom's definitions of a Story and a Task
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `What a Story, a Task and a change are, from the conventions of loom`
- **AND** the agent is told `## Issues`
