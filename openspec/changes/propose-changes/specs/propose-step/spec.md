## ADDED Requirements

### Requirement: The propose step writes one change towards an issue
The propose step's agent SHALL be asked for one OpenSpec change: the first one towards what its issue asks for that the
repository doesn't hold yet, which another agent can build from the change's proposal, specs and task list alone. It
SHALL run on Opus 5.6.

#### Scenario: What the propose agent is asked
- **WHEN** the propose step runs for an issue
- **THEN** its agent is given the step's instructions and the issue's title and text, and the model asked is `claude-opus-5-6`

#### Scenario: An issue that gets a change
- **WHEN** the propose step runs for an issue, and its agent writes a new change under `openspec/changes/`
- **THEN** the patch handed back holds the files of that change and nothing else

### Requirement: The propose step leaves decisions to a person
The propose step's agent SHALL be asked to write no change that rests on a choice for a decision record that nobody has
made. It SHALL be asked to report every change it sees in the order to build them, what it chose where the issue left
something open, and what a person has to decide.

#### Scenario: Told to leave decisions
- **WHEN** the propose step runs for an issue
- **THEN** its agent is told to write no change that rests on an undecided choice, and to say in its report what a person has to decide

### Requirement: The propose step opens the whole repository and only changes for writing
The propose step's agent SHALL be able to read every file of the repository, its decision records and archived changes
included. It SHALL be able to change what is under `openspec/changes/` and nothing else, and the step's policy SHALL
allow no other change.

#### Scenario: What the propose agent can change
- **WHEN** the propose step's agent tries to change a file of the code, one under `openspec/specs/` and one under `docs/decisions/`, and adds a file under `openspec/changes/`
- **THEN** it can read all of them, the three files are left as they were, and the patch holds only the added file
