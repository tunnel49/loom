## MODIFIED Requirements

### Requirement: The review step reads one commit and what it changed
The review step's agent SHALL get the issue the change is for, every file of the commit that a sandbox hands on,
and what the commit changed from its parent. It SHALL be able to change none of the repository's files.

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

#### Scenario: A commit with nothing before it
- **GIVEN** the commit has no parent
- **WHEN** the step `review` runs for the issue
- **THEN** the step fails, hands back nothing and says `fatal: bad revision 'HEAD^'`

### Requirement: The review step asks what will fail for real
The review step's agent SHALL be asked what will fail, or behave differently from what was intended, when the change
first runs for real, and SHALL run on Opus 5.6. The other steps' agents SHALL stay on the model they had.

#### Scenario: The review's model
- **WHEN** the step `review` runs for the issue
- **THEN** the agent is told `when this change first runs for real, what will fail or behave differently from what was intended?`
- **AND** the agent runs on the model `claude-opus-5-6`

#### Scenario: Another step's model
- **GIVEN** the step `greet` is defined as:
  ```yaml
  instructions: Greet the reader in README.md.
  permissions:
    writable: ["/README.md"]
  policy:
    allow: ["/README.md"]
  ```
- **WHEN** the step `greet` runs for the issue
- **THEN** the agent runs on the model `sonnet`

### Requirement: A review hands back findings
A step whose result is findings SHALL hand back a list of them, which may be empty, and no patch. Each finding SHALL have
a weight, `block`, `soon` or `note`, a place in the code, and what goes wrong and when. There SHALL be no verdict.

#### Scenario: A review that finds something
- **GIVEN** the agent will hand back the findings:
  ```json
  [{"weight": "block", "place": "internal/greet/greet.go:3", "problem": "It greets nobody."}]
  ```
- **WHEN** the step `review` runs for the issue
- **THEN** the step hands back these findings and nothing else:
  ```json
  [{"weight": "block", "place": "internal/greet/greet.go:3", "problem": "It greets nobody."}]
  ```
- **AND** what the step hands back can be read only with the key

#### Scenario: The agent answers in another form
- **WHEN** the agent hands back a finding with a weight that isn't one of the three
- **THEN** it is refused and told why, and can hand back its findings again

#### Scenario: No findings handed back
- **GIVEN** the agent will hand back no list of findings
- **WHEN** the step `review` runs for the issue
- **THEN** the step fails, hands back nothing and says `the agent stopped without handing back a list of findings`
