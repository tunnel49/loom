## MODIFIED Requirements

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

### Requirement: Temporal's page says what a build does
In Temporal, a build SHALL be labelled with its repository and issue, and each thing it does with what that is in words.
While it runs, it SHALL say which step it is at, with links to that step's run and to the pull request once there is one.
The name of a bar in the timeline of a build, or of another flow, SHALL be in plain words: no function's name, and not
the word "step".

#### Scenario: A build that has ended
- **WHEN** someone opens a build of issue 41 in loom-e2e on Temporal's page
- **THEN** it is labelled `loom-e2e#41`, and its timeline has the bars "Start the GitHub run", "Implement", "Find the pull request", "Start the GitHub run", "Review" and "Count the review's findings"

#### Scenario: A build that runs its review
- **WHEN** someone opens a build on Temporal's page while its review runs
- **THEN** it says that the review runs, and links the review's run and the pull request

#### Scenario: A bar for anything else
- **WHEN** a build looks for a run after GitHub's answer was lost, or stops a run
- **THEN** its timeline has a bar "Look for the GitHub run" or "Stop the GitHub run", with the step's name and `loom-e2e#41`

## ADDED Requirements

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
