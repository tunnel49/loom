## MODIFIED Requirements

### Requirement: A step can work on an issue
A step SHALL be able to work on an issue in a repository of loom's organization. Its agent SHALL then
get the issue's work package word for word, beside the step's instructions, and nothing else of the issue.
The work package is the newest version of the issue's artifact of type `generic` with the name
`Work package`. The prepare job's log SHALL say which version of which artifact that is. When the issue can't
be read, the run SHALL stop before the agent starts.

#### Scenario: A step on an issue in another repo
- **WHEN** a step runs for an issue in another repository than loom, which has a text, a work package by someone with the role Write in loom, and other artifacts
- **THEN** the model gets the step's instructions, and after them the work package, and neither the issue's title and text nor its other artifacts

#### Scenario: The version a run worked from
- **WHEN** a step runs for an issue whose work package has two versions
- **THEN** the model gets the newest one, and the prepare job's log says the artifact's number, the version and who wrote it

#### Scenario: A step without an issue
- **WHEN** a step runs with no issue given
- **THEN** the model gets the step's instructions and no issue

#### Scenario: An issue that can't be read
- **WHEN** GitHub refuses the issue, or has none of that number
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

### Requirement: The agent is told about the repository by its FACTORY.md alone
When a step's definition opens the repository's `FACTORY.md`, its agent SHALL get that file's text beside
the step's instructions. A repository without one SHALL NOT stop the step. No `CLAUDE.md` in the
repository SHALL be given to the agent, whatever the step's definition opens.

#### Scenario: A repository with a FACTORY.md
- **WHEN** a step whose definition opens `FACTORY.md` runs for an issue in a repository that has one
- **THEN** the model gets the step's instructions, after them the text of `FACTORY.md`, and last the work package

#### Scenario: A repository without a FACTORY.md
- **WHEN** a step whose definition opens `FACTORY.md` runs for an issue in a repository that has none
- **THEN** the model gets the step's instructions and the work package alone, and the job's log says that the repository has no `FACTORY.md`

#### Scenario: A step that doesn't open FACTORY.md
- **WHEN** a step whose definition doesn't open `FACTORY.md` runs for a repository that has one
- **THEN** the model doesn't get its text

#### Scenario: A repository with CLAUDE.md files
- **WHEN** a step's definition opens a `CLAUDE.md` at the root of the repository and another in a folder, and the agent reads a file in that folder
- **THEN** the model gets the text of neither

## ADDED Requirements

### Requirement: Only a work package from someone with Write in loom reaches the agent
A step SHALL work on an issue only when the one who wrote the newest version of its work package, by
making it, changing its text or renaming it, has at least the role Write in loom. Otherwise the run SHALL
stop before the agent starts.

#### Scenario: A package from someone with Write
- **WHEN** a step runs for an issue whose work package was made by someone with the role Write, Maintain or Admin in loom, and is unchanged since
- **THEN** the step works on it

#### Scenario: A package someone else wrote
- **WHEN** a step runs for an issue whose work package was made by someone with a lower role in loom, or none, and is unchanged since
- **THEN** the prepare job fails, its log names who wrote it and says that they lack Write in loom, and nothing is uploaded

#### Scenario: Someone with Write revises someone else's package
- **WHEN** someone with Write in loom has written the newest version of a work package that someone else made
- **THEN** the step works on it

#### Scenario: Someone else revises the package
- **WHEN** someone without Write in loom has written the newest version of a work package that someone with Write made
- **THEN** the prepare job fails, its log names who wrote that version, and nothing is uploaded

#### Scenario: A role that can't be read
- **WHEN** GitHub refuses to say which role the package's writer has
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

### Requirement: A work package has a fixed structure
A step SHALL work on an issue only when it has exactly one work package, and the package's headings of the
first two levels are `# Work package`, `## Goal`, `## Scenarios` or `## Done when`, `## Tasks` and `## Limits`, in
that order and no others. Only `## Limits` MAY have nothing under it, and `## Tasks` SHALL hold a list of
items to do, `- [ ]`, with none ticked. Otherwise the run SHALL stop before the agent
starts. A line in a code block is no heading.

#### Scenario: An issue without one work package
- **WHEN** a step runs for an issue that has no work package, or several
- **THEN** the prepare job fails, its log says how many the issue has, and nothing is uploaded

#### Scenario: A package with other headings
- **WHEN** a step runs for an issue whose work package lacks one of the headings, has another one, or has them in another order
- **THEN** the prepare job fails, its log says which headings a package has and which this one has, and nothing is uploaded

#### Scenario: A section with nothing in it
- **WHEN** a step runs for an issue whose work package has nothing under its goal, its scenarios or its `## Done when`
- **THEN** the prepare job fails, its log names that heading, and nothing is uploaded

#### Scenario: A task list that can't be worked on
- **WHEN** a step runs for an issue whose work package has no open item under `## Tasks`, or an item that is ticked
- **THEN** the prepare job fails, its log says which it is, and nothing is uploaded

#### Scenario: A package with outcomes instead of scenarios
- **WHEN** a step runs for an issue whose work package has `## Done when` in place of `## Scenarios`
- **THEN** the step works on it

#### Scenario: A package without limits
- **WHEN** a step runs for an issue whose work package has nothing under `## Limits`
- **THEN** the step works on it

#### Scenario: A code block with headings
- **WHEN** a code block in the work package holds a line that looks like a heading
- **THEN** the step works on it, and the model gets the whole code block

## REMOVED Requirements

### Requirement: Only an issue from someone with Write in loom reaches the agent
**Reason**: Nothing of the issue reaches the agent but its work package. "Only a work package from someone with
Write in loom reaches the agent" takes its place.
**Migration**: Give an issue that a step is to work on a work package.
