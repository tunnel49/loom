## ADDED Requirements

### Requirement: An issue is In progress while a pull request closes it
When it handles pull requests, intake SHALL give each open issue on the project the Status In progress while at least one
open pull request, draft or ready, closes it, in place of any other Status it has. It SHALL leave an issue that is
closed, or archived on the project, as it is.

#### Scenario: A pull request that closes an issue
- **WHEN** an open pull request closes an issue with the Status Backlog and another with the Status Todo, and intake runs
- **THEN** both issues are In progress
- **AND** the log names each, by repository and number, with its new Status

#### Scenario: A pull request that is ready
- **WHEN** GitHub has given an issue the Status In review because the pull request that closes it is ready, and intake runs
- **THEN** the issue is In progress
- **AND** the pull request is In review

#### Scenario: A pull request in another repository
- **WHEN** an open pull request in one repository closes an issue in another, and intake runs
- **THEN** the issue is In progress

#### Scenario: A pull request that only mentions an issue
- **WHEN** an open pull request mentions an issue with the Status Backlog but doesn't close it, and intake runs
- **THEN** intake doesn't set the issue's Status

#### Scenario: An issue that is In progress already
- **WHEN** an issue with the Status In progress is closed by an open pull request, and intake runs
- **THEN** intake doesn't set its Status

#### Scenario: More issues than GitHub gives at once
- **WHEN** 101 open issues are on the project, an open pull request closes the last of them, and intake runs
- **THEN** that issue is In progress

### Requirement: An issue without an open pull request isn't In progress
When it handles pull requests, intake SHALL give an open issue on the project the Status Backlog when it is In progress or
In review and no open pull request closes it.

#### Scenario: The pull request was closed without a merge
- **WHEN** the only pull request that closes an issue with the Status In progress has been closed without a merge, and
  intake runs
- **THEN** the issue's Status is Backlog

#### Scenario: One of two pull requests was closed
- **WHEN** one of the two pull requests that close an issue with the Status In progress has been closed without a merge,
  and intake runs
- **THEN** intake doesn't set the issue's Status

#### Scenario: In review without a pull request
- **WHEN** an open issue has the Status In review, no pull request closes it, and intake runs
- **THEN** its Status is Backlog

#### Scenario: The pull request was merged
- **WHEN** an issue with the Status In progress was closed by the merge of its pull request, and intake runs
- **THEN** intake doesn't set its Status

## MODIFIED Requirements

### Requirement: Open issues on the project have a Status
intake SHALL give the Status Backlog to each open issue on the project that has no Status: the
issue it was started for, or, in a sweep, every one. It SHALL NOT give Backlog in place of a Status that is
set, except to an issue that is no longer being worked on, nor change an issue that is closed or
archived on the project.

#### Scenario: An issue that intake adds
- **WHEN** intake adds an open issue to the project
- **THEN** the issue's Status on the project is Backlog

#### Scenario: An issue that something else added
- **WHEN** an open issue without a Status is already on the project and intake sweeps
- **THEN** the issue's Status on the project is Backlog

#### Scenario: A Status that is already set
- **WHEN** an open issue on the project has the Status Todo and no open pull request closes it, or an issue without a
  Status gets one while intake runs
- **THEN** intake leaves that Status as it is

#### Scenario: A closed or archived issue without a Status
- **WHEN** an issue without a Status on the project is closed, or archived on the project
- **THEN** intake leaves it without one

#### Scenario: The project has no Backlog
- **WHEN** an open issue has no Status and the project's Status field has no option Backlog
- **THEN** intake still adds the issues that are missing, then fails and says the option is missing

### Requirement: A refusal doesn't stop the rest
When GitHub refuses something for one repository, pull request or issue, intake SHALL still handle the others, and then
fail with GitHub's message and the name of what it was refused for. Without an open project or one of the Status options
In progress, In review and Backlog, it SHALL fail before it changes a pull request or moves an issue, and say what is
missing.

#### Scenario: GitHub refuses one pull request
- **WHEN** GitHub refuses to add one of two pull requests
- **THEN** the other is on the project with its Status
- **AND** intake fails, with GitHub's message and the repository and number of the refused one

#### Scenario: GitHub refuses one repository
- **WHEN** GitHub refuses to list the pull requests of one of two repositories
- **THEN** those of the other are on the project
- **AND** intake fails, with GitHub's message and the repository's name

#### Scenario: A Status option is missing
- **WHEN** the project's Status has no option In review, or none Backlog, and intake runs for pull requests
- **THEN** intake changes nothing on the project, fails and says which one is missing

#### Scenario: No open project
- **WHEN** the project with the number in `config/planning.json` is closed or isn't there
- **THEN** intake changes nothing on it, fails and gives the number

#### Scenario: GitHub refuses one issue
- **WHEN** an open pull request closes two issues with the Status Backlog, and GitHub refuses to set the Status of one
- **THEN** the other is In progress
- **AND** intake fails, with GitHub's message and the repository and number of the refused one

#### Scenario: GitHub refuses the project's issues
- **WHEN** GitHub refuses to list the issues on the project
- **THEN** every open pull request is on the project with its Status
- **AND** intake fails with GitHub's message
