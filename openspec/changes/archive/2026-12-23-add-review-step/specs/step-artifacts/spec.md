## MODIFIED Requirements

### Requirement: Every artifact is encrypted
Every artifact a step uploads SHALL be encrypted with a key no one outside the pipeline's
trusted jobs can use; no key SHALL be stored in GitHub. There are two exceptions. The artifact
that names the run's pull request and commit SHALL hold nothing that isn't public on that pull request. The one that
counts a review's findings SHALL hold nothing of what they say.

#### Scenario: Downloading a run's artifacts
- **WHEN** anyone signed in to GitHub downloads a step's artifacts
- **THEN** none of them is plaintext but `pull-request`, which says only what is public on the pull request, and `review`, which only counts findings

### Requirement: The act job hands back the step's patch
When the command of a step whose result is a patch has succeeded, the act job SHALL upload the changes it made to its
workspace as a patch, encrypted, and nothing else of the workspace. When it can't encrypt the
patch it SHALL upload nothing.

#### Scenario: The step's changes
- **WHEN** the step's command has changed a writable file and stopped
- **THEN** a job that may use the key gets from the act job's artifact a patch with that change, and the artifact isn't plaintext

#### Scenario: Cloud KMS refuses to encrypt the patch
- **WHEN** Cloud KMS refuses to encrypt for the act job
- **THEN** the job fails, its log holds Cloud KMS's own message, and nothing is uploaded
