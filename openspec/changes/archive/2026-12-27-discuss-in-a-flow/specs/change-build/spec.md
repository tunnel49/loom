## MODIFIED Requirements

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
SHALL go on with it where it was, whichever issue or flow that job is for. Only a job for the flow `discuss` SHALL leave
it as it is.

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
