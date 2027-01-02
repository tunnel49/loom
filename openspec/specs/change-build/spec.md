# change-build Specification

## Purpose

Says how the factory builds one change on Temporal: which steps it runs, and what happens when
something is lost or takes too long.

## Requirements

### Requirement: A build runs the step on its issue
A build SHALL run the step `implement` in the sandbox on its repository and issue, and SHALL end as
the step did, with a link to the step's run. When the step failed, the build SHALL name the job that failed and give
that job's own message. When GitHub refuses to start the step, the build SHALL fail with GitHub's own message.

#### Scenario: The step succeeds
- **WHEN** a build of issue 41 in loom-e2e runs and its step succeeds
- **THEN** one sandbox run was started, for the step `implement`, the repository `loom-e2e` and the issue 41, and the build succeeds with a link to that run

#### Scenario: The step doesn't succeed
- **WHEN** the step's run ends as failed because its job `finalize` failed with "the patch changes nothing", or is cancelled in GitHub
- **THEN** the build fails, and says how the run ended with a link to it, and for the failed one also the job and its message

#### Scenario: The reason can't be read
- **WHEN** the step's run ends as failed, and GitHub doesn't give the failed job's message
- **THEN** the build fails, and says how the run ended with a link to it, and that the reason couldn't be read with GitHub's own message

#### Scenario: GitHub refuses to start the step
- **WHEN** GitHub refuses the request that starts the step
- **THEN** the build fails with GitHub's own message, and starts nothing

### Requirement: A build starts its step at most once
A build SHALL never start its step's run a second time, except after one that Claude's limit stopped. When it can't tell
whether GitHub started the run, it SHALL look for that run and go on with it, and SHALL fail when the run doesn't show up.

#### Scenario: GitHub's answer is lost
- **WHEN** GitHub starts the run but its answer is lost
- **THEN** the build goes on with that run, and no second run is started

#### Scenario: GitHub's answer is lost and the run is listed late
- **WHEN** GitHub's answer is lost and the run isn't in GitHub's list of runs the first times the build looks
- **THEN** the build goes on with that run once it is listed, and no second run is started

#### Scenario: The run never shows up
- **WHEN** GitHub's answer is lost and the run is still not listed after 5 minutes
- **THEN** the build fails with GitHub's own message and says that the step may have been started, and no second run is started

#### Scenario: An earlier run of the same issue
- **WHEN** GitHub's answer is lost and the list holds a run of the same step and issue from before the build
- **THEN** the build doesn't take it for its own

### Requirement: A step doesn't outlive its build
A build SHALL stop its step's run when the step takes longer than 2 hours or the build is cancelled,
and SHALL end only once that run has ended.

#### Scenario: The step takes too long
- **WHEN** the step's run hasn't ended after 2 hours
- **THEN** the run is cancelled, and the build fails once it has ended and says that the step took too long

#### Scenario: The build is cancelled
- **WHEN** a build is cancelled while its step runs
- **THEN** the step's run is cancelled, and the build ends as cancelled once it has ended

#### Scenario: The build is cancelled while its step is being started
- **WHEN** a build is cancelled before GitHub has answered the request that starts the step
- **THEN** the step's run is cancelled, and the build ends as cancelled once it has ended

#### Scenario: The step ends just before it is stopped
- **WHEN** GitHub answers that a run to be cancelled has already ended
- **THEN** the build goes on with that run if it succeeded, and else says that the step took too long, or ends as cancelled, and nothing of GitHub's answer

### Requirement: A form starts a build
Loom SHALL have a form that starts a build of an issue in a repository. Anyone with the role Write,
Maintain or Admin in loom SHALL be able to start one, and nobody else. Its run SHALL be titled by the
repository and issue, SHALL last until the build has ended, and SHALL end as the build did, with the
build's result on the run page.

#### Scenario: A build that succeeds
- **WHEN** a build of issue 41 in loom-e2e is started and it succeeds
- **THEN** the run `loom-e2e#41` passes, and its page links the step's run

#### Scenario: A build that fails
- **WHEN** a build fails
- **THEN** its run fails, and its page says why

#### Scenario: Someone with Write starts a build
- **WHEN** someone with the role Write in loom, and no higher one, starts a build
- **THEN** the build is started

