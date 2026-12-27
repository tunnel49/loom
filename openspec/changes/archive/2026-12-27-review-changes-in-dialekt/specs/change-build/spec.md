## MODIFIED Requirements

### Requirement: A build has its change reviewed
When the step `implement` has opened a pull request in loom, loom-e2e or dialekt, the build SHALL run every step whose definition has
findings as its result, one at a time, on the commit that was pushed. The run page SHALL link the pull request, and each
review's run with its number of `block` and `soon` findings. Other repositories' changes SHALL NOT be reviewed. No finding, and
no review that fails or takes over 30 minutes, SHALL change how the build ends or stop another review.

#### Scenario: A review with findings
- **WHEN** a build of issue 41 in loom-e2e has opened a pull request, and its review finds one `block` and two `soon`
- **THEN** one review was started, for that repository, issue and the commit that was pushed, and the build succeeds with links to the pull request and the review's run and the two numbers

#### Scenario: Two reviewers
- **WHEN** loom has the definitions `implement`, `review` and `review-two`, of which the last two have findings as their result, and a build has opened a pull request
- **THEN** `review` and then `review-two` are started for that commit, and the run page has a line for each, with its name, its run and its two numbers

#### Scenario: The flow for a commit
- **WHEN** loom has two such definitions, and the flow `review` is started for a commit in loom-e2e
- **THEN** both are started for that commit, and the run page has a line for each

#### Scenario: One of two reviews fails
- **WHEN** a build has two reviewers, and the first one's run fails
- **THEN** the second is run all the same, and the build succeeds with the second's line and a warning that names the first and says why it has no result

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
