## ADDED Requirements

### Requirement: The act job opens the workspace prepare packed
The act job SHALL unpack the files of the commit that the prepare job of the same run packed, and
SHALL unpack nothing when it can't decrypt them or when their SHA-256 isn't the one the prepare job
gave.

#### Scenario: The run's workspace
- **WHEN** the act job runs after the prepare job
- **THEN** it has the files prepare packed, at their paths, with their content and executable bits

#### Scenario: Cloud KMS refuses to decrypt
- **WHEN** Cloud KMS refuses to decrypt for the act job
- **THEN** the job fails, its log holds Cloud KMS's own message, and nothing is unpacked

#### Scenario: Not the files prepare packed
- **WHEN** the SHA-256 of the decrypted files isn't the prepare job's output
- **THEN** the job fails, its log names both SHA-256 values, and nothing is unpacked
