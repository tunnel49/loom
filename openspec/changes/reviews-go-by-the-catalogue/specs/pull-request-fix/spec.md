## MODIFIED Requirements

### Requirement: A fixed pull request is reviewed
When the step `fix` has pushed a commit in a repository whose catalogue allows reviews (spec change-build), the flow SHALL have that commit reviewed as a build has
the commit of its step `implement` reviewed: by the same reviewers and those that run only after a fix, all at once, with the
same limits and lines on the run page. Other repositories' fixes SHALL NOT be reviewed. No finding, and no review that fails, takes too long or
isn't started, SHALL make the flow fail or stop another review.

#### Scenario: A fix is reviewed
- **WHEN** the step `fix` has worked on the commit `c0ff33` of pull request 8 in loom-e2e and pushed the commit `beef42`, loom has two reviewers, and the first finds one `block`
- **THEN** both reviewers were started for issue 7 and the commit `beef42` before either had ended, and the flow succeeds with links to the pull request, the fix's run and each review's run with its number of `block` and `soon` findings

#### Scenario: A review of the fix fails
- **WHEN** the first of two reviews of the pushed commit fails
- **THEN** the second's run goes on to its end, and the flow succeeds with a warning that names the first and says why it has no result

#### Scenario: The pushed commit can't be read
- **WHEN** the step `fix` has succeeded, and the flow can't read which commit it pushed
- **THEN** no review is started, and the flow succeeds with a warning that says why

#### Scenario: Nothing was fixed
- **WHEN** the step `fix` fails
- **THEN** no review is started

#### Scenario: A fix in another repository
- **WHEN** the step `fix` has pushed a commit in tackler or temple, whose catalogue doesn't have the label `tunnel49.net/factory-review: allowed`
- **THEN** no review is started, and the flow succeeds with links to the pull request and the fix's run and the reason why the commit isn't reviewed

#### Scenario: The flow is cancelled during a review
- **WHEN** the flow is cancelled while a review of the fix runs
- **THEN** the review's run is cancelled, and the flow ends as cancelled once it has ended

#### Scenario: The job is lost during a review
- **WHEN** the job is lost while a review of the fix runs, and is run again for the same Task
- **THEN** it goes on with the same flow, and neither the fix nor that review is started a second time
