## MODIFIED Requirements

### Requirement: Without a review the flow fails
The flow SHALL fail and say why when the review isn't started, fails, takes longer than 30 minutes, or its result can't be
read. It SHALL NOT start a review of a repository whose changes a build doesn't have reviewed, or when no commit is given.

#### Scenario: The review fails
- **WHEN** the review's run ends as failed
- **THEN** the flow fails with a link to that run

#### Scenario: The review takes too long
- **WHEN** the review's run hasn't ended after 30 minutes
- **THEN** that run is cancelled, and the flow fails and says that it took too long

#### Scenario: What it found can't be read
- **WHEN** the review succeeds, and the flow can't read what it found
- **THEN** the flow fails, says so and links the review's run

#### Scenario: No commit
- **WHEN** the flow `review` is started without a commit
- **THEN** it fails, says that it needs one, and no sandbox run is started

#### Scenario: A repository whose changes aren't reviewed
- **WHEN** the flow `review` is started for a commit in tackler, whose catalogue doesn't have the label `tunnel49.net/factory-review: allowed`
- **THEN** it fails, says that tackler's changes aren't reviewed and why, and no sandbox run is started
