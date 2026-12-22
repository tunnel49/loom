## MODIFIED Requirements

### Requirement: A step can work on an issue
A step SHALL be able to work on an issue in a repository of loom's organization. Its agent SHALL then
get the issue's repository, number, title and text beside the step's instructions. When the issue
can't be read, the run SHALL stop before the agent starts.

#### Scenario: A step on an issue in another repo
- **WHEN** a step runs for an issue in another repository than loom, last written by someone with the role Write in loom
- **THEN** the model gets the step's instructions, and after them the issue's repository, number, title and text

#### Scenario: A step without an issue
- **WHEN** a step runs with no issue given
- **THEN** the model gets the step's instructions alone

#### Scenario: An issue that can't be read
- **WHEN** GitHub refuses the issue, or has none of that number
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

## REMOVED Requirements

### Requirement: Only an operator's issue reaches the agent
**Reason**: Write in loom is only given to those trusted with its code, so it is enough for an
issue's text too.
**Migration**: "Only an issue from someone with Write in loom reaches the agent" takes its place.

## ADDED Requirements

### Requirement: Only an issue from someone with Write in loom reaches the agent
A step SHALL work on an issue only when the last one to write it, by opening it, changing its text or
renaming it, has at least the role Write in loom. Otherwise the run SHALL stop before the agent
starts.

#### Scenario: An issue from someone with Write
- **WHEN** a step runs for an issue opened by someone with the role Write, Maintain or Admin in loom, and unchanged since
- **THEN** the step works on it

#### Scenario: An issue someone else wrote
- **WHEN** a step runs for an issue opened by someone with a lower role in loom, or none, and unchanged since
- **THEN** the prepare job fails, its log names who wrote the issue and says that they lack Write in loom, and nothing is uploaded

#### Scenario: Someone with Write edits someone else's issue
- **WHEN** someone with Write in loom has changed the text of an issue someone else opened, or renamed it, and nobody has written it since
- **THEN** the step works on it

#### Scenario: Someone else changes the issue
- **WHEN** someone without Write in loom has changed the text of an issue, or renamed it, since someone with Write last wrote it
- **THEN** the prepare job fails, its log names who wrote it last, and nothing is uploaded

#### Scenario: A role that can't be read
- **WHEN** GitHub refuses to say which role the issue's writer has
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded
