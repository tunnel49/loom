# step-artifacts Specification

## Purpose

Says how a step's jobs hand their files on, and keeps those files away from third parties in a
public repository.

## Requirements

### Requirement: Every artifact is encrypted
Every artifact a step uploads SHALL be encrypted with a key no one outside the pipeline's
trusted jobs can use; no key SHALL be stored in GitHub.

#### Scenario: Downloading a run's artifacts
- **WHEN** anyone signed in to GitHub downloads a step's artifacts
- **THEN** none of them is plaintext

### Requirement: The prepare job hands on the step's commit
The prepare job SHALL upload the files of the commit the step works on and the step's definition
from loom's `main`, and SHALL give the SHA-256 of the packed files as a job output. When it can't
encrypt them it SHALL upload nothing.

#### Scenario: A step's commit
- **WHEN** the prepare job runs for a step and a commit
- **THEN** a job that may use the key gets from its artifact that commit's files, whose SHA-256 is the job's output, and the step's definition

#### Scenario: Cloud KMS refuses
- **WHEN** Cloud KMS refuses to encrypt for the prepare job
- **THEN** the job fails, its log holds Cloud KMS's own message, and nothing is uploaded
