## MODIFIED Requirements

### Requirement: Every step's agent gets loom's prompt
The act job SHALL give a step's agent the prompt on loom's `main` for the kind of result the step hands back, a patch,
findings or an answer, in place of Claude Code's built-in system prompt. The agent SHALL get no instructions of Claude Code's
about git or pull requests.

#### Scenario: Loom's prompt
- **WHEN** the act job runs for a step
- **THEN** the model gets loom's prompt beside the step's instructions, and neither Claude Code's built-in system prompt nor its git instructions

#### Scenario: The prompt of a step that hands back findings
- **WHEN** the act job runs for a step whose result is findings
- **THEN** the model gets loom's prompt for findings, and not the one for patches

#### Scenario: The prompt of a step that hands back an answer
- **WHEN** the act job runs for a step whose result is an answer
- **THEN** the model gets loom's prompt for answers, and neither the one for patches nor the one for findings

### Requirement: An issue can name the change to build
When an issue's text has a heading `## Change`, the first line under it SHALL name an OpenSpec change. Every step's
agent but those of `propose` and `discuss` SHALL then get its proposal, specs and task list from the step's commit, word
for word and each with its path, in place of the issue unless the step is given the discussion. When the commit lacks any
of them, the run SHALL stop before the agent starts. Without the heading, those agents get the issue as it is.

#### Scenario: An issue that names a change
- **WHEN** a step that isn't given the discussion runs for an issue that names a change, and the commit holds that change and others
- **THEN** the model gets the step's instructions, and after them the change's proposal, specs and task list, and neither its design, another change nor the issue's title, text and comments

#### Scenario: A change that isn't in the commit
- **WHEN** a step other than `propose` and `discuss` runs for an issue whose `## Change` names a change that the commit lacks or holds only in part, or none, or the step `implement` runs for one that is archived
- **THEN** the prepare job fails, its log says what the issue names and what is missing, and nothing is uploaded

### Requirement: A step after the build finds an archived change
When the commit holds the change that the issue names only in `openspec/changes/archive/`, every step but `implement`,
`propose` and `discuss` SHALL work from it there. When it was archived more than once, the latest SHALL be the one.

#### Scenario: A review of a commit that archives its change
- **WHEN** the step `review` runs for an issue that names a change, and the commit holds that change in the archive alone
- **THEN** the model gets the change's proposal, specs and task list, word for word, each with its path in the archive

#### Scenario: Archived twice
- **WHEN** the archive holds a change of that name from 2026-12-20 and another from 2026-12-23
- **THEN** the model gets the one from 2026-12-23

#### Scenario: Another change with a longer name
- **WHEN** the issue names the change `pull-requests`, and the archive holds only `2026-12-23-merge-pull-requests`
- **THEN** the prepare job fails, and its log says what the issue names and what is missing

### Requirement: A step can be given its Task's discussion
A step's definition SHALL be able to ask for the discussion. The step's agent SHALL then get, after the change if
it is told one, the issue's title and text and every comment on it, word for word, the oldest first and each with who wrote
it and its address. A step whose definition doesn't ask SHALL get no comment. A step that asks and works on no issue SHALL
stop before the agent starts.

#### Scenario: A Task with a discussion
- **WHEN** a step other than `discuss` that asks for the discussion runs for an issue that names a change and has two comments by people with Write in loom
- **THEN** the model gets the step's instructions, after them the change's proposal, specs and task list, and last the issue's title and text and the two comments with who wrote them and their addresses, the oldest first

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
job's log SHALL name whose it was. The only exception SHALL be an answer of the factory: a comment on one of loom's own
issues that `github-actions[bot]` was the last to write and that begins with the mark of an answer, `<!-- loom:answer`. The
agent SHALL get it as the factory's.

#### Scenario: Someone without Write
- **WHEN** an issue has a comment by someone with Write in loom, one by someone without it, one by an App, and one by someone with Write that someone without it was the last to change
- **THEN** the model gets the first alone, and the prepare job's log names who wrote the others and none of their text

#### Scenario: The factory's own answer
- **WHEN** a step that asks for the discussion runs for an issue with a comment by someone with Write in loom, an answer of the factory after it, and then another by that person
- **THEN** the model gets all three in that order, the second word for word and as written by the factory

#### Scenario: Someone changes the factory's answer
- **WHEN** an answer of the factory was last changed by someone with Write in loom, or by someone without it
- **THEN** the model gets the first as written by that person, and not the second, whose last writer the prepare job's log names

#### Scenario: What only looks like the factory's answer
- **WHEN** an issue of loom's has a comment by `github-actions[bot]` without the mark, one with the mark by someone without Write in loom, and an issue in another repository has one by `github-actions[bot]` with the mark
- **THEN** the model gets none of the three, and the prepare job's log names who wrote them