#### Scenario: Someone else tries
- **WHEN** someone without the role Write in loom starts a build
- **THEN** GitHub refuses, and there is no run

#### Scenario: Temporal can't be reached
- **WHEN** Temporal can't be reached or refuses the sign-in
- **THEN** the run fails, and its page holds Temporal's own message

### Requirement: The form starts any of the factory's flows
The form SHALL take the name of the flow to run on the issue, and SHALL start a build when it is left as it is. A flow
that is added to the code SHALL be started from the form by its name, with no change to a workflow file. The run
of another flow than a build SHALL have the flow's name before the repository and issue in its title.
What this spec says of a build's job SHALL hold for every flow's.

#### Scenario: Another flow is started
- **WHEN** the code holds a flow `check` beside the build, and it is started from the form for issue 41 in loom-e2e
- **THEN** that flow runs and no build, and the run `check loom-e2e#41` ends as the flow did, with its result on the run page

#### Scenario: A flow that loom doesn't have
- **WHEN** the form names a flow that isn't in the code
- **THEN** the run fails before anything is started in Temporal, and its page has the names of the flows there are

### Requirement: One build at a time per repository
Only one build or other flow SHALL be open for a repository at any time, not counting `discuss`. One started while another
is open SHALL wait for it, and SHALL not replace one that already waits. Such a flow SHALL hold its repository's lock in Temporal
from before it starts a sandbox run until its runs have ended. A flow that is refused the lock SHALL start no sandbox run
and end at once, and the job that started it SHALL start it again once the other flow has ended.

#### Scenario: Another issue's build is open
- **WHEN** a build of issue 42 in loom-e2e is started while the build of issue 41 there is open
- **THEN** the build of issue 42 starts once the build of issue 41 has ended

#### Scenario: Two builds are started at the same moment
- **WHEN** one job starts a build of issue 41 in loom-e2e and another job one of issue 42 there, at the same moment
- **THEN** both issues are built, one after the other, and each job ends as its own build did

#### Scenario: A build is started without the form
- **WHEN** a build of issue 42 in loom-e2e is started in Temporal itself while the build of issue 41 there is open
- **THEN** the build of issue 42 fails, says that another flow is open for loom-e2e, and starts no sandbox run, and the build of issue 41 goes on

#### Scenario: A cancelled build waits for its step's run
- **WHEN** the build of issue 41 in loom-e2e is cancelled while its step runs, and a build of issue 42 is started before that run has ended
- **THEN** no sandbox run is started for issue 42 until the run for issue 41 has ended

#### Scenario: A build is terminated
- **WHEN** the build of issue 41 in loom-e2e is terminated in Temporal, and a build of issue 42 is started right after
- **THEN** issue 42 is built

### Requirement: A build survives the job that runs it
When the job that runs a build is lost, the build SHALL stay open, and the next job for that repository
SHALL go on with it where it was, whichever issue or flow that job is for. Only a job for the flow `discuss`, and one that
fails before its flow because its Task isn't signed (spec signed-builds), SHALL leave it as it is.

#### Scenario: The job is run again
- **WHEN** the job is lost while the build's step runs, and is run again for the same issue
- **THEN** it goes on with the same build, and no second run of the step is started

#### Scenario: The next job is for another issue
- **WHEN** the job is lost while the build's step runs, and the next job is for another issue
- **THEN** that job first finishes the build that was left and then builds its own issue, and ends as its own build did

#### Scenario: The next job is for another flow
- **WHEN** the job is lost while the build's step runs, and the next job is for another flow on the same issue
- **THEN** that job first finishes the build that was left and then runs its own flow, and ends as its own flow did

#### Scenario: The build that was left held no lock yet
- **WHEN** the job is lost after it started a build of issue 41 and before that build held the lock, and the next job is for issue 42
- **THEN** that job first finishes the build of issue 41 and then builds issue 42, and ends as its own build did

#### Scenario: The next job is for a discussion
- **WHEN** the job is lost while the step of a build of issue 41 in loom runs, the next job there is for the flow `discuss`, and the one after it for a build of issue 42
- **THEN** the job for `discuss` runs its own flow and leaves the build of issue 41 open, and the last job finishes that build first and then builds issue 42

