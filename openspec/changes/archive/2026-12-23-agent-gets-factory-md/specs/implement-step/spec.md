## MODIFIED Requirements

### Requirement: The implement step opens the code and nothing else for change
The implement step's agent SHALL be able to read the repository's `FACTORY.md`, its Go module files
and everything under `openspec/specs/`, and to change what is under `cmd/` and `internal/`. It SHALL
find no other file of the repository, and the step's policy SHALL allow changes only where the agent can
make them.

#### Scenario: What the agent finds
- **WHEN** the implement step runs for a repository that also holds a `CLAUDE.md`, workflows, OpenSpec changes and other documents
- **THEN** its agent finds the repository's `FACTORY.md`, `go.mod`, specs and code, and none of the others

#### Scenario: The agent changes the spec
- **WHEN** the implement step's agent tries to change a file under `openspec/specs/`
- **THEN** the change is refused, and the patch holds none of it
