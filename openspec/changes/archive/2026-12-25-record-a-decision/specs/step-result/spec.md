## ADDED Requirements

### Requirement: A record's pull request makes the decision
The pull request of the step `record` SHALL close its issue. Its title SHALL be `docs: record ` and the issue's title. Its
description SHALL say that merging it makes the decision.

#### Scenario: An issue gets a record
- **WHEN** the step `record` ran on issue 9 of loom-e2e, "Where counts are kept", and its patch passed
- **THEN** loom-e2e has a pull request from `record/9-where-counts-are-kept` to `main` with the title `docs: record where counts are kept`, whose description says that merging it makes the decision and whose last line is `Closes tunnel49/loom-e2e#9`

#### Scenario: The repo's check of a record
- **WHEN** loom's check `pr-title` runs on a pull request that the step `record` opened for an issue whose title has 70 characters
- **THEN** it passes, and the title ends in `…` and has at most 60 characters
