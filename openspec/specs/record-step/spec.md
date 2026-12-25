# record-step Specification

## Purpose

Says what the agent of the record step is asked for, what it can see and change, and when it leaves a decision open.

## Requirements

### Requirement: The record step writes the decision that its issue settles
The record step's agent SHALL be asked for one decision record of what its issue settles, by the repository's own rules
for records, and for nothing that the issue doesn't say. It SHALL run on Opus 5.6.

#### Scenario: What the record agent is asked
- **WHEN** the step `record` runs for an issue
- **THEN** its agent is given the step's instructions and the issue's title and text, and the model asked is `claude-opus-5-6`

#### Scenario: An issue that names a change too
- **WHEN** the step `record` runs for an issue that names an OpenSpec change, whether the repository has that change or not
- **THEN** its agent is given the issue's title and text, and nothing of the change

#### Scenario: An issue gets its record
- **WHEN** the step `record` runs for an issue, and its agent adds a folder with a record under `docs/decisions/` and a line to the list there
- **THEN** the patch handed back holds those two files and nothing else

### Requirement: The record step decides nothing itself
The record step's agent SHALL be asked to write nothing when the issue doesn't settle the choice or settles more than one,
and to report what is open.

#### Scenario: Told to leave open what is open
- **WHEN** the step `record` runs for an issue
- **THEN** its agent is told to write nothing when the issue doesn't settle the choice, and to report what is open

### Requirement: The record step opens the whole repository and only the records for writing
The record step's agent SHALL be able to read every file of the repository. It SHALL be able to change what is under
`docs/decisions/` and nothing else, and the step's policy SHALL allow no other change.

#### Scenario: What the record agent can change
- **WHEN** the step's agent tries to change a file of the code, `docs/sandbox.md` and one under `openspec/changes/`, and adds a file under `docs/decisions/`
- **THEN** it can read all of them, the three files are left as they were, and the patch holds only the added file
