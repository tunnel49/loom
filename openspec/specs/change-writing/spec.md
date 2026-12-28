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

### Requirement: The issue says why there is no design
When the step doesn't succeed for an issue in loom, the flow `propose` SHALL comment there why no design was written: the
agent's reason, as the agent's words, or, when it has none, that the step failed. It SHALL link the step's run, or the run of
the flow's own job when it knows none of the step. The flow SHALL still fail, and its run page SHALL say what it says without
the comment. A flow that wrote a design or is cancelled SHALL write no such comment.

#### Scenario: The agent says why
- **WHEN** the flow `propose` runs for issue 522 in loom, and its step's run fails and hands on the reason "The Task takes two changes."
- **THEN** the issue has one new comment, with that reason as the agent's and a link to the step's run, and the flow fails and says that no change was written, links that run and names its job `act`, as it does without the comment

#### Scenario: The step breaks down
- **WHEN** the step's run fails in its job `act`, fails because its patch is rejected, or is stopped after 2 hours, and hands on no reason
- **THEN** the issue has one new comment, which says that the step failed and that there is no reason from the agent, and links the step's run

#### Scenario: The step can't be started
- **WHEN** GitHub refuses to start the step's run
- **THEN** the issue has one new comment, which says that the step failed and links the run of the flow's job

#### Scenario: The reason can't be read
- **WHEN** the step's run fails, and GitHub keeps refusing to give what it handed on
- **THEN** the issue has the comment that says that there is no reason from the agent, with a link to the step's run, and the flow fails as it does without the comment

#### Scenario: A design is written
- **WHEN** the step opens pull request 700 for issue 522 in loom and asks for no recording
- **THEN** the flow succeeds, and the issue has no new comment

#### Scenario: Cancelled while the step runs
- **WHEN** the flow is cancelled while its step runs for issue 522 in loom
- **THEN** the issue has no new comment, and the flow ends as cancelled

#### Scenario: An issue in another repository
- **WHEN** the step's run fails for issue 7 in loom-e2e
- **THEN** the flow asks GitHub for no comment, and fails as it does today, without a warning about it

#### Scenario: GitHub refuses the comment about the design
- **WHEN** the step's run fails, and GitHub refuses the comment with "Resource not accessible by integration"
- **THEN** the flow fails, and its run page says what it says without the comment and also has that message

### Requirement: The comment mentions who asked and nobody else
The comment SHALL mention the person who asked for the design: the one who started the run of the flow's job or, when a
workflow started it, the one that the workflow names. When neither is a person's login, it SHALL mention nobody. Nothing in
the agent's text SHALL notify anyone, link or close an issue, show an image or be read as markup, as in an answer to a
discussion.

#### Scenario: Started by hand
- **WHEN** `mona` starts the flow's job by hand, or runs one again that a workflow started for `alice`, and the step fails
- **THEN** the comment mentions `mona` and nobody else

#### Scenario: Started for someone
- **WHEN** `github-actions[bot]` starts the flow's job and names `alice` as who asked, and the step fails
- **THEN** the comment mentions `alice` and nobody else

#### Scenario: Nobody to mention
- **WHEN** `github-actions[bot]` starts the flow's job, and names nobody or `tunnel49-loom-merge[bot]`, and the step fails
- **THEN** the issue has the comment, and it mentions nobody

#### Scenario: A reason that tries to act
- **WHEN** the agent's reason holds `@mallory`, `Closes #1`, `tunnel49/loom#1`, `GH-1`, the address of an issue, an image link, `<!-- loom:answer`, and a line that begins with `- `
- **THEN** the comment shows all of it as text, and has no mention but that of who asked, no link but that to the run, no image, no list, and no mark but its own

### Requirement: One comment for one try
The issue SHALL have one such comment for each run of the flow that ends without a design, also when GitHub's reply is lost or
another job goes on with the flow. It SHALL mention who asked for that flow, whichever job writes it.

#### Scenario: GitHub's reply is lost
- **WHEN** GitHub writes the comment, and its reply to the flow is lost
- **THEN** the issue has the comment once, and the flow fails as it does without the comment

#### Scenario: Another job goes on with the flow
- **WHEN** `mona` starts the flow, its job is lost right after GitHub wrote the comment and before the flow knows it, and a job that `alice` starts for the same issue goes on with the flow
- **THEN** the issue has the comment once, it mentions `mona`, and no second run of the step is started

#### Scenario: A second try
- **WHEN** a flow has ended without a design, and the flow is started again for that issue and ends with the same reason
- **THEN** the issue has two comments, each with a link to its own run of the step
