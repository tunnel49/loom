## MODIFIED Requirements

### Requirement: A build workflow takes Tasks by the kind of code they change
Each build workflow's settings SHALL say which kinds of code it takes and in which sandbox it runs the steps `implement` and
`fix`. A Task SHALL be built and fixed by the workflow that takes the kind that its issue, or for a Task that needs a signed
copy the approved text (spec signed-builds), says under `## Code`. One that says none SHALL count as `go`. When no workflow
takes the kind, no step SHALL be started. Every other step SHALL be started in no sandbox.

#### Scenario: A Task about Rust
- **WHEN** the workflow whose sandbox is `rust` takes the kind `rust`, and a build starts for a Task whose issue has `rust` under `## Code`
- **THEN** the step `implement` is started in the sandbox `rust`, and the reviews of its pull request in none

#### Scenario: A Task that says no kind
- **WHEN** a build starts for a Task whose issue has no heading `## Code`, and the workflow that takes `go` names no sandbox
- **THEN** the step `implement` is started in none, with the same inputs as before

#### Scenario: A fix for a Task about Rust
- **WHEN** a fix starts for the pull request of a Task whose issue has `rust` under `## Code`
- **THEN** the step `fix` is started in the sandbox `rust`

#### Scenario: A kind that no workflow takes
- **WHEN** a build starts for a Task whose issue has `cobol` under `## Code`
- **THEN** no step is started, and the build fails and says that kind and the kinds that are taken

#### Scenario: Two workflows that take the same kind
- **WHEN** two workflows' settings both take `rust`, and a build starts
- **THEN** no step is started, and the build fails and names both workflows

#### Scenario: An issue that can't be read
- **WHEN** GitHub keeps refusing to give the issue of a Task that needs no signed copy
- **THEN** no step is started, and the build fails with GitHub's own message
