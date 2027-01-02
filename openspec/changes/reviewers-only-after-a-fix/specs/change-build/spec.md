## MODIFIED Requirements

### Requirement: A build has its change reviewed
When the step `implement` has opened a pull request in loom, loom-e2e or dialekt, the build SHALL start every step whose
result is findings, but none that runs only after a fix, at once on the pushed commit, and SHALL end when all have ended. The run
page SHALL link the pull request and each review's run, with its number of `block` and `soon` findings. Other repositories' changes
SHALL NOT be reviewed. No finding, and no review that fails or takes over 30 minutes, SHALL fail it or stop another.

#### Scenario: A review with findings
- **WHEN** a build of issue 41 in loom-e2e has opened a pull request, and its review finds one `block` and two `soon`
- **THEN** one review was started, for that repository, issue and the commit that was pushed, and the build succeeds with links to the pull request and the review's run and the two numbers

#### Scenario: Two reviewers
- **WHEN** loom has the definitions `implement`, `review` and `review-two`, of which the last two have findings as their result, and a build has opened a pull request
- **THEN** both are started for that commit before either has ended, and the run page has a line for each, with its name, its run and its two numbers

#### Scenario: The second reviewer ends first
- **WHEN** a build runs `review` and `review-two`, and `review-two` ends first
- **THEN** the build ends only once `review` has ended too, and the run page has the line of `review` before that of `review-two`

#### Scenario: The flow for a commit
- **WHEN** loom has two such definitions, and the flow `review` is started for a commit in loom-e2e
- **THEN** both are started for that commit before either has ended, and the run page has a line for each once both have

#### Scenario: A reviewer that runs only after a fix
- **WHEN** loom has the reviewers `review` and `review-the-fix`, of which the second has `after-fix` with rounds left, and a build has opened a pull request
- **THEN** only `review` is started, the run page says nothing of `review-the-fix`, and no round is counted

#### Scenario: The flow for a commit leaves it out
- **WHEN** loom has those two reviewers, and the flow `review` is started for a commit, also for one that the step `fix` pushed
- **THEN** only `review` is started, the run page says nothing of `review-the-fix`, and no round is counted

#### Scenario: One of two reviews fails
- **WHEN** a build has two reviewers, and the first one's run fails while the second's goes on
- **THEN** the second's run goes on to its end, and the build succeeds with the second's line and a warning that names the first and says why it has no result

#### Scenario: The review fails
- **WHEN** the review's run fails, or GitHub refuses to start it
- **THEN** the build succeeds, and its page has a warning that says why there is no review

#### Scenario: The review takes too long
- **WHEN** the review's run hasn't ended after 30 minutes
- **THEN** that run is cancelled, and the build succeeds with a warning that says the review took too long

#### Scenario: Claude's limit stops two reviews
- **WHEN** Claude's limit stops both reviews of a build, and resets in an hour
- **THEN** each is started once more after the reset, for the same commit, and the build ends once both second runs have ended

#### Scenario: The pull request can't be read
- **WHEN** the build can't read which pull request the step opened
- **THEN** it starts no review, and succeeds with a warning that says why

#### Scenario: The build is cancelled during its review
- **WHEN** a build is cancelled while its reviews run
- **THEN** each review's run is cancelled, and the build ends as cancelled once all of them have ended

#### Scenario: A change to loom
- **WHEN** a build of issue 41 in loom has opened a pull request
- **THEN** one review was started, for the repository `loom`, that issue and the commit that was pushed

#### Scenario: Another repository
- **WHEN** a build of an issue in tackler or temple has opened a pull request
- **THEN** no review is started, and the build succeeds with a link to the pull request