#### Scenario: The next job is for a Task that isn't signed
- **WHEN** the job is lost while the step of a build of dialekt#93 runs, the next job there is for a build of dialekt#94, which nobody has approved, and the one after it for a build of dialekt#95, which is approved
- **THEN** the job for dialekt#94 fails and leaves the build of dialekt#93 open, and the last job finishes that build first and then builds dialekt#95

### Requirement: A build has its change reviewed
When the step `implement` has opened a pull request in loom, loom-e2e or dialekt, the build SHALL start every step whose
definition has findings as its result at once, on the pushed commit, and SHALL end when all have ended. The run page SHALL link the pull
request, and each review's run with its number of `block` and `soon` findings. Other repositories' changes SHALL NOT be
reviewed. No finding, and no review that fails or takes over 30 minutes, SHALL fail the build or stop another review.

#### Scenario: A review with findings
- **WHEN** a build of issue 41 in loom-e2e has opened a pull request, and its review finds one `block` and two `soon`
- **THEN** one review was started, for that repository, issue and the commit that was pushed, and the build succeeds with links to the pull request and the review's run and the two numbers

#### Scenario: Two reviewers
- **WHEN** loom has the definitions `implement`, `review` and `review-two`, of which the last two have findings as their result, and a build has opened a pull request
- **THEN** both are started for that commit before either has ended, and the run page has a line for each, with its name, its run and its two numbers

#### Scenario: The second reviewer ends first
- **WHEN** a build runs `review` and `review-two`, and `review-two` ends first
- **THEN** the build ends only once `review` has ended too, and the run page has the line of `review` before that of `review-two`

#### Scenario: The flow for a commit
- **WHEN** loom has two such definitions, and the flow `review` is started for a commit in loom-e2e
- **THEN** both are started for that commit before either has ended, and the run page has a line for each once both have

#### Scenario: One of two reviews fails
- **WHEN** a build has two reviewers, and the first one's run fails while the second's goes on
- **THEN** the second's run goes on to its end, and the build succeeds with the second's line and a warning that names the first and says why it has no result

#### Scenario: The review fails
- **WHEN** the review's run fails, or GitHub refuses to start it
- **THEN** the build succeeds, and its page has a warning that says why there is no review

#### Scenario: The review takes too long
- **WHEN** the review's run hasn't ended after 30 minutes
- **THEN** that run is cancelled, and the build succeeds with a warning that says the review took too long

#### Scenario: Claude's limit stops two reviews
- **WHEN** Claude's limit stops both reviews of a build, and resets in an hour
- **THEN** each is started once more after the reset, for the same commit, and the build ends once both second runs have ended

#### Scenario: The pull request can't be read
- **WHEN** the build can't read which pull request the step opened
- **THEN** it starts no review, and succeeds with a warning that says why

#### Scenario: The build is cancelled during its review
- **WHEN** a build is cancelled while its reviews run
- **THEN** each review's run is cancelled, and the build ends as cancelled once all of them have ended

#### Scenario: A change to loom
- **WHEN** a build of issue 41 in loom has opened a pull request
- **THEN** one review was started, for the repository `loom`, that issue and the commit that was pushed

#### Scenario: Another repository
- **WHEN** a build of an issue in tackler or temple has opened a pull request
- **THEN** no review is started, and the build succeeds with a link to the pull request

### Requirement: Temporal's page says what a build does
In Temporal, a build SHALL be named after its repository and issue, both in the list of workflows and on its own page.
Another flow SHALL have the flow's name before that. The lock that a flow holds SHALL be named after the repository alone.
While a build runs, it SHALL say which steps run or wait for Claude's limit, with links to their runs and to the pull
request, once there is one. A bar in a flow's timeline SHALL have a name in plain words: no function's, and not the word "step".

#### Scenario: The list of workflows
- **WHEN** someone opens Temporal's list of workflows after a build of issue 41 in loom-e2e and a flow `review` for the same issue
- **THEN** it has `loom-e2e#41` and `review loom-e2e#41`, and for each of them a lock `loom-e2e` of the type "Lock the repository"

#### Scenario: A build that has ended
- **WHEN** someone opens a build of issue 41 in loom-e2e on Temporal's page
- **THEN** it is named `loom-e2e#41`, and its timeline has the bars "Lock the repository", "Start the GitHub run", "Implement", "Find the pull request", "Start the GitHub run", "Review" and "Count the review's findings"

