## ADDED Requirements

### Requirement: The implement step's agent gets the tests' result
The implement step's agent SHALL get the result of the Go tests in the repository's root and in `build/` after each turn in
which it changed a file. It SHALL be told so before it starts.

#### Scenario: The agent breaks a test in build/
- **WHEN** the implement step runs for a repository with a Go module in its root and one in `build/`, and its agent breaks a test in `build/`
- **THEN** the model's next request holds that test's name and its output

#### Scenario: What the agent is told of the tests
- **WHEN** the implement step runs for an issue
- **THEN** the model gets, with the step's instructions, that the tests in the root and in `build/` run after each turn in which it changes a file, and that it can run others itself
