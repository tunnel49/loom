## ADDED Requirements

### Requirement: One reviewer looks at security alone
The step `review-security` SHALL be asked what someone can do with the change that they couldn't do before, and shouldn't be able
to, and for no other problem. It SHALL be asked to say in each finding who can do what, and how, and to leave out what a scanner
flags. It SHALL hand back findings, on `claude-opus-5-6` at the effort `high`, and get the files that `review` gets.

#### Scenario: The question about security
- **WHEN** the step `review-security` runs for the issue
- **THEN** the agent is told `what can someone do with this change that they couldn't do before, and shouldn't be able to?`
- **AND** the agent is told `problem: who can do what, and how`
- **AND** the agent is told `Leave out what a scanner flags`
- **AND** the agent runs on the model `claude-opus-5-6`

#### Scenario: What the security reviewer sees
- **GIVEN** the commit holds only the files:
  ```text
  docs/notes.md
  internal/greet/greet.go
  ```
- **AND** the commit changed only the file `internal/greet/greet.go`
- **AND** the agent will try to write the files:
  ```text
  internal/greet/greet.go
  new.md
  ```
- **WHEN** the step `review-security` runs for the issue
- **THEN** the agent is told the issue's title and text
- **AND** the agent finds these files and no others:
  ```text
  change.diff
  docs/notes.md
  internal/greet/greet.go
  ```
- **AND** the agent finds in `change.diff` what the commit changed
- **AND** the agent changed no file

#### Scenario: A way in that the change opens
- **GIVEN** the agent will hand back the findings:
  ```json
  [{"weight": "block", "place": "internal/greet/greet.go:3", "problem": "Anyone with a GitHub account can tell the agent what to do, by commenting on an issue: the writer's role is no longer checked."}]
  ```
- **WHEN** the step `review-security` runs for the issue
- **THEN** the step hands back these findings and nothing else:
  ```json
  [{"weight": "block", "place": "internal/greet/greet.go:3", "problem": "Anyone with a GitHub account can tell the agent what to do, by commenting on an issue: the writer's role is no longer checked."}]
  ```
