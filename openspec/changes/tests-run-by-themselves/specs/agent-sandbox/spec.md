## ADDED Requirements

### Requirement: A step's tests can run by themselves
A step's definition SHALL be able to name folders whose Go tests run by themselves in the agent's container, before the agent
starts and whenever it wants to end. When one fails then, the agent SHALL be sent back to work and get the names of the
failing tests and their output, in at most 8,000 characters. It SHALL hear nothing of tests that pass. A folder without a
`go.mod` SHALL be passed over.

#### Scenario: An agent that breaks a test
- **WHEN** a step's definition names the root, and its agent changes a function so that a test fails, wants to end without having run it, and puts the function right once it is sent back
- **THEN** the model gets the test's package, name and output, and that its next last message has to be the whole report, and the step hands back the patch and that later report

#### Scenario: Tests that pass
- **WHEN** the tests pass before the agent starts and when it wants to end
- **THEN** the agent ends, the model has got nothing about the tests and no request because of them, and the run page has no warning about them

#### Scenario: Code that doesn't build
- **WHEN** the agent wants to end and has left a package that built before with code that doesn't
- **THEN** the model gets the package's name and the compiler's message

#### Scenario: Many failures
- **WHEN** the output of the failing tests is longer than 8,000 characters
- **THEN** the model gets at most 8,000 characters, with the names before any output, and is told that something is left out

#### Scenario: A folder without a Go module
- **WHEN** a definition names the root and `build/`, and the repository has a `go.mod` in the root alone
- **THEN** the root's tests run by themselves, and nothing is said of `build/`

#### Scenario: A definition that names no folders
- **WHEN** a step runs whose definition names no such folders
- **THEN** no tests run by themselves, and Claude Code is started without a hook

### Requirement: What failed before the agent started doesn't hold it
The agent SHALL NOT be sent back for a test that failed before it started, nor for any test of a package that then didn't
build or stopped before all its tests had run. The job's log SHALL name what failed before the agent started.

#### Scenario: A test that failed before
- **WHEN** a test fails before the agent starts and still fails when it wants to end, and no other does
- **THEN** the agent ends, the model has got nothing about the tests, and the job's log names the test as one that failed before

#### Scenario: One from before and one of the agent's
- **WHEN** a test failed before the agent started, and the agent breaks another one in the same package
- **THEN** the model gets the name of the second and not that of the first

#### Scenario: A package that didn't build before
- **WHEN** a package didn't build before the agent started, and when the agent wants to end it builds and one of its tests fails
- **THEN** the agent ends, and the model has got nothing about the tests

### Requirement: An agent that can't get its tests to pass comes to an end
The agent SHALL be sent back at most three times in a run, and not when it has fewer than 20 turns left. It SHALL then end,
and the step SHALL hand back what it changed. When tests that didn't fail before the agent started failed the last time they
ran, the run page SHALL have a warning that names the first 20 of them and says how many more there are, whether or not
Claude Code failed. No line of it SHALL act as a workflow command.

#### Scenario: A test that never passes
- **WHEN** the agent breaks a test and wants to end again each time it is sent back, without having put it right
- **THEN** it is sent back three times and then ends, the job succeeds and hands back the patch, and the run page has one warning, which names the test and its package

#### Scenario: Few turns left
- **WHEN** a test that the agent broke fails when the agent has used 101 of its 120 turns
- **THEN** the agent isn't sent back, the job succeeds and hands back the patch, and the run page has the warning that names the test

#### Scenario: The agent is stopped after it was sent back
- **WHEN** the agent was sent back for a test, and Claude Code then fails
- **THEN** the job fails as it would have without the tests, and the run page has the warning that names the test too

### Requirement: Tests that run by themselves take a limited time
A run of the tests, in all named folders together, SHALL be stopped after 5 minutes. None SHALL start, and the agent SHALL
NOT be sent back, more than 20 minutes after the first one started. When the tests couldn't run or finish, before the agent
started or when it wanted to end, the agent SHALL NOT be sent back, and the run page SHALL have a warning that says so.

#### Scenario: A test that hangs
- **WHEN** the agent adds a test that never ends, and wants to end
- **THEN** the model gets the test's name and that it ran out of time, within 5 minutes

#### Scenario: Tests that don't finish at the end
- **WHEN** the tests finished before the agent started, and are still running 5 minutes after it wanted to end
- **THEN** they are stopped, the agent ends, the job hands back the patch, and the run page has a warning that the tests didn't finish

#### Scenario: Tests that don't finish before the agent starts
- **WHEN** the tests are still running 5 minutes after they first started
- **THEN** they are stopped, the agent starts, no tests run by themselves when it wants to end, and the run page has a warning that says so

#### Scenario: An agent that takes long
- **WHEN** the agent wants to end 21 minutes after the tests first started
- **THEN** no tests run by themselves, the agent ends, and the run page has a warning that they didn't run on what is handed back
