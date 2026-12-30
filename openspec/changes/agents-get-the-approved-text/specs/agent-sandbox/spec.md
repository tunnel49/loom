## MODIFIED Requirements

### Requirement: A step can work on an issue
A step SHALL be able to work on an issue in a repository of loom's organization. Its agent SHALL then
get the issue's repository, number, title and text beside the step's instructions. When the issue
can't be read, the run SHALL stop before the agent starts. For a step that needs a signed copy of its Task, the title and
text SHALL come from that copy and not from the issue (spec signed-builds).

#### Scenario: A step on an issue in another repo
- **WHEN** a step runs for an issue in another repository than loom, last written by someone with the role Write in loom
- **THEN** the model gets the step's instructions, and after them the issue's repository, number, title and text

#### Scenario: A step without an issue
- **WHEN** a step runs with no issue given
- **THEN** the model gets the step's instructions and no issue

#### Scenario: An issue that can't be read
- **WHEN** GitHub refuses the issue, or has none of that number
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

### Requirement: Only an issue from someone with Write in loom reaches the agent
A step that needs no signed copy of its Task (spec signed-builds) SHALL work on an issue only when the last one to write it,
by opening it, changing its text or renaming it, has at least the role Write in loom. The only exception SHALL be an issue of
loom's that `github-actions[bot]`, the name of a workflow's own token, opened and that nobody has changed or renamed
since: there, every workflow is loom's. Otherwise the run SHALL stop before the agent starts.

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

#### Scenario: An issue that the factory filed
- **WHEN** a step runs for an issue in loom that `github-actions[bot]` opened, and nobody has changed its text or renamed it since
- **THEN** the step works on it

#### Scenario: A stranger's text that a job changed afterwards
- **WHEN** someone without Write in loom has written the text of an issue in loom, and `github-actions[bot]` has then changed the text or renamed the issue
- **THEN** the prepare job fails, its log names who wrote it last, and nothing is uploaded

#### Scenario: A workflow's issue in another repository
- **WHEN** a step runs for an issue in another repository than loom that `github-actions[bot]` opened, and nobody has changed since
- **THEN** the prepare job fails, its log names who wrote it last, and nothing is uploaded

### Requirement: An issue can name the change to build
The first line under a heading `## Change` in an issue's text SHALL name an OpenSpec change, unless the step needs a signed
copy (spec signed-builds). Every step's agent but those of `propose` and `discuss` SHALL then get its proposal, specs and task
list from the step's commit, word for word and each with its path, in place of the issue unless the step is given the
discussion. When the commit lacks any, the run SHALL stop before the agent starts. Without the heading, they get the issue.

#### Scenario: An issue that names a change
- **WHEN** a step that isn't given the discussion runs for an issue that names a change, and the commit holds that change and others
- **THEN** the model gets the step's instructions, and after them the change's proposal, specs and task list, and neither its design, another change nor the issue's title, text and comments

#### Scenario: A change that isn't in the commit
- **WHEN** a step other than `propose` and `discuss` runs for an issue whose `## Change` names a change that the commit lacks or holds only in part, or none, or the step `implement` runs for one that is archived
- **THEN** the prepare job fails, its log says what the issue names and what is missing, and nothing is uploaded

### Requirement: A step can be given its Task's discussion
A step's definition SHALL be able to ask for the discussion. Its agent SHALL then get, after the change if it is told one,
the issue's title and text and every comment, word for word, the oldest first and each with who wrote it, when it was
last written, and its address. It SHALL be told when the title and text were last written, unless they are a signed copy's
(spec signed-builds). A step that doesn't ask SHALL get no comment. One that asks and has no issue SHALL stop before the
agent starts.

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

#### Scenario: A signed Task with a discussion
- **WHEN** the step `review-with-history` runs for an approved dialekt Task that was edited after its approval and has a comment by someone with Write in loom
- **THEN** the model gets the approved title, text and change, each once, and last the comment, is told that the title and text are the approved ones, and is told nothing of when the Task was last written
