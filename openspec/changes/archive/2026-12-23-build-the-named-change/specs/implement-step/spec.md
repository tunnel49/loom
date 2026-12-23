## RENAMED Requirements

- FROM: `### Requirement: The implement step builds one scenario`
- TO: `### Requirement: The implement step builds one change`

## MODIFIED Requirements

### Requirement: The implement step builds one change
The implement step's agent SHALL be asked to build the change that its issue names, or what the issue itself
asks for, and nothing beyond it, with tests that show its scenarios. It SHALL NOT be told to work test-first.
The step SHALL hand back a patch with the code and its tests.

#### Scenario: An issue with one scenario
- **WHEN** the implement step runs for an issue in a Go repository that holds one scenario, and its agent writes the code and a test and runs the repository's tests
- **THEN** the tests run in the agent's container, and the patch handed back holds the code and the test and no other change
