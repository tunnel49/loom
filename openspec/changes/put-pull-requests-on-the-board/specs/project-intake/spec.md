## ADDED Requirements

### Requirement: Open pull requests are on the project
intake SHALL put every open pull request on the project, from each repository that has the topic in
`config/planning.json` or is listed there by name.

#### Scenario: A pull request that isn't on the project
- **WHEN** intake runs, and a repository with the topic and one listed by name each have an open pull request
- **THEN** both pull requests are on the project, once each
- **AND** the log names each one it added or moved, by repository and number

#### Scenario: More pull requests than GitHub gives at once
- **WHEN** a repository has 101 open pull requests
- **THEN** all of them are on the project

### Requirement: A pull request's Status follows its draft state
intake SHALL give an open pull request the Status In progress while it is a draft and In review once it is ready, in
place of any other Status it has. It SHALL leave a pull request that is archived on the project as it is.

#### Scenario: A draft
- **WHEN** intake runs and an open pull request is a draft
- **THEN** its Status is In progress

#### Scenario: A pull request that has become ready
- **WHEN** a pull request with the Status In progress is no longer a draft, and intake runs
- **THEN** its Status is In review

#### Scenario: A Status that is right already
- **WHEN** a pull request has the Status that fits it, and intake runs
- **THEN** intake doesn't set its Status

#### Scenario: An archived pull request
- **WHEN** an open pull request is archived on the project, and intake runs
- **THEN** intake doesn't set its Status, and succeeds

### Requirement: A refusal doesn't stop the rest
When GitHub refuses something for one repository or pull request, intake SHALL still handle the others, and then fail
with GitHub's message and the name of what it was refused for. Without an open project or one of the two Status options,
it SHALL fail before it changes anything, and say what is missing.

#### Scenario: GitHub refuses one pull request
- **WHEN** GitHub refuses to add one of two pull requests
- **THEN** the other is on the project with its Status
- **AND** intake fails, with GitHub's message and the repository and number of the refused one

#### Scenario: GitHub refuses one repository
- **WHEN** GitHub refuses to list the pull requests of one of two repositories
- **THEN** those of the other are on the project
- **AND** intake fails, with GitHub's message and the repository's name

#### Scenario: A Status option is missing
- **WHEN** the project's Status has no option In review
- **THEN** intake changes nothing on the project, fails and says that In review is missing

#### Scenario: No open project
- **WHEN** the project with the number in `config/planning.json` is closed or isn't there
- **THEN** intake changes nothing on it, fails and gives the number
