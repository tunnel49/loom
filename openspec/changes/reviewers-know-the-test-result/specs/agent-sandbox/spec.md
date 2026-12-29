## MODIFIED Requirements

### Requirement: The log shows each run of the tests
The act job's log SHALL have a line for each run of the tests that ran by themselves. The line SHALL name each folder with a `go.mod` that the
run covered, and say that all its tests passed or that it has none, or name the tests that failed, the packages that failed and which of
those didn't build. The agent SHALL NOT get that line.

#### Scenario: A run that fails and one that passes
- **WHEN** a test fails when the agent first says that it is done, and all pass when it says so again after a change
- **THEN** the log has a line that names the failing test and a later one that says that the tests passed, and no request to the model holds the later one

#### Scenario: A run in which the code doesn't build
- **WHEN** a package doesn't build when the agent says that it is done
- **THEN** the log has a line for that run that names the package

#### Scenario: One of two folders fails
- **WHEN** all tests pass in the root, and in `build/` a test fails in one package and another package doesn't build
- **THEN** the log has one line for that run, which says that the tests passed in the root, and names for `build/` the test, both packages, and only the second as one that didn't build

#### Scenario: A folder without tests
- **WHEN** the root has a `go.mod`, its packages build, and none of them has a test
- **THEN** the log's line for that run says that the root has no tests, and not that they passed

## ADDED Requirements

### Requirement: A reviewer is told the result of the commit's tests
When the reviewed commit's message holds the result of its tests with the ID of the commit's own tree, the agent of each Step whose result is
findings SHALL be told it before the Change or issue: the folders tested, and what passed and failed there. It SHALL also be told where the
tests ran, that some skip themselves there, and what the factory changed afterwards. In any other case, and for a commit on `main`, it SHALL
be told nothing about a test run, and the review SHALL go on.

#### Scenario: The tests passed
- **WHEN** `review`, `review-general` and `review-with-history` each run for a commit that `implement` built, whose tests passed in the root and in `build/`, and whose Change finalize archived
- **THEN** all three agents are told the same, before the Change: that all tests passed in both folders, that they ran in the building agent's sandbox, where tests that lack something such as gVisor skip themselves, and that the factory changed `openspec/specs/` and `openspec/changes/archive/` after the run

#### Scenario: Some tests failed
- **WHEN** a review runs for a commit whose message says that all tests passed in the root, and that in `build/` the test `TestFlowName` failed and a package didn't build
- **THEN** the agent is told both names, that they are in `build/`, that the package didn't build, and that all passed in the root

#### Scenario: The Change wasn't archived
- **WHEN** a review runs for a commit with a result whose Change finalize didn't archive
- **THEN** the agent is told the result, and not that the factory changed anything after the run

#### Scenario: A commit without a result
- **WHEN** a review runs for a commit whose message holds no result, such as one that a person wrote
- **THEN** the agent is told the Step's instructions, `FACTORY.md` if there is one, and the Change or issue, and nothing about a test run

#### Scenario: A later commit
- **WHEN** a review runs for a commit without a result, whose parent is a commit that `implement` built and that has one
- **THEN** the agent is told nothing about a test run

#### Scenario: A commit that was changed under the same message
- **WHEN** someone has changed a file in the commit that `implement` built and kept its message, and a review runs for the new commit
- **THEN** the agent is told nothing about a test run

#### Scenario: A commit on main that carries a result
- **WHEN** a review runs for a commit on `main` whose message holds a result with the ID of the commit's own tree
- **THEN** the agent is told nothing about a test run

#### Scenario: A result that is garbled
- **WHEN** a review runs for a commit whose message names the commit's own tree, and the result there can't be read
- **THEN** the agent is told nothing about a test run, the review hands back its findings, and the log of the job `prepare` says that the result couldn't be read
