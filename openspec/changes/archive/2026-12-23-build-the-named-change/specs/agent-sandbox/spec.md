## ADDED Requirements

### Requirement: An issue can name the change to build
When an issue's text has a heading `## Change`, the first line under it SHALL name an OpenSpec change. The
step's agent SHALL then get, in place of the issue's title and text, that change's proposal, specs and task
list as they stand in the commit the step works on, word for word and each with its path. When the commit
lacks the change, its proposal or its task list, the run SHALL stop before the agent starts. An issue without
the heading is given to the agent as it is.

#### Scenario: An issue that names a change
- **WHEN** a step runs for an issue that names a change, and the commit holds that change and others
- **THEN** the model gets the step's instructions, and after them the change's proposal, specs and task list, and neither its design, another change nor the issue's title and text

#### Scenario: A change that isn't in the commit
- **WHEN** a step runs for an issue whose `## Change` names a change that the commit lacks or holds only in part, an archived one, or none
- **THEN** the prepare job fails, its log says what the issue names and what is missing, and nothing is uploaded

### Requirement: The log shows what the agent is told
The act job's log SHALL show the whole message the agent starts from: the step's instructions, the
repository's `FACTORY.md` if it gets it, and the change or issue. No line of it SHALL act as a workflow command.

#### Scenario: What the agent is told is in the log
- **WHEN** a step runs for an issue whose text holds a workflow command, in a repository with a `FACTORY.md` that the step opens
- **THEN** the act job's log holds the instructions, the text of `FACTORY.md` and the issue as the agent gets them, and the command doesn't act
