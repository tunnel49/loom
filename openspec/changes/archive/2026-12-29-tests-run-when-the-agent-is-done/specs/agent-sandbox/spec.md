## REMOVED Requirements

### Requirement: The agent gets the tests' result after a change
**Reason**: The agent runs the tests itself while it works, so the same tests often ran twice.
**Migration**: "The Go tests run when the agent says that it is done", "The agent hears of tests that fail" and "The log shows each run of
the tests" take its place.

## ADDED Requirements

### Requirement: The Go tests run when the agent says that it is done
A Step's definition SHALL be able to name folders whose Go tests run by themselves when the agent says that it is done, and at no
other time. They SHALL run only if a file has changed since their last run or, before the first, since the agent started. What the
tests themselves leave behind SHALL NOT count as a change. A folder without a `go.mod` SHALL be passed over. When all tests pass or
none run, the agent SHALL end and be told nothing.

#### Scenario: The agent changes files over several turns
- **WHEN** a Step's definition names the root, and its agent changes files there in three turns, one of them with Bash, and then says that it is done
- **THEN** no tests run by themselves before it says so, and then they run once

#### Scenario: All tests pass
- **WHEN** the agent has changed a file, says that it is done, and all tests pass
- **THEN** the model gets no further request, and the job succeeds and hands back the patch

#### Scenario: The agent changed no file
- **WHEN** the agent only reads files, and says that it is done
- **THEN** no tests run, and the model gets no further request

#### Scenario: The tests leave a file behind
- **WHEN** a run in which a test fails also writes a new file in the repository, and the agent says again that it is done without having changed a file
- **THEN** the tests don't run again, and the agent ends

#### Scenario: A named folder without a Go module
- **WHEN** the definition names the root and `build/`, only the root has a `go.mod`, and the agent has changed a file and says that it is done
- **THEN** the root's tests run and give the result alone

#### Scenario: A definition that names no folders
- **WHEN** a Step runs whose definition names no such folders
- **THEN** no tests run by themselves

### Requirement: The agent hears of tests that fail
When tests that ran by themselves fail, or the code doesn't build, the agent SHALL get the names of what fails and then the output, in
at most 8,000 characters. It SHALL then be asked for its whole report again, with what still fails. It SHALL be able to go on, or to say
again that it is done. An agent that says so without having changed a file SHALL end as if no test had failed. Nothing else SHALL limit how
often the tests run or the agent goes on.

#### Scenario: A test fails
- **WHEN** the agent has changed a function so that a test fails, and says that it is done
- **THEN** the model's next request holds the test's name and its output, and asks for the whole report again, with what still fails

#### Scenario: Code that doesn't build
- **WHEN** the agent leaves a package with code that doesn't build, and says that it is done
- **THEN** the model's next request holds the package's name and the compiler's message, and asks for the whole report again

#### Scenario: A long output
- **WHEN** the output of the failing tests is longer than 8,000 characters
- **THEN** the model gets at most 8,000 characters of the result, with the names first, is told that something is left out, and is still asked for the whole report again

#### Scenario: A test that hangs
- **WHEN** the agent has added a test that never ends, and says that it is done
- **THEN** the test is stopped after 5 minutes, and the model's next request holds its name and that it ran out of time

#### Scenario: The agent needs several tries
- **WHEN** the agent changes a file after a run in which a test fails, a test fails in the next run too, and it changes a file again so that all pass
- **THEN** the tests have run three times, the agent has heard of the first two runs alone, and the job succeeds

#### Scenario: The agent says again that it is done
- **WHEN** a test fails, and the agent says again that it is done without having changed a file
- **THEN** the tests have run once, and the job succeeds and hands back the patch, with the agent's last message as its report

### Requirement: The log shows each run of the tests
The act job's log SHALL have a line for each run of the tests that ran by themselves. The line SHALL say that all passed, or name the tests
that failed and the packages that didn't build. The agent SHALL NOT get that line.

#### Scenario: A run that fails and one that passes
- **WHEN** a test fails when the agent first says that it is done, and all pass when it says so again after a change
- **THEN** the log has a line that names the failing test and a later one that says that the tests passed, and no request to the model holds the later one

#### Scenario: A run in which the code doesn't build
- **WHEN** a package doesn't build when the agent says that it is done
- **THEN** the log has a line for that run that names the package
