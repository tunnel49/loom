# split-step Specification

## Purpose

Says what the agent of the split step is asked for when it makes Tasks from a Story, what it leaves to a person, and that it
changes nothing.

## Requirements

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

### Requirement: The split step reads the whole repository and changes nothing
The split step's agent SHALL be able to read every file of the commit that a sandbox hands on, and to change none.

#### Scenario: What the split agent can change
- **GIVEN** the commit holds only the files:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/greet-twice/proposal.md
  ```
- **AND** the agent will try to write the files:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/count-words/proposal.md
  ```
- **WHEN** the step `split` runs for the issue
- **THEN** the agent finds these files and no others:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/greet-twice/proposal.md
  ```
- **AND** the agent changed no file

### Requirement: The split step builds on its suggestion and says so
Where the Story leaves something open, the split step's agent SHALL be asked to settle it as it would suggest, also when it is a choice
that nobody has made yet, to hand back the Task built on that, and to say in each Task that rests on it what the Task assumes and why.

#### Scenario: Told to say what a Task assumes
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `where the Story leaves something open, also a choice that nobody has made yet, settle it as you would suggest`
- **AND** the agent is told `build the Task on that, and say so in each Task that rests on it`
- **AND** the agent is told `assumes: each thing that the Task takes as settled and the Story leaves open, with why you settled it so`

### Requirement: The split step asks only what a person has to answer
The split step's agent SHALL be asked to assume nothing in three cases: the Story doesn't say what is gained or by whom, the work would
go against a decision that is made, or it belongs in another repository. There it SHALL be asked for a question with a suggestion, and to
leave out every Task that depends on the answer. It SHALL be told to ask nothing else.

#### Scenario: Told what to ask
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `Assume nothing in these three cases. Ask, with what you suggest and why`
- **AND** the agent is told `leave out every Task that depends on the answer, even if none is left`
- **AND** the agent is told `the Story doesn't say what is gained, or by whom`
- **AND** the agent is told `the work would go against a decision that is made`
- **AND** the agent is told `the work belongs in another repository`
- **AND** the agent is told `Ask nothing else. What you can look up or settle yourself isn't a question.`

### Requirement: The split step goes by loom's definitions
The split step's agent SHALL be given loom's conventions on issues for what a Story, a Task and a change are. The step's own
instructions SHALL NOT define them.

#### Scenario: Told loom's definitions of a Story and a Task
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `What a Story, a Task and a change are, from the conventions of loom`
- **AND** the agent is told `## Issues`
