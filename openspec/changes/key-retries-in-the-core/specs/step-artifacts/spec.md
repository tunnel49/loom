## MODIFIED Requirements

### Requirement: A short Cloud KMS outage doesn't cost a run
A step's jobs SHALL call Cloud KMS again when it is unavailable or doesn't answer, and SHALL give up within
a minute. They SHALL NOT call it again when it refuses.

#### Scenario: Cloud KMS is unavailable for a moment
- **GIVEN** Cloud KMS answers `503` to the first two calls and works after that
- **WHEN** a file is encrypted, or a file encrypted earlier is decrypted
- **THEN** it succeeds

#### Scenario: Cloud KMS doesn't answer the first call
- **GIVEN** Cloud KMS takes the first call and never answers it, and answers the next
- **WHEN** a file is encrypted
- **THEN** it succeeds

#### Scenario: Cloud KMS stays unavailable
- **GIVEN** Cloud KMS answers `503` to every call
- **WHEN** a file is encrypted or decrypted
- **THEN** it fails within a minute, with Cloud KMS's own status and message

#### Scenario: Cloud KMS refuses a call
- **GIVEN** Cloud KMS answers `403`
- **WHEN** a file is encrypted or decrypted
- **THEN** it fails after one call, with Cloud KMS's own status and message

#### Scenario: Cloud KMS never answers
- **GIVEN** Cloud KMS takes a call and never answers it
- **WHEN** a file is encrypted or decrypted
- **THEN** it fails within a minute, and says that Cloud KMS didn't answer
