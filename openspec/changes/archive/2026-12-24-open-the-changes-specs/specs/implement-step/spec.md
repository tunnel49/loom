## MODIFIED Requirements

### Requirement: The implement step's agent finds no more than its work takes
The implement step's agent SHALL be able to read, and not change, the repository's `FACTORY.md`, its Go module files
and the modules they name, everything under `openspec/specs/` and `.github/`, and the specs of the change that its
issue names. Beside those and what it can change, it SHALL find no file of the repository.

#### Scenario: What the agent finds
- **WHEN** the implement step runs for an issue that names no change, in a repository that also holds a `CLAUDE.md`, OpenSpec changes and decision records under `docs/decisions/`
- **THEN** its agent finds the repository's `FACTORY.md`, `go.mod`, specs, workflows, code, tests, configuration and the pages in `docs/`, and none of those three

#### Scenario: What the agent finds of its change
- **WHEN** the implement step runs for an issue that names a change, in a repository that holds that change with its design, and another change
- **THEN** its agent finds the specs of the change it builds beside what it finds otherwise, and neither the change's proposal, design and task list as files nor the other change
