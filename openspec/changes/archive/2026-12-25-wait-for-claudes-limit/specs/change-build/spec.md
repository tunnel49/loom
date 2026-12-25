## MODIFIED Requirements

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

## ADDED Requirements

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
