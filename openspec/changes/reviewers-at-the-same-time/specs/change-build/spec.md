## MODIFIED Requirements

### Requirement: A build has its change reviewed
When the step `implement` has opened a pull request in loom, loom-e2e or dialekt, the build SHALL start every step whose
definition has findings as its result at once, on the pushed commit, and SHALL end when all have ended. The run page SHALL link the pull
request, and each review's run with its number of `block` and `soon` findings. Other repositories' changes SHALL NOT be
reviewed. No finding, and no review that fails or takes over 30 minutes, SHALL fail the build or stop another review.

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

### Requirement: Temporal's page says what a build does
In Temporal, a build SHALL be named after its repository and issue, both in the list of workflows and on its own page.
Another flow SHALL have the flow's name before that. The lock that a flow holds SHALL be named after the repository alone.
While a build runs, it SHALL say which steps run or wait for Claude's limit, with links to their runs and to the pull
request, once there is one. A bar in a flow's timeline SHALL have a name in plain words: no function's, and not the word "step".

#### Scenario: The list of workflows
- **WHEN** someone opens Temporal's list of workflows after a build of issue 41 in loom-e2e and a flow `review` for the same issue
- **THEN** it has `loom-e2e#41` and `review loom-e2e#41`, and for each of them a lock `loom-e2e` of the type "Lock the repository"

#### Scenario: A build that has ended
- **WHEN** someone opens a build of issue 41 in loom-e2e on Temporal's page
- **THEN** it is named `loom-e2e#41`, and its timeline has the bars "Lock the repository", "Start the GitHub run", "Implement", "Find the pull request", "Start the GitHub run", "Review" and "Count the review's findings"

#### Scenario: A build that runs its review
- **WHEN** someone opens a build on Temporal's page while its review runs
- **THEN** it says that the review runs, and links the review's run and the pull request

#### Scenario: A build with several reviews
- **WHEN** someone opens a build on Temporal's page after the first of its three reviews has ended, while the second runs and the third waits for Claude's limit
- **THEN** it names the second with a link to its run and the third with the time until which it waits, no longer names the first, and links the pull request

#### Scenario: A bar for anything else
- **WHEN** a build looks for a run after GitHub's answer was lost, or stops a run
- **THEN** its timeline has a bar "Look for the GitHub run" or "Stop the GitHub run", with the step's name and `loom-e2e#41`
