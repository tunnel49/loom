## ADDED Requirements

### Requirement: A reviewer holds a change against what was decided
The step `review-governance` SHALL be asked whether a change belongs in its repository by the decision records and rules there,
and not whether it works. It SHALL be told where those are, and SHALL be told none of them. It SHALL be asked for findings
that name the record or rule they rest on, and for no others. It SHALL run on Opus 5.6 and get the files that `review` gets.

#### Scenario: The question of governance
- **WHEN** the step `review-governance` runs for the issue
- **THEN** the agent is told `does it belong here, by what has been decided? Whether it works is someone else's question.`
- **AND** the agent is told `docs/decisions/README.md says which decision record applies when.`
- **AND** the agent is told `Each finding names the record or rule it rests on. What rests on none isn't a finding.`
- **AND** the agent runs on the model `claude-opus-5-6`

#### Scenario: What the governance reviewer finds
- **GIVEN** the commit holds only the files:
  ```text
  docs/decisions/0001-greet-in-english/adr.md
  docs/decisions/README.md
  internal/greet/greet.go
  ```
- **AND** the commit changed only the file `internal/greet/greet.go`
- **WHEN** the step `review-governance` runs for the issue
- **THEN** the agent finds these files and no others:
  ```text
  change.diff
  docs/decisions/0001-greet-in-english/adr.md
  docs/decisions/README.md
  internal/greet/greet.go
  ```
- **AND** the agent changed no file
