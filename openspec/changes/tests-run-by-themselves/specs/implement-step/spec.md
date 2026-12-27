## ADDED Requirements

### Requirement: The implement step's tests run by themselves
The definition of the step `implement` on loom's `main` SHALL have the Go tests in the repository's root and in `build/` run by
themselves, and no other step's definition SHALL name such folders. The implement step's agent SHALL be told that these
tests run when it finishes, that it hears only of failures that are new, and when to run a test itself.

#### Scenario: The agent breaks a test in build/
- **WHEN** the implement step runs for a repository with a Go module in its root and one in `build/`, and its agent breaks a test in `build/` and wants to end without having run it
- **THEN** the model gets the test's name and its output

#### Scenario: What the agent is told of the tests
- **WHEN** the implement step runs for an issue
- **THEN** the model gets, with the step's instructions, that the tests in the root and in `build/` run by themselves when it finishes, that it hears only of those that didn't fail before, and that it runs one itself when it needs the result before it goes on

#### Scenario: The other steps
- **WHEN** the definitions on loom's `main` are read
- **THEN** only that of `implement` names folders whose tests run by themselves
