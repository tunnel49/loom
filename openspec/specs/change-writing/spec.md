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

### Requirement: The flow follows the recording
When the step's run says that a recording was asked for, the flow `propose` SHALL wait for the run of `tunnel49/starling`
that makes it, for at most 30 minutes, and link the page on its own run page. When there is no page in the end, the flow
SHALL succeed all the same, with a warning that says why and links the recording's run if there is one. When no recording
was asked for, the flow SHALL end without waiting and without a warning.

#### Scenario: The design is recorded
- **WHEN** the step opened pull request 8 for issue 7 in loom-e2e and asked for a recording, and the run `loom-e2e#7` in `tunnel49/starling` succeeds
- **THEN** the flow succeeds with links to pull request 8, the step's run and `https://tunnel49.github.io/starling/loom-e2e-7.html`

#### Scenario: The recording fails
- **WHEN** that run ends as failed
- **THEN** the flow succeeds with the link to pull request 8 and a warning that the design wasn't recorded, with a link to that run

#### Scenario: The request was refused
- **WHEN** the step's run says that GitHub refused the request with "Not Found"
- **THEN** the flow succeeds at once, with a warning that holds that message

#### Scenario: No run shows up
- **WHEN** a recording was asked for, and after 30 minutes there is no run for it, or it hasn't ended
- **THEN** the flow succeeds with a warning that says so

#### Scenario: An earlier recording of the same Task
- **WHEN** `tunnel49/starling` has an older run `loom-e2e#7`, from before this step's run
- **THEN** the flow doesn't take it for this recording

#### Scenario: Nothing to record
- **WHEN** the step's run says nothing about a recording
- **THEN** the flow succeeds as soon as it has the pull request, without a warning and without a request to `tunnel49/starling`

#### Scenario: The flow is cancelled while it waits
- **WHEN** the flow is cancelled while the design is recorded
- **THEN** the flow ends as cancelled, and the recording goes on

### Requirement: The Task links the page of its design
When the design of a Task in loom has been recorded, the flow `propose` SHALL comment the page's address on the Task's
issue, once for all recordings of that Task. It SHALL leave the issue's title and text as they are. When the comment can't
be made, the flow SHALL succeed with a warning that holds GitHub's message.

#### Scenario: The first recording
- **WHEN** the design of issue 654 in loom has been recorded for pull request 700
- **THEN** the issue has a new comment with `https://tunnel49.github.io/starling/loom-654.html` and a link to pull request 700, and its text is unchanged

#### Scenario: The design is recorded again
- **WHEN** the issue has the flow's comment with that address, and its design is recorded again
- **THEN** the issue gets no second comment

#### Scenario: A person has written the address
- **WHEN** a person's comment has the address, and the flow has made none
- **THEN** the flow makes its comment

#### Scenario: The recording failed
- **WHEN** the design wasn't recorded
- **THEN** the issue gets no comment

#### Scenario: A Task in another repository
- **WHEN** the design of a Task in loom-e2e has been recorded
- **THEN** the flow asks GitHub for no comment and gives no warning about it

#### Scenario: GitHub refuses the comment
- **WHEN** GitHub answers the comment with 403 and "Resource not accessible by integration"
- **THEN** the flow succeeds with its links, and with a warning that holds that message
