## MODIFIED Requirements

### Requirement: The act job hands back the step's patch
When the step's command has succeeded, the act job SHALL upload the changes it made to its
workspace as a patch, and the agent's report, the last thing it said, if it left one. Both SHALL be encrypted, and
nothing else of the workspace or the agent's output SHALL be uploaded. When it can't encrypt them it SHALL
upload nothing.

#### Scenario: The step's changes
- **WHEN** the step's command has changed a writable file and stopped
- **THEN** a job that may use the key gets from the act job's artifact a patch with that change, and the artifact isn't plaintext

#### Scenario: Cloud KMS refuses to encrypt the patch
- **WHEN** Cloud KMS refuses to encrypt for the act job
- **THEN** the job fails, its log holds Cloud KMS's own message, and nothing is uploaded

#### Scenario: The agent's report is handed on
- **WHEN** the agent has changed a file and ended with a report
- **THEN** a job that may use the key gets the patch and the report, word for word, from the act job's artifact, and neither is plaintext there
