## MODIFIED Requirements

### Requirement: The prepare job hands on the step's commit
The prepare job SHALL upload the files of the commit the step works on, the step's definition
from loom's `main` and the issue the step works on, if any, and SHALL give the SHA-256 of the packed
files as a job output. The commit SHALL be one of the repository the step is started for, the latest
on its `main` unless another is named. When it can't encrypt them it SHALL upload nothing.

#### Scenario: A step's commit
- **WHEN** the prepare job runs for a step and a commit
- **THEN** a job that may use the key gets from its artifact that commit's files, whose SHA-256 is the job's output, and the step's definition

#### Scenario: A step in another repo
- **WHEN** a step is started by hand for another repository than loom, with no commit named
- **THEN** the files handed on are those of the latest commit on that repository's `main`, and the step's definition is still the one on loom's `main`

#### Scenario: Cloud KMS refuses
- **WHEN** Cloud KMS refuses to encrypt for the prepare job
- **THEN** the job fails, its log holds Cloud KMS's own message, and nothing is uploaded
