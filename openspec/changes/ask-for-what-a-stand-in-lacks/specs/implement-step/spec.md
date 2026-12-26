## ADDED Requirements

### Requirement: Stand-ins for real services are closed to the implement step's agent
The implement step's agent SHALL be able to read the stand-ins for real services, which are under `scaffold/`, and to run
tests that use them. It SHALL NOT be able to change them, and the step's policy SHALL NOT allow it.

#### Scenario: The agent tries to change a stand-in
- **WHEN** the implement step's agent tries to change a file under `scaffold/`, to delete one and to add one
- **THEN** each is refused, and the patch holds none of it

### Requirement: The implement step's agent asks for what a stand-in lacks
The implement step's agent SHALL be told that others change the stand-ins, and that when its work needs something that a
stand-in lacks, it builds the rest, leaves the task unticked and says in its report what the service has to be asked, what it
should answer and why.

#### Scenario: What the implement step's agent is told
- **WHEN** the implement step runs for an issue
- **THEN** the model gets those words with the step's instructions

## MODIFIED Requirements

### Requirement: The implement step's agent finds no more than its work takes
The implement step's agent SHALL be able to read, and not change, the repository's `FACTORY.md`, its Go module files
and the modules they name, everything under `openspec/specs/`, `.github/` and `scaffold/`, and the specs of the change that its
issue names. Beside those and what it can change, it SHALL find no file of the repository.

#### Scenario: What the agent finds
- **WHEN** the implement step runs for an issue that names no change, in a repository that also holds a stand-in under `scaffold/`, a `CLAUDE.md`, OpenSpec changes and decision records under `docs/decisions/`
- **THEN** its agent finds the repository's `FACTORY.md`, `go.mod`, specs, workflows, code, tests, stand-in, configuration and the pages in `docs/`, and neither the `CLAUDE.md` nor the changes nor the records

#### Scenario: What the agent finds of its change
- **WHEN** the implement step runs for an issue that names a change, in a repository that holds that change with its design, and another change
- **THEN** its agent finds the specs and the task list of the change it builds beside what it finds otherwise, and neither the change's proposal and design as files nor the other change
