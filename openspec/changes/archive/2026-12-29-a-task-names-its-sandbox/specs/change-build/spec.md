## ADDED Requirements

### Requirement: A Task can name the sandbox it is built in
When a Task's issue names a sandbox under the heading `## Sandbox`, the steps `implement` and `fix` for that Task SHALL be
started in it. When it names none, they SHALL be started in none. Every other step SHALL be started in none.

#### Scenario: A Task that names a sandbox
- **WHEN** a build starts for a Task whose issue has `rust` under `## Sandbox`
- **THEN** the step `implement` is started in the sandbox `rust`, and the reviews of its pull request in none

#### Scenario: A Task that names no sandbox
- **WHEN** a build starts for a Task whose issue has no heading `## Sandbox`
- **THEN** the step `implement` is started in none, with the same inputs as before

#### Scenario: A fix for a Task that names a sandbox
- **WHEN** a fix starts for the pull request of a Task whose issue has `rust` under `## Sandbox`
- **THEN** the step `fix` is started in the sandbox `rust`

#### Scenario: An issue that can't be read
- **WHEN** GitHub keeps refusing to give the Task's issue
- **THEN** no step is started, and the build fails with GitHub's own message
