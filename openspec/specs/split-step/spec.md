# split-step Specification

## Purpose

Says what the agent of the split step is asked for when it makes Tasks from a Story, what it leaves to a person, and that it
changes nothing.

## Requirements

### Requirement: The split step makes the Tasks that its Story needs
The split step's agent SHALL be told its Story and the Story's sub-issues. It SHALL be asked for every Task that the Story
needs and the sub-issues don't cover, each of them one change that stands by itself, says what it gives the Story, and has the limits that the
Story sets for it. It SHALL run on Opus 5.6.

#### Scenario: What the split agent is asked
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `Hand back every Task that the Story needs, however many`
- **AND** the agent is told `A Task is exactly one change in this repository`
- **AND** the agent is told `gives: what people get from it of what the Story is for`
- **AND** the agent is told `Every limit that the Story sets is in each Task that it holds for`
- **AND** the agent is told the issue's title and text
- **AND** the agent is told `The issue has no sub-issues.`
- **AND** the agent runs on the model `claude-opus-5-6`

### Requirement: The split step lists what is unclear
The split step's agent SHALL be asked to list what is unclear, each with a suggestion, and to hand back no Task that rests on it:
a question that would change the Tasks, a choice that nobody has made and that later work has to follow, a Story that doesn't
say what is gained and by whom, and work in another repository.

#### Scenario: Told to list what is unclear
- **WHEN** the step `split` runs for the issue
- **THEN** the agent is told `Don't guess. List as unclear, each with what you suggest and why`
- **AND** the agent is told `a question whose answer would change the Tasks`
- **AND** the agent is told `a choice that nobody has made and that later work has to follow`
- **AND** the agent is told `that the Story doesn't say what is gained, or by whom`
- **AND** the agent is told `work that the Story needs in another repository`
- **AND** the agent is told `Leave out every Task that rests on something unclear, even if none is left`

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
