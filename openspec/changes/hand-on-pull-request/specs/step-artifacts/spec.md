## MODIFIED Requirements

### Requirement: Every artifact is encrypted
Every artifact a step uploads SHALL be encrypted with a key no one outside the pipeline's
trusted jobs can use; no key SHALL be stored in GitHub. The one exception is the artifact that names the
run's pull request and commit: it SHALL hold nothing that isn't public on that pull request.

#### Scenario: Downloading a run's artifacts
- **WHEN** anyone signed in to GitHub downloads a step's artifacts
- **THEN** none of them is plaintext but `pull-request`, which holds a repository, a number and a commit ID alone
