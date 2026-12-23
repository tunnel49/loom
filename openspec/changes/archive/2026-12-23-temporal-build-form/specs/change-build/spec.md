## ADDED Requirements

### Requirement: An operator starts a build with a form
Loom SHALL have a form that starts a build of an issue in a repository. Only an operator SHALL be able
to start one. Its run SHALL be titled by the repository and issue, SHALL last until the build has
ended, and SHALL end as the build did, with the build's result on the run page.

#### Scenario: A build that succeeds
- **WHEN** an operator starts a build of issue 41 in loom-e2e and it succeeds
- **THEN** the run `loom-e2e#41` passes, and its page links the step's run

#### Scenario: A build that fails
- **WHEN** a build fails
- **THEN** its run fails, and its page says why

#### Scenario: Someone else tries
- **WHEN** someone who isn't an operator starts a build
- **THEN** the run fails before Temporal is reached

#### Scenario: Temporal can't be reached
- **WHEN** Temporal can't be reached or refuses the sign-in
- **THEN** the run fails, and its page holds Temporal's own message

### Requirement: One build at a time per repository
Only one build SHALL be open for a repository at any time. A build that is started while another is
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
