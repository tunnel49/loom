## ADDED Requirements

### Requirement: A review runs in the sandbox for its repository
Every review of a commit in dialekt SHALL be started in the sandbox `rust`, and every review of another repository's commit in
none. That SHALL hold in the flows `build`, `fix` and `review`, whatever the issue says under `## Code` and whichever build
workflow was named. A reviewer's definition for a sandbox SHALL NOT count as a reviewer of its own.

#### Scenario: A build in dialekt
- **WHEN** loom has the reviewers `review` and `review-two`, each with a definition for the sandbox `rust` too, and a build has opened a pull request for an issue in dialekt without `## Code`
- **THEN** `review` and `review-two` are each started once in the sandbox `rust`, for the commit that was pushed, no other review is started, and the run page has one line for each, by those names

#### Scenario: A fix in dialekt
- **WHEN** the step `fix` has pushed a commit in dialekt for an issue without `## Code`
- **THEN** each reviewer is started once in the sandbox `rust` for that commit

#### Scenario: A commit in dialekt
- **WHEN** the flow `review` is started for a commit in dialekt and an issue without `## Code`
- **THEN** each reviewer is started once in the sandbox `rust` for that commit

#### Scenario: Go is named for a build in dialekt
- **WHEN** a build with the workflow `go`, which has no sandbox, has opened a pull request in dialekt
- **THEN** the step `implement` was started in no sandbox, and each reviewer is started in the sandbox `rust`

#### Scenario: Reviews in another repository
- **WHEN** the flow `build`, `fix` or `review` has a commit in loom or loom-e2e reviewed, for an issue that has `rust` under `## Code`
- **THEN** each reviewer is started once, in no sandbox

#### Scenario: Loom's own reviewers
- **WHEN** a build reads from the definitions on loom's `main` which steps review
- **THEN** it finds `review`, `review-general` and `review-with-history`, each once, and no other

## MODIFIED Requirements

### Requirement: A build workflow takes Tasks by the kind of code they change
Each build workflow's settings SHALL say which kinds of code it takes and in which sandbox it runs the steps `implement` and
`fix`. A Task SHALL be fixed, and unless a workflow was named also built, by the workflow that takes the kind that its issue
says under `## Code`. A Task that says none SHALL count as `go`. When no workflow takes the kind, no step SHALL be started.
Every other step but a review SHALL be started in no sandbox.

#### Scenario: A Task about Rust
- **WHEN** the workflow whose sandbox is `rust` takes the kind `rust`, and a build starts with no workflow named for a Task in loom-e2e whose issue has `rust` under `## Code`
- **THEN** the step `implement` is started in the sandbox `rust`, and the reviews of its pull request in none

#### Scenario: A Task that says no kind
- **WHEN** a build starts with no workflow named for a Task whose issue has no heading `## Code`, and the workflow that takes `go` names no sandbox
- **THEN** the step `implement` is started in none, with the same inputs as before

#### Scenario: A fix for a Task about Rust
- **WHEN** a fix starts for the pull request of a Task whose issue has `rust` under `## Code`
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
alone. Its step `implement` SHALL then run in that workflow's sandbox, or in none when the workflow has none, whatever the
issue says. A name that isn't in the settings SHALL start no step. The name SHALL have no effect on any other step or flow,
and SHALL NOT be written into the issue.

#### Scenario: Rust is named for a Task that says no kind
- **WHEN** a build is started with the workflow `rust` for an issue in loom-e2e without `## Code`
- **THEN** the step `implement` is started in the sandbox `rust` and the reviews of its pull request in none, and the issue's title, text and labels stay as they were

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
- **WHEN** the flow `fix` is started with the workflow `rust` for the pull request of a Task whose issue has no `## Code`
- **THEN** the step `fix` is started in no sandbox, as it is when no workflow is named
