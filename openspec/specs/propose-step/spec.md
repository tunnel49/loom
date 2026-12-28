# propose-step Specification

## Purpose

Says what the agent of the propose step is asked for, what it can see and change, and when it leaves a decision to a
person.

## Requirements

### Requirement: The propose step writes the change that its Task names
The propose step's agent SHALL be asked for the one OpenSpec change that its Task names, written so that another agent
can build it from the change's proposal, specs and task list alone. It SHALL run on Opus 5.6.

#### Scenario: What the propose agent is asked
- **GIVEN** the issue names the change `count-words`
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent is told `Write the OpenSpec Change that the Task below names`
- **AND** the agent is told `an agent that gets its proposal, specs and task list, and nothing else`
- **AND** the agent is told the issue's title and text
- **AND** the agent runs on the model `claude-opus-5-6`

#### Scenario: A Task gets its change
- **GIVEN** the issue names the change `count-words`
- **AND** the commit holds only the files:
  ```text
  openspec/changes/greet-twice/proposal.md
  ```
- **AND** the agent will try to write the files:
  ```text
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/words/spec.md
  openspec/changes/count-words/tasks.md
  ```
- **WHEN** the step `propose` runs for the issue
- **THEN** the patch changes these files and no others:
  ```text
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/words/spec.md
  openspec/changes/count-words/tasks.md
  ```

### Requirement: The propose step leaves decisions to a person
The propose step's agent SHALL be asked to write nothing when the Task takes more than one change or rests on a choice
for a decision record that nobody has made, and to report how to split it or what a person has to decide.

#### Scenario: Told to leave decisions
- **GIVEN** the issue names the change `count-words`
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent is told `Write nothing, and report why, if the Task takes more than one Change, or rests on a choice`
- **AND** the agent is told `how you would split it, or what a person has to decide`

### Requirement: The propose step opens the whole repository and only changes for writing
The propose step's agent SHALL be able to read every file of the repository, its decision records and archived changes
included. It SHALL be able to change what is under `openspec/changes/` and nothing else, and the step's policy SHALL
allow no other change.

#### Scenario: What the propose agent can change
- **GIVEN** the issue names the change `count-words`
- **AND** the commit holds only the files:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/archive/2026-12-01-greet/tasks.md
  openspec/specs/greet/spec.md
  ```
- **AND** the agent will try to write the files:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/count-words/proposal.md
  openspec/specs/greet/spec.md
  ```
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent finds these files and no others:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/archive/2026-12-01-greet/tasks.md
  openspec/specs/greet/spec.md
  ```
- **AND** the patch changes these files and no others:
  ```text
  openspec/changes/count-words/proposal.md
  ```

### Requirement: The propose step follows the Task's discussion
The propose step's agent SHALL be given its Task's discussion and asked to follow what people settled there, the latest word
of a person before the Task's text, and to take what the factory or the account of Claude's sessions wrote as a suggestion until a person agrees. It SHALL be
asked to write what was settled into the change, to report where the discussion and the text differ, and to write nothing
when a question that the work can't go on without is still open.

#### Scenario: Told to follow the discussion
- **GIVEN** the issue names the change `count-words`
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent is told `The Task's discussion`
- **AND** the agent is told `what a person wrote last counts`
- **AND** the agent is told `What the factory wrote is a suggestion until a person agrees`
- **AND** the agent is told `the account that Claude's sessions write with`

#### Scenario: Told to leave open questions to a person
- **GIVEN** the issue names the change `count-words`
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent is told `a question that the work can't go on without is still open in the discussion`

### Requirement: The propose step's agent says what changes and why
The propose step's agent SHALL be asked, beside its report, for the title, the What and the Why of its pull request, written for
someone who has read neither the Task nor the change. The title and the What SHALL say what will be so once the change is built, and
the Why why that is needed. It SHALL be asked to name no issue, pull request, person or address there, and to leave the three out
when it wrote no change.

#### Scenario: Told to say what changes and why
- **GIVEN** the issue names the change `count-words`
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent is told `They are for someone who has read neither the Task nor the Change`
- **AND** the agent is told `title: what will be true once the Change is built, so that it makes sense when read alone`
- **AND** the agent is told `what: what will be different once the Change is built`
- **AND** the agent is told `why: why that is needed, with what went wrong or was missing`
- **AND** the agent is told `name no issue, pull request, person or address in them`
- **AND** the agent is told `If you wrote no Change, hand back the report alone`

### Requirement: The propose step goes by loom's definitions
The propose step's agent SHALL be given loom's conventions on issues for what a Story, a Task and a change are. The step's own
instructions SHALL NOT define them.

#### Scenario: Told loom's definitions of a Task and a change
- **GIVEN** the issue names the change `count-words`
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent is told `What a Story, a Task and a Change are, from the conventions of loom`
- **AND** the agent is told `## Issues`
