## RENAMED Requirements

- FROM: `### Requirement: The implement step builds one scenario`
- TO: `### Requirement: The implement step builds the work package`

## MODIFIED Requirements

### Requirement: The implement step builds the work package
The implement step's agent SHALL be asked to build what the work package of its issue describes, and
nothing beyond it, with tests that show the package's scenarios. It SHALL NOT be told to work test-first.
The step SHALL hand back a patch with the code and its tests.

#### Scenario: An issue with one scenario
- **WHEN** the implement step runs for an issue in a Go repository whose work package holds one scenario, and its agent writes the code and a test and runs the repository's tests
- **THEN** the tests run in the agent's container, and the patch handed back holds the code and the test and no other change
