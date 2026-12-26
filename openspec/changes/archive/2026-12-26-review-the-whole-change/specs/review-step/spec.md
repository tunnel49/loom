## MODIFIED Requirements

### Requirement: The review step reads one commit and what it changed
The review step's agent SHALL get the issue the change is for, every file of the commit that a sandbox hands on, and what
changed from the commit where it left `main`. For a commit on `main` that SHALL be what it changed from its parent. When
GitHub doesn't say where the commit left `main`, the step SHALL fail. The agent SHALL be able to change none of the
repository's files.

#### Scenario: What the review agent finds
- **GIVEN** the commit holds only the files:
  ```text
  docs/notes.md
  internal/greet/greet.go
  ```
- **AND** the commit changed only the file `internal/greet/greet.go`
- **AND** the agent will try to write the files:
  ```text
  docs/notes.md
  internal/greet/greet.go
  new.md
  ```
- **WHEN** the step `review` runs for the issue
- **THEN** the agent is told the issue's title and text
- **AND** the agent finds these files and no others:
  ```text
  change.diff
  docs/notes.md
  internal/greet/greet.go
  ```
- **AND** the agent finds in `change.diff` what the commit changed
- **AND** the agent changed no file

#### Scenario: A pull request of two commits
- **GIVEN** the commit changed only the file `internal/greet/greet.go`
- **AND** its parent isn't on `main` and changed only the file `docs/notes.md`
- **WHEN** the step `review` runs for the issue
- **THEN** the agent finds in `change.diff` what both commits changed

#### Scenario: A commit on main
- **GIVEN** the commit is on `main`
- **AND** the commit changed only the file `internal/greet/greet.go`
- **WHEN** the step `review` runs for the issue
- **THEN** the agent finds in `change.diff` what the commit changed

#### Scenario: A commit with nothing before it
- **GIVEN** the commit is on `main`
- **AND** the commit has no parent
- **WHEN** the step `review` runs for the issue
- **THEN** the step fails, hands back nothing and says `fatal: bad revision 'HEAD^'`

#### Scenario: GitHub doesn't say where the change began
- **GIVEN** GitHub refuses to compare the commit with `main` and says `Server Error`
- **WHEN** the step `review` runs for the issue
- **THEN** the step fails, hands back nothing and says `Server Error`
