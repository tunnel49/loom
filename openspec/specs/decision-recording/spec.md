# decision-recording Specification

## Purpose

Says how a flow has a settled decision recorded, and how it ends when no record was written.

## Requirements

### Requirement: A flow has a settled decision recorded
The flow `record` SHALL run the step `record` once in the sandbox, on its repository and issue, and SHALL end with a link to
the pull request that the step opened and to the step's run. It SHALL run no other step.

#### Scenario: A decision gets its record
- **WHEN** the flow `record` is started for issue 9 in loom-e2e and its step opens pull request 10
- **THEN** one sandbox run was started, for the step `record`, the repository `loom-e2e` and the issue 9, and the flow succeeds with links to pull request 10 and that run

#### Scenario: The pull request can't be read
- **WHEN** the step succeeds, and the flow can't read which pull request it opened
- **THEN** the flow succeeds with a link to the step's run and a warning that says why there is none to the pull request

### Requirement: No record is a failed flow
When the step doesn't succeed, the flow SHALL end as failed and SHALL NOT run the step again. It SHALL say that no record
was written, link the step's run and say that the log of its job `act` has the agent's reason.

#### Scenario: The agent writes nothing
- **WHEN** the step's run ends as failed, since the issue doesn't settle the choice and the agent wrote nothing
- **THEN** the flow fails, says that no record was written, links that run and names its job `act`, and no second run is started

### Requirement: The flow keeps to a build's rules for the step it runs
The flow SHALL start its step at most once, SHALL stop the step's run when it takes longer than 2 hours or the flow is
cancelled, and SHALL go on where it was when the job that runs it is lost, as a build does.

#### Scenario: The flow's job is run again
- **WHEN** the job is lost while the step `record` runs, and is run again for the same issue
- **THEN** it goes on with the same flow, and no second run of the step is started

#### Scenario: The flow is cancelled
- **WHEN** the flow is cancelled while its step runs
- **THEN** the step's run is cancelled, and the flow ends as cancelled once it has ended
