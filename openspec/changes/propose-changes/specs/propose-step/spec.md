## ADDED Requirements

### Requirement: The propose step breaks an issue down into OpenSpec changes
The propose step's agent SHALL be asked to break what its issue asks for down into at most four OpenSpec changes, each
of which another agent can build by itself from the change's proposal, specs and task list. It SHALL be asked to
report the order to build them in, what it chose where the issue left something open, and what is left. It SHALL
run on Opus 5.6.

#### Scenario: What the propose agent is asked
- **WHEN** the propose step runs for an issue
- **THEN** its agent is given the step's instructions and the issue's title and text, and the model asked is `claude-opus-5-6`

#### Scenario: An issue that becomes two changes
- **WHEN** the propose step runs for an issue, and its agent writes two new changes under `openspec/changes/`
- **THEN** the patch handed back holds the files of both changes and nothing else

### Requirement: The propose step opens the whole repository and only proposals for change
The propose step's agent SHALL be able to read every file of the repository, its decision records and archived changes
included. It SHALL be able to change what is under `openspec/changes/` and nothing else, and the step's policy SHALL
allow no other change.

#### Scenario: What the propose agent can change
- **WHEN** the propose step's agent tries to change a file of the code, one under `openspec/specs/` and one under `docs/decisions/`, and adds a file under `openspec/changes/`
- **THEN** it can read all of them, the three files are left as they were, and the patch holds only the added file
