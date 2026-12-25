## ADDED Requirements

### Requirement: The pull request archives the change it builds
When a step built the OpenSpec change that its issue names, and every task in that change's `tasks.md` is ticked, the
commit that finalize pushes SHALL also hold the change archived as `openspec archive` does it. OpenSpec SHALL run without
a network and without any of the job's credentials, at the version that loom's ci validates with. No agent SHALL take
part. When the commit already holds the change in the archive, it SHALL stay as it is.

#### Scenario: A change that is done
- **WHEN** the step `implement` ran on issue 7 of loom-e2e, which names a change that adds a requirement, and its patch ticks the change's last open tasks
- **THEN** the pushed commit holds the patch's changes, the requirement in the spec under `openspec/specs/`, and the change with its ticks under `openspec/changes/archive/` and no longer beside it

#### Scenario: The step built no change
- **WHEN** the step's issue names no change, or the step is `propose`
- **THEN** the pushed commit holds the patch's changes alone

#### Scenario: Another version than ci's
- **WHEN** the version of OpenSpec that finalize runs isn't the one that loom's ci validates with
- **THEN** loom's tests fail, and the message names both versions

### Requirement: A change that can't be archived stays
When a task of the change isn't ticked, or OpenSpec can't archive the change, the pushed commit SHALL hold the patch's
changes alone. The pull request SHALL be opened all the same. Its description and the run page SHALL say that the change
isn't archived and why, with each task that isn't ticked or with OpenSpec's own message, as text that links and closes
nothing.

#### Scenario: A task that isn't ticked
- **WHEN** the agent ticked two of the change's three tasks
- **THEN** the pull request is opened without archiving the change, and its description and the run page hold the third task

#### Scenario: OpenSpec refuses
- **WHEN** every task is ticked, and the change modifies a requirement that its spec doesn't have
- **THEN** the pull request is opened without archiving the change, no file under `openspec/` differs but the task list, and its description and the run page hold OpenSpec's own message

#### Scenario: OpenSpec can't be run
- **WHEN** npm or the container's registry can't be reached
- **THEN** the pull request is opened without archiving the change, and its description and the run page hold the message of the command that failed
