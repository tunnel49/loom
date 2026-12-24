## ADDED Requirements

### Requirement: A pull request's kind is on the project
intake SHALL set the project's field `PR kind` on every open pull request, from all the files it changes and in place of
any other value. The kind is Decision, Design, Code or Other: the first of these, in this order, that fits. intake SHALL
leave a pull request that is archived on the project as it is.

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

### Requirement: What a person has to decide is a decision or a design
A pull request that changes a file under `docs/decisions/` SHALL be a Decision. One SHALL be a Design when it adds or
changes a file of an open change, which is one under `openspec/changes/` but outside its `archive/`, or changes a file
under `openspec/specs/` without moving a change to the archive. Changing only the `tasks.md` of an open change SHALL NOT
make it a Design.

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

### Requirement: What is built is code
A pull request SHALL be Code when it moves a change to the archive, or changes a file that is neither under `openspec/`
nor a Markdown file. One that fits nothing else SHALL be Other.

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
- **WHEN** the project has no field `PR kind`, or the field lacks one of the four options, and intake runs
- **THEN** every open pull request is on the project with its Status
- **AND** intake fails and says that the field, or which option, is missing

#### Scenario: GitHub refuses the files of one pull request
- **WHEN** GitHub refuses to list the files of one of two open pull requests, and intake runs
- **THEN** both are on the project with their Status, and the other has its PR kind
- **AND** intake fails, with GitHub's message and the repository and number of the refused one
