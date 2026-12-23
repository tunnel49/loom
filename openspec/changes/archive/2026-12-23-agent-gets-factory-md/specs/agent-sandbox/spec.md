## ADDED Requirements

### Requirement: The agent is told about the repository by its FACTORY.md alone
When a step's definition opens the repository's `FACTORY.md`, its agent SHALL get that file's text beside
the step's instructions. A repository without one SHALL NOT stop the step. No `CLAUDE.md` in the
repository SHALL be given to the agent, whatever the step's definition opens.

#### Scenario: A repository with a FACTORY.md
- **WHEN** a step whose definition opens `FACTORY.md` runs for an issue in a repository that has one
- **THEN** the model gets the step's instructions, after them the text of `FACTORY.md`, and last the issue

#### Scenario: A repository without a FACTORY.md
- **WHEN** a step whose definition opens `FACTORY.md` runs for an issue in a repository that has none
- **THEN** the model gets the step's instructions and the issue alone, and the job's log says that the repository has no `FACTORY.md`

#### Scenario: A step that doesn't open FACTORY.md
- **WHEN** a step whose definition doesn't open `FACTORY.md` runs for a repository that has one
- **THEN** the model doesn't get its text

#### Scenario: A repository with CLAUDE.md files
- **WHEN** a step's definition opens a `CLAUDE.md` at the root of the repository and another in a folder, and the agent reads a file in that folder
- **THEN** the model gets the text of neither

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
- **THEN** the model gets the step's instructions and no issue

#### Scenario: An issue that can't be read
- **WHEN** GitHub refuses the issue, or has none of that number
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded
