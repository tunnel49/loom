## MODIFIED Requirements

### Requirement: The implement step's agent finds no more than its work takes
The implement step's agent SHALL be able to read, and not change, the repository's `FACTORY.md`, its Go module files
and the modules they name, everything under `openspec/specs/`, `.github/` and `scripts/`, and the specs of the change
that its issue names. A script that is executable in the commit SHALL be executable for the agent. Beside those and what
it can change, it SHALL find no file of the repository.

#### Scenario: What the agent finds
- **WHEN** the implement step runs for an issue that names no change, in a repository that also holds a `CLAUDE.md`, OpenSpec changes and decision records under `docs/decisions/`
- **THEN** its agent finds the repository's `FACTORY.md`, `go.mod`, specs, workflows, code, tests, configuration and the pages in `docs/`, and none of those three

#### Scenario: What the agent finds of its change
- **WHEN** the implement step runs for an issue that names a change, in a repository that holds that change with its design, and another change
- **THEN** its agent finds the specs and the task list of the change it builds beside what it finds otherwise, and neither the change's proposal and design as files nor the other change

#### Scenario: The agent finds the setup scripts
- **WHEN** the implement step runs for a repository that holds `scripts/repo-setup.sh`, which is executable, and `scripts/lib/plan.sh`, which isn't
- **THEN** its agent finds both as the commit has them, and only the first is executable

#### Scenario: The agent changes a setup script
- **WHEN** the implement step's agent tries to change `scripts/repo-setup.sh` and to add `scripts/new.sh`
- **THEN** both are refused, and the patch holds neither

#### Scenario: A patch that changes a setup script
- **WHEN** a patch of the implement step changes `scripts/repo-setup.sh` beside a file under `internal/`
- **THEN** the step fails, nothing is pushed, and the run page names `scripts/repo-setup.sh` and not the other file
