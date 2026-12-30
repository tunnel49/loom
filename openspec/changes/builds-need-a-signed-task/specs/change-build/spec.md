## MODIFIED Requirements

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