#### Scenario: A build that runs its review
- **WHEN** someone opens a build on Temporal's page while its review runs
- **THEN** it says that the review runs, and links the review's run and the pull request

#### Scenario: A build with several reviews
- **WHEN** someone opens a build on Temporal's page after the first of its three reviews has ended, while the second runs and the third waits for Claude's limit
- **THEN** it names the second with a link to its run and the third with the time until which it waits, no longer names the first, and links the pull request

#### Scenario: A bar for anything else
- **WHEN** a build looks for a run after GitHub's answer was lost, or stops a run
- **THEN** its timeline has a bar "Look for the GitHub run" or "Stop the GitHub run", with the step's name and `loom-e2e#41`

### Requirement: A step's bar in Temporal shows how the step ended
In the timeline of a build on Temporal's page, the bar that starts a step's run SHALL link what the run works on. The bar
that lasts as long as the run SHALL have the step's name and a link to the run. When the step failed, that bar SHALL be
shown as failed, and SHALL hold the reason. Waiting for the run SHALL not be shown as retries.

#### Scenario: A step that runs
- **WHEN** someone opens a build of issue 41 in loom-e2e on Temporal's page while its step `implement` runs
- **THEN** the bar `Implement` has the text `loom-e2e#41` and a link to the step's run, and the bar "Start the GitHub run" before it links issue 41

#### Scenario: A step that takes a while
- **WHEN** the step's run ends after 10 minutes, and GitHub fails to answer once meanwhile
- **THEN** the build ends as the step did, its page shows no retries, and Temporal got no more than one heartbeat every 30 seconds

#### Scenario: A review that runs
- **WHEN** someone opens a build on Temporal's page while the review of its pull request 42 runs
- **THEN** the bar `Review` links the review's run, and the bar "Start the GitHub run" before it links pull request 42

#### Scenario: A step that failed
- **WHEN** the step `implement` failed in its job `finalize` with "the patch changes nothing", and someone opens the build on Temporal's page
- **THEN** the bar `Implement` is shown as failed, and holds that job, that message and a link to the step's run

### Requirement: A build waits for Claude's limit to reset
When the error of a step's failed job `act` says that Claude's limit is used up until a time that is at most 5 hours away, the
build SHALL wait until then, SHALL run that step again on the same inputs, and SHALL go on with the new run as with a first
one. It SHALL do so once for each step. While it waits, Temporal's page SHALL say for what and until when. Otherwise the
build SHALL take the step as failed.

#### Scenario: The limit resets in two hours
- **WHEN** the step `implement` fails at 05:00 UTC with "Claude's limit is used up until 2026-12-24T07:00:00Z." in its job's error
- **THEN** no run is started before 07:00, then a second run of `implement` for the same repository and issue is started, and the build ends as that one does

#### Scenario: The limit stops a review
- **WHEN** the limit stops the step `review` of a build and resets in an hour, and the second review succeeds
- **THEN** the build succeeds with a link to the second review, which was for the same commit, and `implement` ran once

#### Scenario: The limit stops the step twice
- **WHEN** the second run of the step is stopped by the limit too
- **THEN** the build takes the step as failed, with that run's reason and a link to it, and starts no third run

#### Scenario: A reset that is far off
- **WHEN** the step's error says that the limit is used up until a time 6 hours away, or gives no time
- **THEN** the build takes the step as failed at once, with that error as the reason, and starts no second run

#### Scenario: Another job's error has the words
- **WHEN** the step fails in its job `finalize`, whose error quotes the name of a file of the agent's that holds the sentence
- **THEN** the build takes the step as failed at once, and starts no second run

#### Scenario: A build that is cancelled while it waits
- **WHEN** a build is cancelled while it waits for the reset
- **THEN** it ends as cancelled, and starts no second run

#### Scenario: The job is lost while the build waits
- **WHEN** the job that runs the build is lost while the build waits, and is run again after the limit has reset
- **THEN** it goes on with the same build, which starts the second run once

