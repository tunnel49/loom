## MODIFIED Requirements

### Requirement: The propose step opens the whole repository and only changes for writing
The propose step's agent SHALL be able to read every file of the repository, its decision records and archived changes
included. It SHALL be able to change what is under `openspec/changes/` and the file `openspec/specs/glossary.md`, and
nothing else, and the step's policy SHALL allow no other change.

#### Scenario: What the propose agent can change
- **GIVEN** the issue names the change `count-words`
- **AND** the commit holds only the files:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/archive/2026-12-01-greet/tasks.md
  openspec/specs/glossary.md
  openspec/specs/greet/spec.md
  ```
- **AND** the agent will try to write the files:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/count-words/proposal.md
  openspec/specs/glossary.md
  openspec/specs/greet/spec.md
  ```
- **WHEN** the step `propose` runs for the issue
- **THEN** the agent finds these files and no others:
  ```text
  docs/decisions/0001-greet/adr.md
  internal/greet/greet.go
  openspec/changes/archive/2026-12-01-greet/tasks.md
  openspec/specs/glossary.md
  openspec/specs/greet/spec.md
  ```
- **AND** the patch changes these files and no others:
  ```text
  openspec/changes/count-words/proposal.md
  openspec/specs/glossary.md
  ```
