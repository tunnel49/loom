## ADDED Requirements

### Requirement: A repository's own catalogue says that its changes are reviewed
A repository's changes SHALL be reviewed only when the file `catalog-info.yaml`, in the root of its `main` on GitHub, holds a `Location` with
exactly the repository's name and the label `tunnel49.net/factory-review` with the value `allowed`. The flows `build`, `task`, `fix` and `review`
SHALL read the file when a review is due, and never from the commit or the pull request under review.

#### Scenario: The label allows it
- **WHEN** weave's catalogue has the label with `allowed`, and a build or a fix has pushed a commit there, or the flow `review` is started for one
- **THEN** the same reviewers are started for that commit as for one in loom-e2e

#### Scenario: There is no label that counts
- **WHEN** the catalogue has no labels, only others, or this one with the value `Allowed`, `true`, `no` or empty, and a build there has opened a pull request
- **THEN** no review is started

#### Scenario: The catalogue of another repository
- **WHEN** the catalogue has the label with `allowed`, but is a `Location` named `loom-e2e` in the repository `new`, or a `Component`, and a build there has opened a pull request
- **THEN** no review is started

#### Scenario: The commit has another catalogue than main
- **WHEN** the flow `review` is started for a commit whose catalogue has the label with `allowed`, while the one on `main` lacks it
- **THEN** no review is started, and where only the one on `main` has the label, the reviewers are started

#### Scenario: The label changes while the step runs
- **WHEN** the label comes onto `main` while the step `implement` of a build runs, and the step then opens a pull request
- **THEN** the pull request is reviewed, and where the label was taken off `main` meanwhile, it isn't

### Requirement: The run says why nothing is reviewed
When a repository's changes aren't reviewed, the run's page SHALL say which of these is the reason: the catalogue is missing, it can't be read, or it
has no label that counts. The flows `build`, `task` and `fix` SHALL succeed all the same and say it in a notice, or in a warning when the
catalogue can't be read. The flow `review` SHALL fail with it. When GitHub doesn't give the catalogue, the flow SHALL ask again for up to 2
minutes, unless GitHub answers that there is none.

#### Scenario: Each reason in a build or a fix
- **WHEN** a build or a fix has pushed a commit, and one of these reasons holds
- **THEN** no review is started, the flow succeeds, and its page has that reason and no other, and the link to the pull request

#### Scenario: Each reason in the flow for a commit
- **WHEN** the flow `review` is started for a commit, and one of these reasons holds
- **THEN** no sandbox run is started, and the flow fails with that reason and no other

#### Scenario: GitHub gives the catalogue late
- **WHEN** GitHub fails to answer the first time that a build in loom-e2e asks for the catalogue, and then gives it, with the label
- **THEN** the pull request is reviewed, and the page has no warning

#### Scenario: The catalogue can't be read
- **WHEN** GitHub refuses to give the catalogue or doesn't answer for 2 minutes, or the file isn't valid YAML, and a build has opened a pull request
- **THEN** no review is started, and the build succeeds with a warning that says that the catalogue couldn't be read and what went wrong

## MODIFIED Requirements

### Requirement: A build has its change reviewed
When the step `implement` has opened a pull request in a repository whose catalogue allows reviews, the build SHALL start every step whose
definition has findings as its result, but none that runs only after a fix, at once on the pushed commit, and SHALL end when all have ended. The run page SHALL link the pull
request, and each review's run with its number of `block` and `soon` findings.
No finding, and no review that fails or takes over 30 minutes, SHALL fail the build or stop another review.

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
- **WHEN** a build of issue 41 in loom, whose catalogue has the label `tunnel49.net/factory-review: allowed`, has opened a pull request
- **THEN** one review was started, for the repository `loom`, that issue and the commit that was pushed

#### Scenario: Another repository
- **WHEN** a build of an issue in tackler or temple, whose catalogue doesn't have that label, has opened a pull request
- **THEN** no review is started, and the build succeeds with a link to the pull request and the reason why it isn't reviewed
