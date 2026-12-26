## Purpose

How a proposed change gets corrected when people have written on its pull request what has to be different: which pull
request the flow `correct` takes, and when it fails.

## ADDED Requirements

### Requirement: A flow has a proposed change corrected
The flow `correct` SHALL run the step `correct` once in the sandbox, on its repository and issue and on the newest commit of the
open pull request to `main` that the step `propose` opened for that issue. It SHALL end with links to that pull request and to
the step's run, and SHALL run no other step.

#### Scenario: A proposal is corrected
- **WHEN** the flow `correct` is started for issue 7 in loom-e2e, whose open pull request 8 from the step `propose` ends in the commit `c0ff33`
- **THEN** one sandbox run was started, for the step `correct`, the repository `loom-e2e`, the issue 7 and the commit `c0ff33`, and the flow succeeds with links to pull request 8 and that run

#### Scenario: Other pull requests are open
- **WHEN** pull requests are also open in the repository from a person, from the step `propose` for issue 70, from the step `implement` for issue 7, and from a fork with a branch of the same name
- **THEN** the step works on none of these

### Requirement: Without a correction the flow fails
The flow SHALL end as failed when nothing was corrected, and SHALL say why. It SHALL NOT run the step again, and SHALL start no
run when it finds no such pull request, or more than one.

#### Scenario: Nothing to correct
- **WHEN** the step's job `prepare` fails since nothing on the pull request says what to correct
- **THEN** the flow fails with that job's message, and links the pull request and the step's run

#### Scenario: The agent changes nothing
- **WHEN** the step's run ends as failed, since the agent changed nothing
- **THEN** the flow fails, says that nothing was corrected, links the pull request and that run, and says that the log of its job `act` has the agent's reason

#### Scenario: No open proposal
- **WHEN** the step `propose` opened no pull request for the issue, or it is merged or closed
- **THEN** the flow fails, says that the issue has no open pull request with a proposed change, and no sandbox run is started

#### Scenario: Two open proposals
- **WHEN** two open pull requests of the step `propose` are for the issue
- **THEN** the flow fails with links to both and says that one has to be closed first, and no sandbox run is started

#### Scenario: GitHub refuses the list
- **WHEN** GitHub refuses to list the repository's pull requests
- **THEN** the flow fails with GitHub's own message, and no sandbox run is started

### Requirement: The flow keeps to a build's rules for its step
The flow SHALL start and stop its step's run as a build does: it SHALL stop the run when it takes longer than 2 hours or
the flow is cancelled, and SHALL go on where it was when the job that runs it is lost.

#### Scenario: The flow's job is run again
- **WHEN** the job is lost while the step `correct` runs, and is run again for the same Task
- **THEN** it goes on with the same flow, and no second run of the step is started

#### Scenario: The flow is cancelled
- **WHEN** the flow is cancelled while its step runs
- **THEN** the step's run is cancelled, and the flow ends as cancelled once it has ended
