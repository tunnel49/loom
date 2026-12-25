## MODIFIED Requirements

### Requirement: An issue can name the change to build
When an issue's text has a heading `## Change`, the first line under it SHALL name an OpenSpec change. Every step's
agent but that of `propose` SHALL then get its proposal, specs and task list from the step's commit, word for word and
each with its path, in place of the issue unless the step is given the discussion. When the commit lacks any of them,
the run SHALL stop before the agent starts. Without the heading, those agents get the issue as it is.

#### Scenario: An issue that names a change
- **WHEN** a step that isn't given the discussion runs for an issue that names a change, and the commit holds that change and others
- **THEN** the model gets the step's instructions, and after them the change's proposal, specs and task list, and neither its design, another change nor the issue's title, text and comments

#### Scenario: A change that isn't in the commit
- **WHEN** a step runs for an issue whose `## Change` names a change that the commit lacks or holds only in part, or none, or the step `implement` runs for one that is archived
- **THEN** the prepare job fails, its log says what the issue names and what is missing, and nothing is uploaded

## ADDED Requirements

### Requirement: A step can be given its Task's discussion
A step's definition SHALL be able to ask for the discussion. The step's agent SHALL then get, after the change, the
issue's title and text and every comment on it, word for word, the oldest first and each with who wrote it. A step whose
definition doesn't ask SHALL get no comment. A step that asks and works on no issue SHALL stop before the agent starts.

#### Scenario: A Task with a discussion
- **WHEN** a step that asks for the discussion runs for an issue that names a change and has two comments by people with Write in loom
- **THEN** the model gets the step's instructions, after them the change's proposal, specs and task list, and last the issue's title and text and the two comments with who wrote them, the oldest first

#### Scenario: An issue that names no change
- **WHEN** a step that asks for the discussion runs for an issue without `## Change` that has a comment by someone with Write in loom
- **THEN** the model gets the issue's title and text once, and after them the comment

#### Scenario: A long discussion
- **WHEN** a step that asks for the discussion runs for an issue with 101 comments by people with Write in loom
- **THEN** the model gets all 101

#### Scenario: Nobody has written anything
- **WHEN** a step that asks for the discussion runs for an issue with no comments
- **THEN** its agent is told that there are none, and the step runs

#### Scenario: A discussion that can't be read
- **WHEN** GitHub refuses the comments, or the role of someone who wrote one
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

#### Scenario: No issue to read
- **WHEN** a step that asks for the discussion is started without an issue
- **THEN** the prepare job fails and says so, and nothing is uploaded

### Requirement: Only what someone with Write in loom wrote in a discussion reaches an agent
A comment that someone without at least the role Write in loom was the last to write SHALL be left out, and the prepare
job's log SHALL name whose it was.

#### Scenario: Someone without Write
- **WHEN** an issue has a comment by someone with Write in loom, one by someone without it, one by an App, and one by someone with Write that someone without it was the last to change
- **THEN** the model gets the first alone, and the prepare job's log names who wrote the others and none of their text
