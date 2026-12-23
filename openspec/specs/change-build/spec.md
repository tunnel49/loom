# change-build Specification

## Purpose

Says how the factory builds one change on Temporal: which steps it runs, and what happens when
something is lost or takes too long.

## Requirements

### Requirement: A build runs the step on its issue
A build SHALL run the step `implement` in the sandbox on its repository and issue, and SHALL end as
the step did, with a link to the step's run. When GitHub refuses to start the step, the build SHALL
fail with GitHub's own message.

#### Scenario: The step succeeds
- **WHEN** a build of issue 41 in loom-e2e runs and its step succeeds
- **THEN** one sandbox run was started, for the step `implement`, the repository `loom-e2e` and the issue 41, and the build succeeds with a link to that run

#### Scenario: The step doesn't succeed
- **WHEN** the step's run ends as failed, or is cancelled in GitHub
- **THEN** the build fails, and says how the run ended with a link to it

#### Scenario: GitHub refuses to start the step
- **WHEN** GitHub refuses the request that starts the step
- **THEN** the build fails with GitHub's own message, and starts nothing

### Requirement: A build starts its step at most once
A build SHALL never start its step's run a second time. When it can't tell whether GitHub started the
run, it SHALL look for that run and go on with it, and SHALL fail when the run doesn't show up.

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
- **THEN** the build says that the step took too long, or ends as cancelled, and nothing of GitHub's answer
