# change-writing Specification

## Purpose

Says what the flow `propose` does: it has an agent write one Task's OpenSpec change and opens a pull request with it,
and what its run page says when that comes to nothing.

## Requirements

### Requirement: A flow writes a Task's change
The flow `propose` SHALL run the step `propose` once in the sandbox, on its repository and issue, and SHALL end with a link
to the pull request that the step opened and to the step's run. It SHALL run no other step.

#### Scenario: A Task gets its change
- **WHEN** the flow `propose` is started for issue 7 in loom-e2e and its step opens pull request 8
- **THEN** one sandbox run was started, for the step `propose`, the repository `loom-e2e` and the issue 7, and the flow succeeds with links to pull request 8 and that run

#### Scenario: The pull request can't be read
- **WHEN** the step succeeds, and the flow can't read which pull request it opened
- **THEN** the flow succeeds with a link to the step's run and a warning that says why there is none to the pull request

### Requirement: No change is an end like any other
When the step doesn't succeed, the flow SHALL end as failed and SHALL NOT run the step again. It SHALL say that no change
was written, link the step's run and say that the log of its job `act` has the agent's reason.

#### Scenario: The agent writes nothing
- **WHEN** the step's run ends as failed, since the agent wrote nothing
- **THEN** the flow fails, says that no change was written, links that run and names its job `act`, and no second run is started

### Requirement: The flow keeps to a build's rules for its step
The flow SHALL start its step at most once, SHALL stop the step's run when it takes longer than 2 hours or the flow is
cancelled, and SHALL go on where it was when the job that runs it is lost, as a build does.

#### Scenario: The flow's job is run again
- **WHEN** the job is lost while the step `propose` runs, and is run again for the same Task
- **THEN** it goes on with the same flow, and no second run of the step is started

#### Scenario: The flow is cancelled
- **WHEN** the flow is cancelled while its step runs
- **THEN** the step's run is cancelled, and the flow ends as cancelled once it has ended