### Requirement: A build workflow takes Tasks by the kind of code they change
Each build workflow's settings SHALL say which kinds of code it takes and in which sandbox it runs the steps `implement` and
`fix`. A Task SHALL be fixed, and unless a workflow was named also built, by the workflow that takes the kind that its issue
says under `## Code`. A Task that says none SHALL count as `go`. When no workflow takes the kind, no step SHALL be started.
Every other step but a review SHALL be started in no sandbox.

#### Scenario: A Task about Rust
- **WHEN** the workflow whose sandbox is `rust` takes the kind `rust`, and a build starts with no workflow named for a Task in loom-e2e whose issue has `rust` under `## Code`
- **THEN** the step `implement` is started in the sandbox `rust`, and so are the reviews of its pull request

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

### Requirement: Rust has a build workflow
Loom's settings SHALL hold a build workflow that takes the kind of code `rust` and runs its steps in the sandbox `rust`.

#### Scenario: A Task about Rust in loom's own settings
- **WHEN** a build starts with the settings on loom's `main`, for a Task whose issue has `rust` under `## Code`
- **THEN** the step `implement` is started in the sandbox `rust`

### Requirement: A build runs in the workflow that its starter names
Whoever starts the flow `build` or `task` SHALL be able to name one of the build workflows in loom's settings, for that flow
alone. Its step `implement`, and the reviews of what that pushes, SHALL then run in that workflow's sandbox, or in none when
the workflow has none, whatever the issue says. A name that isn't in the settings SHALL start no step. The name SHALL have no effect on any other step or flow,
and SHALL NOT be written into the issue.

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
- **WHEN** the flow `fix` is started with the workflow `rust` for the pull request of a Task whose issue has no `## Code`
- **THEN** the step `fix` is started in no sandbox, as it is when no workflow is named

### Requirement: A build that was left keeps its workflow
A flow `build` or `task` that a lost job left open SHALL go on with the workflow that it was started with, or with none named when it
had none, whatever the next job names. The next job SHALL take such a flow for its own only when it names the same workflow, or
when neither names one. Otherwise it SHALL finish that flow first and then run its own.

#### Scenario: The next job names another workflow
- **WHEN** a build with the workflow `rust` is left by a lost job before its step is started, and the next job is for a build of the same issue, which has no `## Code`, with the workflow `go` or with none named
- **THEN** the build that was left starts its step `implement` in the sandbox `rust`, and once it has ended the job runs a build of its own, whose step is started in no sandbox, and ends as that one did

#### Scenario: The job with a named workflow is run again
- **WHEN** the job is lost while the step of a build with the workflow `rust` runs, and is run again for the same issue and workflow
- **THEN** it goes on with the same build and ends as that one did, and no second run of the step is started

### Requirement: A review runs in the sandbox of the step that wrote the code
The reviews in the flows `build`, `task` and `fix` SHALL be started in the sandbox in which that flow ran the step that pushed the
commit, or in none when it ran in none. The reviews in the flow `review` SHALL be started in the sandbox of the build workflow that
takes the kind that the issue says under `## Code`. A reviewer's definition for a sandbox SHALL NOT count as a reviewer of its own.

#### Scenario: Reviews of a build in Rust
- **WHEN** loom has the reviewers `review` and `review-two`, each with a definition for the sandbox `rust` too, and a build with the workflow `rust` has opened a pull request for an issue without `## Code`
- **THEN** `review` and `review-two` are each started once in the sandbox `rust`, for the commit that was pushed, no other review is started, and the run page has one line for each, by those names

#### Scenario: Reviews of a fix in Rust
- **WHEN** the step `fix` ran in the sandbox `rust` and has pushed a commit
- **THEN** each reviewer is started once in the sandbox `rust` for that commit

#### Scenario: Reviews of a build in Go
- **WHEN** a build with the workflow `go`, which has no sandbox, has opened a pull request for an issue that has `rust` under `## Code`
- **THEN** each reviewer is started once, in no sandbox

#### Scenario: Reviews of one commit
- **WHEN** the flow `review` is started for a commit and an issue that has `rust` under `## Code`
- **THEN** each reviewer is started once in the sandbox `rust` for that commit

#### Scenario: Loom's own reviewers
- **WHEN** a build reads from the definitions on loom's `main` which steps review
- **THEN** it finds `review`, `review-general` and `review-with-history`, each once, and no other
