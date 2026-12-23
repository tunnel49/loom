## ADDED Requirements

### Requirement: A build has its change reviewed
When the step `implement` has opened a pull request in a repository whose changes are reviewed, the build SHALL run the
step `review` once, on the commit that step pushed. The run page SHALL link the pull request and the review's run, and
say how many `block` and `soon` findings there are. Only loom-e2e's changes SHALL be reviewed. What the review finds,
and a review that fails or takes longer than 30 minutes, SHALL NOT change how the build ends.

#### Scenario: A review with findings
- **WHEN** a build of issue 41 in loom-e2e has opened a pull request, and its review finds one `block` and two `soon`
- **THEN** one review was started, for that repository, issue and the commit that was pushed, and the build succeeds with links to the pull request and the review's run and the two numbers

#### Scenario: The review fails
- **WHEN** the review's run fails, or GitHub refuses to start it
- **THEN** the build succeeds, and its page has a warning that says why there is no review

#### Scenario: The review takes too long
- **WHEN** the review's run hasn't ended after 30 minutes
- **THEN** that run is cancelled, and the build succeeds with a warning that says the review took too long

#### Scenario: The pull request can't be read
- **WHEN** the build can't read which pull request the step opened
- **THEN** it starts no review, and succeeds with a warning that says why

#### Scenario: The build is cancelled during its review
- **WHEN** a build is cancelled while its review runs
- **THEN** the review's run is cancelled, and the build ends as cancelled once it has ended

#### Scenario: Another repository
- **WHEN** a build of an issue in a repository other than loom-e2e has opened a pull request
- **THEN** no review is started, and the build succeeds with a link to the pull request

### Requirement: Temporal's page says what a build does
In Temporal, a build SHALL be labelled with its repository and issue, and each thing it does with what that is in words.
While it runs, it SHALL say which step it is at, with links to that step's run and to the pull request once there is one.

#### Scenario: A build that has ended
- **WHEN** someone opens a build of issue 41 in loom-e2e on Temporal's page
- **THEN** it is labelled `loom-e2e#41`, and its timeline names the implement step, the pull request and the review

#### Scenario: A build that runs its review
- **WHEN** someone opens a build on Temporal's page while its review runs
- **THEN** it says that the review runs, and links the review's run and the pull request
