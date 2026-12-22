## ADDED Requirements

### Requirement: A step can work on an issue
A step SHALL be able to work on an issue in a repository of loom's organization. Its agent SHALL then
get the issue's repository, number, title and text beside the step's instructions. When the issue
can't be read, the run SHALL stop before the agent starts.

#### Scenario: A step on an issue in another repo
- **WHEN** a step runs for an issue in another repository than loom, last written by an operator
- **THEN** the model gets the step's instructions, and after them the issue's repository, number, title and text

#### Scenario: A step without an issue
- **WHEN** a step runs with no issue given
- **THEN** the model gets the step's instructions alone

#### Scenario: An issue that can't be read
- **WHEN** GitHub refuses the issue, or has none of that number
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

### Requirement: Only an operator's issue reaches the agent
A step SHALL work on an issue only when the last one to write it, by opening it, changing its text or
renaming it, is an operator: someone with the role Admin or Maintain in loom. Otherwise the run SHALL
stop before the agent starts.

#### Scenario: An issue someone else wrote
- **WHEN** a step runs for an issue opened by someone who isn't an operator, and unchanged since
- **THEN** the prepare job fails, its log names who wrote the issue and says that they are no operator, and nothing is uploaded

#### Scenario: An operator edits someone else's issue
- **WHEN** an operator has changed the text of an issue someone else opened, or renamed it, and nobody has written it since
- **THEN** the step works on it

#### Scenario: Someone else changes an operator's issue
- **WHEN** someone who isn't an operator has changed the text of an operator's issue, or renamed it, since the operator last wrote it
- **THEN** the prepare job fails, its log names who wrote it last, and nothing is uploaded

#### Scenario: A role that can't be read
- **WHEN** GitHub refuses to say which role the issue's writer has
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded
