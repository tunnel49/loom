## MODIFIED Requirements

### Requirement: An issue can name the change to build
When an issue's text has a heading `## Change`, the first line under it SHALL name an OpenSpec change. Every
step's agent but that of `propose` SHALL then get, in place of the issue's title and text, that change's proposal,
specs and task list from the commit the step works on, word for word and each with its path. When the commit
lacks any of them, the run SHALL stop before the agent starts. An issue without the heading is given to those agents as
it is.

#### Scenario: An issue that names a change
- **WHEN** a step runs for an issue that names a change, and the commit holds that change and others
- **THEN** the model gets the step's instructions, and after them the change's proposal, specs and task list, and neither its design, another change nor the issue's title and text

#### Scenario: A change that isn't in the commit
- **WHEN** a step runs for an issue whose `## Change` names a change that the commit lacks or holds only in part, an archived one, or none
- **THEN** the prepare job fails, its log says what the issue names and what is missing, and nothing is uploaded

## ADDED Requirements

### Requirement: The propose step is told its Task, not the change
The message of the step `propose` SHALL hold the title and text of its issue, whether or not the commit already has the
change that the issue names. The run SHALL stop before the agent starts when the issue names no change.

#### Scenario: A Task whose change isn't there yet
- **WHEN** the step `propose` runs for an issue that names the change `count-words`, which the commit lacks
- **THEN** its agent is told the issue's title and text, with the name of the change

#### Scenario: A Task whose change is there
- **WHEN** the step `propose` runs for an issue that names a change which the commit has
- **THEN** its agent is told the issue's title and text, and not the change's files

#### Scenario: An issue that names no change
- **WHEN** the step `propose` is started for an issue without `## Change`, or with something there that is no change's name
- **THEN** the prepare job fails and says so, and nothing is uploaded
