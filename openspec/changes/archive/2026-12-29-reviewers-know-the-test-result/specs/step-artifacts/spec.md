## MODIFIED Requirements

### Requirement: The act job hands back the step's patch
When the command of a step whose result is a patch has succeeded, the act job SHALL upload its workspace's changes as a
patch, and the agent's report if any; from `implement` also the last result of the tests that ran by themselves, from `fix` the answers
to the reviewers' threads, and from `propose` and `record` the pull request's title, What and Why. All SHALL be encrypted, and nothing
else of the workspace or the agent's output uploaded. When it can't encrypt them it SHALL upload nothing.

#### Scenario: The step's changes
- **WHEN** the step's command has changed a writable file and stopped
- **THEN** a job that may use the key gets from the act job's artifact a patch with that change, and the artifact isn't plaintext

#### Scenario: Cloud KMS refuses to encrypt the patch
- **WHEN** Cloud KMS refuses to encrypt for the act job
- **THEN** the job fails, its log holds Cloud KMS's own message, and nothing is uploaded

#### Scenario: The agent's report is handed on
- **WHEN** the agent has changed a file and ended with a report
- **THEN** a job that may use the key gets the patch and the report, word for word, from the act job's artifact, and neither is plaintext there

#### Scenario: A fix's answers are handed on
- **WHEN** the agent of the step `fix` has changed a file and handed back a report and answers to two threads
- **THEN** a job that may use the key gets the patch, the report and both answers from the act job's artifact, and none is plaintext there

#### Scenario: The texts for a pull request are handed on
- **WHEN** the agent of the step `propose` or `record` has changed a file and handed back a report, a title, a What and a Why
- **THEN** a job that may use the key gets the patch, the report and the three texts, word for word, from the act job's artifact, and none is plaintext there

#### Scenario: The tests' result is handed on
- **WHEN** the agent of the step `implement` has changed a file, and the tests that then ran by themselves had a result
- **THEN** a job that may use the key gets the patch and that result from the act job's artifact, and neither is plaintext there
