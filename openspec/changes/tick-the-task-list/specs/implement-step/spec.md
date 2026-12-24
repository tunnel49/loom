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
- **THEN** its agent finds the specs and the task list of the change it builds beside what it finds otherwise, and neither the change's proposal and design as files nor the other change

## ADDED Requirements

### Requirement: The implement step's agent ticks what it did
The implement step's agent SHALL be able to change the `tasks.md` of the change that its issue names, and nothing else
under `openspec/changes/`. The step SHALL fail when its patch does anything to a `tasks.md` there but turn `[ ]` into
`[x]` at the start of a task.

#### Scenario: Tasks that were done
- **WHEN** the agent built a change with three tasks, and turned `[ ]` into `[x]` for the first two in its `tasks.md`
- **THEN** the patch passes and holds those two ticks beside the code, and the third task stays unticked

#### Scenario: Another change to the task list
- **WHEN** a patch reworded a task, added or removed one, or took away a tick in a change's `tasks.md`, beside a tick
- **THEN** the step fails, nothing is pushed, and the run page says that only ticking a box is allowed in a task list

#### Scenario: The task list itself goes or comes
- **WHEN** a patch deletes a change's `tasks.md`, or adds one to a change
- **THEN** the step fails, nothing is pushed, and the run page says that only ticking a box is allowed in a task list
