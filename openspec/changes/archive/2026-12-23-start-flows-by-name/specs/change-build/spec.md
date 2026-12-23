## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: One build at a time per repository
Only one build or other flow SHALL be open for a repository at any time. One that is started while another is
open SHALL wait for it, and SHALL not replace one that already waits.

#### Scenario: Another issue's build is open
- **WHEN** a build of issue 42 in loom-e2e is started while the build of issue 41 there is open
- **THEN** the build of issue 42 starts once the build of issue 41 has ended

### Requirement: A build survives the job that runs it
When the job that runs a build is lost, the build SHALL stay open, and the next job for that repository
SHALL go on with it where it was.

#### Scenario: The job is run again
- **WHEN** the job is lost while the build's step runs, and is run again for the same issue
- **THEN** it goes on with the same build, and no second run of the step is started

#### Scenario: The next job is for another issue
- **WHEN** the job is lost while the build's step runs, and the next job is for another issue
- **THEN** that job first finishes the build that was left and then builds its own issue, and ends as its own build did

#### Scenario: The next job is for another flow
- **WHEN** the job is lost while the build's step runs, and the next job is for another flow on the same issue
- **THEN** that job first finishes the build that was left and then runs its own flow, and ends as its own flow did
