# project-intake Specification

## Purpose

Says what intake does with the issues and pull requests on the Weave project.

## Requirements

### Requirement: Open issues on the project have a Status
intake SHALL give the Status Backlog to each open issue on the project that has no Status: the
issue it was started for, or, in a sweep, every one. It SHALL NOT change a Status that is set, nor
an issue that is closed or archived on the project.

#### Scenario: An issue that intake adds
- **WHEN** intake adds an open issue to the project
- **THEN** the issue's Status on the project is Backlog

#### Scenario: An issue that something else added
- **WHEN** an open issue without a Status is already on the project and intake sweeps
- **THEN** the issue's Status on the project is Backlog

#### Scenario: A Status that is already set
- **WHEN** an open issue on the project has a Status, or gets one while intake runs
- **THEN** intake leaves that Status as it is

#### Scenario: A closed or archived issue without a Status
- **WHEN** an issue without a Status on the project is closed, or archived on the project
- **THEN** intake leaves it without one

#### Scenario: The project has no Backlog
- **WHEN** an open issue has no Status and the project's Status field has no option Backlog
- **THEN** intake still adds the issues that are missing, then fails and says the option is missing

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

### Requirement: A pull request's kind is on the project
intake SHALL set the project's field `PR kind` on every open pull request, in place of any other value, to the kind its
changed files give it by the list in `config/planning.json`. It SHALL leave a pull request that is archived on the
project as it is.

#### Scenario: More files than GitHub gives at once
- **WHEN** the 101st file of an open pull request is the only one that isn't a Markdown file, and intake runs
- **THEN** its PR kind is Code

#### Scenario: A pull request that has changed its kind
- **WHEN** a pull request with the PR kind Design now also changes `docs/decisions/README.md`, and intake runs
- **THEN** its PR kind is Decision
- **AND** the log names it, by repository and number, with its new kind

#### Scenario: A kind that is right already
- **WHEN** a pull request has the PR kind that fits its files, and intake runs
- **THEN** intake doesn't set its PR kind

#### Scenario: The kind of an archived pull request
- **WHEN** an open pull request is archived on the project, and intake runs
- **THEN** intake doesn't set its PR kind, and succeeds

### Requirement: The kinds are configuration
`config/planning.json` SHALL list the kinds in order, each with a name, patterns in the form of `.gitignore` for the
files it is about, and optionally patterns for the files it isn't. A pull request SHALL get the first kind that one of
its changed files fits. The last kind SHALL have no patterns, and is for every pull request that fits no other.

#### Scenario: Another list of kinds
- **WHEN** the list holds the kinds `Recipe` for `/recipes/` except `*.txt`, and `Rest` without patterns, one open pull
  request adds `recipes/soup.yaml` and `notes.txt`, another only `recipes/soup.txt`, and intake runs
- **THEN** the PR kind of the first is Recipe and of the second Rest

#### Scenario: No kind for the rest
- **WHEN** the last kind in the list has patterns, or one before it has none, and intake runs
- **THEN** intake changes nothing on the project, fails and says what is wrong with the list

### Requirement: Our kinds are Decision, Design, Code and Other
By loom's own `config/planning.json`, a pull request SHALL be a Decision when it changes a decision record, else Code
when it moves an OpenSpec change to the archive, else a Design when it changes an OpenSpec change beyond its `tasks.md`
or a spec, else Code when it changes a file that is neither under `openspec/` nor Markdown, and else Other.

#### Scenario: A decision record
- **WHEN** an open pull request adds `docs/decisions/0040-count-words/adr.md` and
  `openspec/changes/count-words/proposal.md`, and intake runs
- **THEN** its PR kind is Decision

#### Scenario: A proposed change
- **WHEN** intake runs, and an open pull request adds `openspec/changes/count-words/proposal.md` and
  `config/openspec/package.json`
- **THEN** its PR kind is Design

#### Scenario: A spec changes without a change
- **WHEN** an open pull request changes `openspec/specs/tally/spec.md` and `internal/tally/tally.go`, moves nothing to
  the archive, and intake runs
- **THEN** its PR kind is Design

#### Scenario: Code
- **WHEN** an open pull request changes `internal/tally/tally.go`, `docs/design.md` and
  `openspec/changes/count-words/tasks.md`, and intake runs
- **THEN** its PR kind is Code

#### Scenario: A change is archived
- **WHEN** an open pull request only moves the files of `openspec/changes/count-words/` to
  `openspec/changes/archive/2026-12-24-count-words/` and changes `openspec/specs/tally/spec.md`, and intake runs
- **THEN** its PR kind is Code

#### Scenario: Only documentation
- **WHEN** an open pull request changes only `README.md` and `docs/design.md`, and intake runs
- **THEN** its PR kind is Other

### Requirement: A missing kind doesn't stop the rest
When the kind can't be set, intake SHALL still put the pull requests on the project with their Status, and then fail and
say why.

#### Scenario: The project has no field for the kind
- **WHEN** the project has no field `PR kind`, or the field lacks an option for one of the kinds, and intake runs
- **THEN** every open pull request is on the project with its Status
- **AND** intake fails and says that the field, or which option, is missing

#### Scenario: GitHub refuses the files of one pull request
- **WHEN** GitHub refuses to list the files of one of two open pull requests, and intake runs
- **THEN** both are on the project with their Status, and the other has its PR kind
- **AND** intake fails, with GitHub's message and the repository and number of the refused one
