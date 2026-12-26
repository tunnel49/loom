## ADDED Requirements

### Requirement: The sandbox's trial runs in ci
`ci` SHALL run the step `trial` from beginning to end on the commit it checks: the jobs `prepare`, `act` and `finalize`, each
with what the one before it handed on, and the agent in its container. It SHALL fail when one of them fails. Claude, Google
Cloud and the image registry SHALL be stand-ins, so that the run needs no secret.

#### Scenario: The trial on loom's own commit
- **WHEN** `ci` checks a commit of loom
- **THEN** `trial` runs on that commit's files, in the object format of loom's repository
- **AND** `finalize` accepts the patch, which changes only `README.md`

#### Scenario: The trial without secrets
- **WHEN** `ci` runs `trial`
- **THEN** each key and token that the jobs get is made up by the test
- **AND** the agent's requests for a model reach the stand-in for Claude
