## MODIFIED Requirements

### Requirement: Only an issue from someone with Write in loom reaches the agent
A step SHALL work on an issue only when the last one to write it, by opening it, changing its text or
renaming it, has at least the role Write in loom. The only exception SHALL be an issue of loom's that
`github-actions[bot]`, the name of a workflow's own token, was the last to write: there, every workflow
is loom's. Otherwise the run SHALL stop before the agent starts.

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

#### Scenario: An issue that the factory wrote
- **WHEN** a step runs for an issue in loom that `github-actions[bot]` was the last to write, by opening it, changing its text or renaming it
- **THEN** the step works on it

#### Scenario: Someone else changes what the factory wrote
- **WHEN** someone without Write in loom has changed the text of an issue in loom, or renamed it, since `github-actions[bot]` last wrote it
- **THEN** the prepare job fails, its log names who wrote it last, and nothing is uploaded

#### Scenario: A workflow's issue in another repository
- **WHEN** a step runs for an issue in another repository than loom that `github-actions[bot]` was the last to write
- **THEN** the prepare job fails, its log names who wrote it last, and nothing is uploaded

#### Scenario: Another App's issue
- **WHEN** a step runs for an issue in loom that an App other than `github-actions[bot]` was the last to write
- **THEN** the prepare job fails, its log names who wrote it last, and nothing is uploaded
