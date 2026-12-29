## MODIFIED Requirements

### Requirement: A step can be given its Task's discussion
A step's definition SHALL be able to ask for the discussion. The step's agent SHALL then get, after the change if
it is told one, the issue's title and text and every comment on it, word for word, the oldest first and each with who wrote
it, when it was last written, and its address. It SHALL be told when the title and text were last written. A step whose definition doesn't ask SHALL get no comment. A step that asks and works on no issue SHALL
stop before the agent starts.

#### Scenario: A Task with a discussion
- **WHEN** a step other than `propose` and `discuss` that asks for the discussion runs for an issue that names a change and has two comments by people with Write in loom
- **THEN** the model gets the step's instructions, after them the change's proposal, specs and task list, and last the issue's title and text and the two comments with who wrote them and their addresses, the oldest first

#### Scenario: A Task whose change is to be written
- **WHEN** the step `propose` runs for one of loom's issues that names a change and has a comment by someone with Write in loom, an answer of the factory and another comment by that person, whether or not the commit has that change
- **THEN** the model gets the step's instructions, after them the issue's title and text, and last all three comments with who wrote them, the oldest first, and none of the change's files

#### Scenario: What was written last
- **WHEN** a step that asks for the discussion runs for one of loom's issues with a comment that was changed later and an answer of the factory, and the issue's text or title was changed after both
- **THEN** the model gets the time of the comment's last change, the time of the answer, and the time when the title and text were last written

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
