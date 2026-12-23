## MODIFIED Requirements

### Requirement: The pull request follows the conventions
The pull request's title, its description and the commit message SHALL come from fixed templates, the
issue's title and the reason that the built change's proposal gives, and SHALL follow `docs/conventions.md`. They
SHALL hold no text from the agent.

#### Scenario: The repo's check of the title and description
- **WHEN** loom's check `pr-title` runs on a pull request that finalize opened
- **THEN** it passes

#### Scenario: A long issue title
- **WHEN** the issue's title doesn't fit a pull request title of 60 characters
- **THEN** the pull request's title is cut after a whole word, ends in `…` and has at most 60 characters

## ADDED Requirements

### Requirement: The pull request gives the change's reason
When a step built the OpenSpec change that its issue names, the pull request's Why SHALL be the Why of that change's
proposal in the commit the step worked on, without its paragraph on the Task, followed by a link to the issue.
A paragraph SHALL stand on one line. Without a reason to give, the pull request SHALL be opened all the same, and its Why SHALL say
which issue asks for it.

#### Scenario: The reason of a named change
- **WHEN** the step `implement` ran on issue 7 of loom-e2e, which names a change whose proposal says why in two lines, and then which Task it is for
- **THEN** the pull request's Why holds the two lines as one, and a link to issue 7, and not the proposal's paragraph on its Task

#### Scenario: An issue that names no change
- **WHEN** the step `implement` ran on an issue that names no change
- **THEN** the pull request's Why links the issue and says that it asks for this

#### Scenario: A proposal without a reason
- **WHEN** the step `implement` built a change whose proposal has nothing under `## Why`
- **THEN** the pull request is opened, and its Why links the issue and says that it asks for this
