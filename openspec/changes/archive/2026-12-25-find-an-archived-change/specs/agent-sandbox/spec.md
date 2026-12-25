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
- **WHEN** a step runs for an issue whose `## Change` names a change that the commit lacks or holds only in part, or none, or the step `implement` runs for one that is archived
- **THEN** the prepare job fails, its log says what the issue names and what is missing, and nothing is uploaded

## ADDED Requirements

### Requirement: A step after the build finds an archived change
When the commit holds the change that the issue names only in `openspec/changes/archive/`, every step but `implement` and
`propose` SHALL work from it there. When it was archived more than once, the latest SHALL be the one.

#### Scenario: A review of a commit that archives its change
- **WHEN** the step `review` runs for an issue that names a change, and the commit holds that change in the archive alone
- **THEN** the model gets the change's proposal, specs and task list, word for word, each with its path in the archive

#### Scenario: Archived twice
- **WHEN** the archive holds a change of that name from 2026-12-20 and another from 2026-12-23
- **THEN** the model gets the one from 2026-12-23

#### Scenario: Another change with a longer name
- **WHEN** the issue names the change `pull-requests`, and the archive holds only `2026-12-23-merge-pull-requests`
- **THEN** the prepare job fails, and its log says what the issue names and what is missing
