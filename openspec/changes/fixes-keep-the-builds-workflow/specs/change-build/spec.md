## ADDED Requirements

### Requirement: Each build workflow has a sandbox of its own
No two build workflows in loom's settings SHALL have the same sandbox, and no two SHALL have none. Otherwise a build and a fix SHALL start
no step, since a pull request couldn't say which of them built it.

#### Scenario: Two workflows with the same sandbox
- **WHEN** the workflows `rust` and `also-rust` both have the sandbox `rust`, or `go` and `also-go` both have none, no two take the same kind of code, and a build or a fix starts
- **THEN** no step is started, and the flow fails and names both workflows

## MODIFIED Requirements

### Requirement: A build workflow takes Tasks by the kind of code they change
Each build workflow's settings SHALL say which kinds of code it takes and in which sandbox it runs the steps `implement` and
`fix`. A build with no workflow named, and a fix of a pull request with no workflow on record, SHALL run in the workflow that takes the
kind that the Task's issue says under `## Code`. A Task that says none SHALL count as `go`. When no workflow takes the kind, no step SHALL be started.
Every other step but a review SHALL be started in no sandbox.

#### Scenario: A Task about Rust
- **WHEN** the workflow whose sandbox is `rust` takes the kind `rust`, and a build starts with no workflow named for a Task in loom-e2e whose issue has `rust` under `## Code`
- **THEN** the step `implement` is started in the sandbox `rust`, and so are the reviews of its pull request

#### Scenario: A Task that says no kind
- **WHEN** a build starts with no workflow named for a Task whose issue has no heading `## Code`, and the workflow that takes `go` names no sandbox
- **THEN** the step `implement` is started in none, with the same inputs as before

#### Scenario: A fix for a Task about Rust
- **WHEN** a fix starts for a pull request with no workflow on record, of a Task whose issue has `rust` under `## Code`
- **THEN** the step `fix` is started in the sandbox `rust`

#### Scenario: A kind that no workflow takes
- **WHEN** a build starts with no workflow named for a Task whose issue has `cobol` under `## Code`
- **THEN** no step is started, and the build fails and says that kind and the kinds that are taken

#### Scenario: Two workflows that take the same kind
- **WHEN** two workflows' settings both take `rust`, and a build starts
- **THEN** no step is started, and the build fails and names both workflows

#### Scenario: An issue that can't be read
- **WHEN** a build starts with no workflow named, and GitHub keeps refusing to give the Task's issue
- **THEN** no step is started, and the build fails with GitHub's own message

### Requirement: A build runs in the workflow that its starter names
Whoever starts the flow `build` or `task` SHALL be able to name one of the build workflows in loom's settings, for that flow
alone. Its step `implement`, and the reviews of what that pushes, SHALL then run in that workflow's sandbox, or in none when
the workflow has none, whatever the issue says. A name that isn't in the settings SHALL start no step. The name SHALL have no effect on any other step, nor on
any other flow but `fix`, and SHALL NOT be written into the issue.

#### Scenario: Rust is named for a Task that says no kind
- **WHEN** a build is started with the workflow `rust` for an issue in loom-e2e without `## Code`
- **THEN** the step `implement` and the reviews of its pull request are started in the sandbox `rust`, and the issue's title, text and labels stay as they were

#### Scenario: Go is named for a Task that says another kind
- **WHEN** a build is started with the workflow `go`, which has no sandbox, for an issue that has `rust` under `## Code`, or `cobol`, which no workflow takes
- **THEN** the step `implement` is started in no sandbox

#### Scenario: The issue is edited after the start
- **WHEN** a build is started with the workflow `rust`, and the issue gets `go` under `## Code` before the step `implement` is started
- **THEN** the step is started in the sandbox `rust`

#### Scenario: The flow task builds with a named workflow
- **WHEN** the flow `task` is started with the workflow `rust` for a Task whose issue has no `## Code`, and its build is due
- **THEN** the step `implement` is started in the sandbox `rust`

#### Scenario: The flow task finds that the design is due
- **WHEN** the flow `task` is started with the workflow `rust`, and the Task's design is due
- **THEN** the step `propose` is started in no sandbox

#### Scenario: A workflow that loom doesn't have
- **WHEN** the flow `build`, or the flow `task` for a Task whose design or build is due, is started with the workflow `cobol`, and the settings have `go` and `rust`
- **THEN** no step is started, and the run fails with a message on its page that names `cobol` as the workflow that was asked for, and `go` and `rust` as those there are

#### Scenario: The next build of the same Task
- **WHEN** a build with the workflow `rust` has ended for an issue without `## Code`, and another build of that issue is started with no workflow named
- **THEN** the second build starts the step `implement` in no sandbox

#### Scenario: A fix with a named workflow
- **WHEN** the flow `fix` is started with the workflow `rust` for a pull request with no workflow on record, of a Task whose issue has no `## Code`
- **THEN** the step `fix` is started in no sandbox, as it is when no workflow is named

### Requirement: A build that was left keeps its workflow
A flow `build`, `task` or `fix` that a lost job left open SHALL go on with the workflow that it was started with, or with none named when it
had none, whatever the next job names. The next job SHALL take such a flow for its own only when it names the same workflow, or
when neither names one. Otherwise it SHALL finish that flow first and then run its own.

#### Scenario: The next job names another workflow
- **WHEN** a build with the workflow `rust` is left by a lost job before its step is started, and the next job is for a build of the same issue, which has no `## Code`, with the workflow `go` or with none named
- **THEN** the build that was left starts its step `implement` in the sandbox `rust`, and once it has ended the job runs a build of its own, whose step is started in no sandbox, and ends as that one did

#### Scenario: The job with a named workflow is run again
- **WHEN** the job is lost while the step of a build with the workflow `rust` runs, and is run again for the same issue and workflow
- **THEN** it goes on with the same build and ends as that one did, and no second run of the step is started

#### Scenario: The next job names another workflow for a fix
- **WHEN** a fix with no workflow named, of the pull request from the branch `implement/7-rust_count-words`, is left by a lost job before its step is started, and the next job is for a fix for the same issue with the workflow `go`
- **THEN** the fix that was left starts its step in the sandbox `rust`, and once it has ended the job runs a fix of its own, which starts no step, and ends as failed
