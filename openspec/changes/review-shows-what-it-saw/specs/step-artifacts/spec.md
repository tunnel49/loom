## MODIFIED Requirements

### Requirement: Every artifact is encrypted
Every artifact a step uploads SHALL be encrypted with a key no one outside the pipeline's
trusted jobs can use; no key SHALL be stored in GitHub. There are two exceptions. The artifact
that names the run's pull request and commit SHALL hold nothing that isn't public on that pull request. The one that
counts a review's findings SHALL hold nothing of what they say.

#### Scenario: Downloading a run's artifacts
- **WHEN** anyone signed in to GitHub downloads a step's artifacts
- **THEN** none of them is plaintext but `pull-request`, which says only what is public on the pull request, and `review`, which counts findings and names files of the public commit
