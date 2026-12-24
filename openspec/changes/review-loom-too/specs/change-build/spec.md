## MODIFIED Requirements

### Requirement: A build has its change reviewed
When the step `implement` has opened a pull request in a repository whose changes are reviewed, the build SHALL run the
step `review` once, on the commit that step pushed. The run page SHALL link the pull request and the review's run, and
say how many `block` and `soon` findings there are. Only the changes of loom and loom-e2e SHALL be reviewed. What the review finds,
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

#### Scenario: A change to loom
- **WHEN** a build of issue 41 in loom has opened a pull request
- **THEN** one review was started, for the repository `loom`, that issue and the commit that was pushed

#### Scenario: Another repository
- **WHEN** a build of an issue in tackler or temple has opened a pull request
- **THEN** no review is started, and the build succeeds with a link to the pull request
