# propose-step Specification

## Purpose

Says what the agent of the propose step is asked for, what it can see and change, and when it leaves a decision to a
person.

## Requirements

### Requirement: The propose step writes the change that its Task names
The propose step's agent SHALL be asked for the one OpenSpec change that its Task names, written so that another agent
can build it from the change's proposal, specs and task list alone. It SHALL run on Opus 5.6.

#### Scenario: What the propose agent is asked
- **WHEN** the propose step runs for a Task
- **THEN** its agent is given the step's instructions and the Task's title and text, and the model asked is `claude-opus-5-6`

#### Scenario: A Task gets its change
- **WHEN** the propose step runs for a Task, and its agent writes the files of a new change under `openspec/changes/`
- **THEN** the patch handed back holds those files and nothing else

### Requirement: The propose step leaves decisions to a person
The propose step's agent SHALL be asked to write nothing when the Task takes more than one change or rests on a choice
for a decision record that nobody has made, and to report how to split it or what a person has to decide.

#### Scenario: Told to leave decisions
- **WHEN** the propose step runs for a Task
- **THEN** its agent is told to write nothing when the Task rests on an undecided choice, and to say what a person has to decide

### Requirement: The propose step opens the whole repository and only changes for writing
The propose step's agent SHALL be able to read every file of the repository, its decision records and archived changes
included. It SHALL be able to change what is under `openspec/changes/` and nothing else, and the step's policy SHALL
allow no other change.

#### Scenario: What the propose agent can change
- **WHEN** the propose step's agent tries to change a file of the code, one under `openspec/specs/` and one under `docs/decisions/`, and adds a file under `openspec/changes/`
- **THEN** it can read all of them, the three files are left as they were, and the patch holds only the added file
