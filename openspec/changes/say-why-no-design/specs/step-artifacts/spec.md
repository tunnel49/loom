## MODIFIED Requirements

### Requirement: Every artifact is encrypted
Every artifact a step uploads SHALL be encrypted with a key no one outside the pipeline's trusted jobs can use; no key SHALL
be stored in GitHub. There are four exceptions, which SHALL hold nothing more than this: the run's pull request and commit, as
they are public there; how many findings a review has, and nothing of what they say; a checked answer, meant for a public
comment, and a comment's address; and an agent's reason for writing no change, meant for a public comment.

#### Scenario: Downloading a run's artifacts
- **WHEN** anyone signed in to GitHub downloads a step's artifacts
- **THEN** none of them is plaintext but `pull-request`, which says only what is public on the pull request, `review`, which only counts findings, `answer`, which holds the checked answer and the address of a public comment, and `no-change`, which holds the reason why the step `propose` wrote nothing
