## ADDED Requirements

### Requirement: The agent gets the tests' result after a change
A step's definition SHALL be able to name folders whose Go tests run by themselves after each turn in which the agent
changed a file. The agent SHALL get the result with that turn's results: one line when all pass, otherwise the names of the
failing tests and then their output, in at most 8,000 characters. A folder without a `go.mod` SHALL be passed over. The
result SHALL NOT keep the agent from going on or from ending.

#### Scenario: A change that keeps the tests passing
- **WHEN** a step's definition names the root, and its agent changes a file there with Bash and the tests pass
- **THEN** the model's next request holds one line that says that the tests pass, and the agent has used no turn for it

#### Scenario: A change that breaks a test
- **WHEN** the agent changes a function so that a test fails
- **THEN** the model's next request holds the test's name and its output

#### Scenario: Code that doesn't build
- **WHEN** the agent leaves a package with code that doesn't build
- **THEN** the model's next request holds the package's name and the compiler's message

#### Scenario: A turn that changes nothing
- **WHEN** the agent only reads files in a turn
- **THEN** no tests run, and the model's next request holds nothing about them

#### Scenario: A long output
- **WHEN** the output of the failing tests is longer than 8,000 characters
- **THEN** the model gets at most 8,000 characters, with the names first, and is told that something is left out

#### Scenario: A test that hangs
- **WHEN** the agent adds a test that never ends
- **THEN** the test is stopped after 2 minutes, and the model's next request holds its name and that it ran out of time

#### Scenario: The agent ends while a test fails
- **WHEN** a test fails after the agent's last change, and the agent ends
- **THEN** the job succeeds and hands back the patch, as it does without the hook

#### Scenario: A definition that names no folders
- **WHEN** a step runs whose definition names no such folders
- **THEN** no tests run by themselves
