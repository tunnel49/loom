## MODIFIED Requirements

### Requirement: One build at a time per repository
Only one build or other flow SHALL be open for a repository at any time. One that is started while another is
open SHALL wait for it, and SHALL not replace one that already waits. A flow SHALL hold its repository's lock in Temporal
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
SHALL go on with it where it was, whichever issue or flow that job is for.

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

#### Scenario: The build that was left has the old name
- **WHEN** a build of issue 41 in loom-e2e that is named `loom-e2e` was left while its step runs, and the next job is for issue 42
- **THEN** that job first finishes the build of issue 41, with no second run of its step, and then builds issue 42

### Requirement: Temporal's page says what a build does
In Temporal, a build SHALL be named after its repository and issue, both in the list of workflows and on its own page.
Another flow SHALL have the flow's name before that. The lock that a flow holds SHALL be named after the repository alone.
Each thing a build does SHALL be labelled with what that is in words.
While it runs, it SHALL say which step it is at, with links to that step's run and to the pull request once there is one.
The name of a bar in the timeline of a build, or of another flow, SHALL be in plain words: no function's name, and not
the word "step".

#### Scenario: The list of workflows
- **WHEN** someone opens Temporal's list of workflows after a build of issue 41 in loom-e2e and a flow `review` for the same issue
- **THEN** it has `loom-e2e#41` and `review loom-e2e#41`, and for each of them a lock `loom-e2e` of the type "Lock the repository"

#### Scenario: A build that has ended
- **WHEN** someone opens a build of issue 41 in loom-e2e on Temporal's page
- **THEN** it is named `loom-e2e#41`, and its timeline has the bars "Lock the repository", "Start the GitHub run", "Implement", "Find the pull request", "Start the GitHub run", "Review" and "Count the review's findings"

#### Scenario: A build that runs its review
- **WHEN** someone opens a build on Temporal's page while its review runs
- **THEN** it says that the review runs, and links the review's run and the pull request

#### Scenario: A bar for anything else
- **WHEN** a build looks for a run after GitHub's answer was lost, or stops a run
- **THEN** its timeline has a bar "Look for the GitHub run" or "Stop the GitHub run", with the step's name and `loom-e2e#41`
