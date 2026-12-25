## ADDED Requirements

### Requirement: A long run's result isn't lost
The act job SHALL hand on what a step made however long its agent worked, also when the job's sign-in to Google Cloud has
run out by then. When Cloud KMS refuses to encrypt for the job, the job SHALL fail before the agent starts.

#### Scenario: The sign-in runs out while the agent works
- **WHEN** Cloud KMS works until the agent starts and answers `401` to every call after that, and the agent changes a file and ends with a report
- **THEN** the job succeeds, and a job that may use the key gets the patch and the report, word for word, from the act job's artifact

#### Scenario: The sign-in runs out during a review
- **WHEN** Cloud KMS works until the agent starts and answers `401` to every call after that, and the step's result is findings
- **THEN** the job succeeds, and a job that may use the key gets the findings from the act job's artifact

#### Scenario: Cloud KMS refuses before the agent starts
- **WHEN** Cloud KMS decrypts for the act job and refuses to encrypt for it
- **THEN** the job fails, its log holds Cloud KMS's own message, no agent was started, and nothing is uploaded
