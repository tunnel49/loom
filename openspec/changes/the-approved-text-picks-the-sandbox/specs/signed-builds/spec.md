## MODIFIED Requirements

### Requirement: The page of a build's run says why it didn't start
For a Task that needs a signed copy and has none that counts, the run of the form SHALL fail for the flows `build`, `fix` and `review` before
anything is started in Temporal, with the action's own message on its page. The flow `task` SHALL start all the same, since a design may be due,
which needs no signature. When a build is due, it SHALL fail before it starts a step, with that message on the page.

#### Scenario: A build of a Task that nobody approved
- **WHEN** the flow `build`, `fix` or `review` is started from the form for dialekt#94, which nobody has approved
- **THEN** the run fails, its page has the action's message that tunnel49/dialekt#94 isn't signed, and neither a flow nor a sandbox run is started

#### Scenario: The flow task finds that a build is due
- **WHEN** the flow `task` is started for an active dialekt Task that nobody has approved, and its change is on `main`
- **THEN** no sandbox run is started, the flow fails and says that the Task's signed copy is missing, and the run's page has that beside the action's message

#### Scenario: The flow task finds that the design is due
- **WHEN** the flow `task` is started for an active dialekt Task that nobody has approved, and its change isn't written yet
- **THEN** the step `propose` runs, and the flow ends as it would have without this rule

## ADDED Requirements

### Requirement: The approved text picks the sandbox
For a Task that needs a signed copy, the kind of code by which a flow picks the sandbox of `implement` or `fix` (spec change-build) SHALL come from the
approved text alone, and an approved text that says none SHALL count as `go`. The approved text SHALL be that of the flow's own Task, from the copy
that the job had when it started the flow, also when another job finishes the flow.

#### Scenario: The kind was edited after the approval
- **WHEN** a dialekt Task was approved with `rust` under `## Code`, in a text with the line endings `\r\n`, its issue has `go` there now, and the flow `build` runs for it, or the flow `task` when a build is due
- **THEN** the step `implement` is started in the sandbox `rust`

#### Scenario: A fix after the kind was edited
- **WHEN** a dialekt Task was approved with `rust` under `## Code`, its issue has `go` there now, and the flow `fix` runs for its pull request
- **THEN** the step `fix` is started in the sandbox `rust`

#### Scenario: The approved text says no kind
- **WHEN** the approved text of a dialekt Task has no heading `## Code` or nothing under it, its issue has `rust` there now, and the flow `build` runs for it
- **THEN** the step `implement` is started in no sandbox, as for `go`

#### Scenario: No workflow takes the approved kind
- **WHEN** a dialekt Task was approved with `cobol` under `## Code`, its issue has `go` there now, and the flow `build` runs for it
- **THEN** no step is started, and the build fails and says `cobol` and the kinds that are taken

#### Scenario: The flow that was left is for another Task
- **WHEN** the job of a build of dialekt#93, approved with `rust`, is lost before a step was started, the next job is for a build of dialekt#95, approved with `go`, and each issue has the other kind now
- **THEN** that job starts `implement` for dialekt#93 in the sandbox `rust`, and after that build has ended `implement` for dialekt#95 in none

#### Scenario: The Task was approved again before the job is run again
- **WHEN** the job of a build of dialekt#93, approved with `rust`, is lost before a step was started, the Task is approved again with `go`, and the job is run again
- **THEN** it goes on with the same build, `implement` is started once, in the sandbox `rust`, and the job ends as that build did

#### Scenario: A Task that needs no signed copy
- **WHEN** the job is told that no signed copy is needed, as for loom-e2e, the Task's issue has `rust` under `## Code`, and the flow `build`, `fix` or, when a build is due, `task` runs for it
- **THEN** its step is started in the sandbox `rust`, as it would have been without this rule

### Requirement: A flow without the signed copy starts no build and no fix
When a flow is to start `implement` or `fix` for a Task that needs a signed copy, and the job that started the flow had none that it could read, or
wasn't told whether one is needed, no step SHALL be started, and the run SHALL fail and say why. Neither the issue's current text nor the copy of
another Task SHALL take the place of the missing one.

#### Scenario: The copy is missing
- **WHEN** the flow `build` or `fix`, or the flow `task` when a build is due, is started for dialekt#94, and its job is told that a signed copy is needed and is given no copy, or a path that it can't read
- **THEN** no sandbox run is started, and the run fails and says that the signed copy of tunnel49/dialekt#94 is missing or can't be read

#### Scenario: The job isn't told whether a copy is needed
- **WHEN** the flow `build` or `fix`, or the flow `task` when a build is due, is started, in dialekt or in loom-e2e, and its job is told neither that a signed copy is needed nor that none is
- **THEN** no sandbox run is started, and the run fails and says that

#### Scenario: The flow that was left has no copy
- **WHEN** the job of a flow `task` for dialekt#94, which nobody had approved, is lost before the flow found that a build is due, and the next job is for a build of dialekt#95, which is approved
- **THEN** no step is started for dialekt#94, the page has a warning that its flow failed since its signed copy is missing, and dialekt#95 is built in the sandbox of its own approved text
