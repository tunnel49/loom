## MODIFIED Requirements

### Requirement: The pull request follows the conventions
The pull request's title, its description and the commit message SHALL come from fixed templates, the issue's title and the reason
that the built change's proposal gives, and SHALL follow `docs/conventions.md`. They SHALL hold no text from the agent, but for the
title, the What and the Why that the agents of the steps `propose` and `record` hand back for them, and the names of failing tests and
packages in the commit message.

#### Scenario: The repo's check of the title and description
- **WHEN** loom's check `pr-title` runs on a pull request that finalize opened
- **THEN** it passes

#### Scenario: A long issue title
- **WHEN** the step `implement` ran on an issue whose title doesn't fit a pull request title of 60 characters
- **THEN** the pull request's title is cut after a whole word, ends in `…` and has at most 60 characters

## ADDED Requirements

### Requirement: A built commit carries the result of its tests
The message of the commit that finalize pushes for the Step `implement` SHALL hold, after the title, the result of the last run of the tests
that ran by themselves, the ID of the commit's git tree, and whether finalize archived the Change after the run. The result SHALL come from
that run alone. It SHALL link, close and mention nothing on GitHub, and SHALL NOT keep ci from starting. Without a result that can be read,
the message SHALL be the title alone, and the job SHALL go on.

#### Scenario: All tests passed
- **WHEN** all tests passed in the root and in `build/` when the agent of `implement` said that it was done, and its patch passes
- **THEN** the pushed commit's message has the title as its first line, and then says that the tests of both folders passed, with the ID of the commit's own tree, and the pull request's title and description hold nothing of it

#### Scenario: Several runs
- **WHEN** a test failed when the agent first said that it was done, and all passed when it said so again after a change
- **THEN** the pushed commit's message says that all passed, and doesn't name the test that failed before

#### Scenario: Handed on with a failing test
- **WHEN** `TestFlowName` fails in `build/`, a package there doesn't build, all tests pass in the root, and the agent says again that it is done without having changed a file, with a report that says that all tests pass
- **THEN** the pushed commit's message names the test, the package as one that didn't build, `build/` as their folder, and the root as a folder in which all passed

#### Scenario: The last run was stopped
- **WHEN** a test failed when the agent first said that it was done, and the run after its next change was stopped at the hook's time limit
- **THEN** the pull request is opened, and the pushed commit's message is the title alone

#### Scenario: Nothing was tested
- **WHEN** the Step `implement` ran for a repository without a `go.mod`, or for one whose Go modules have no tests
- **THEN** the pull request is opened, and the pushed commit's message is the title alone

#### Scenario: The agent prints a result of its own
- **WHEN** a test fails when the agent says that it is done, and a command that the agent ran printed the line that the hook writes when all tests pass
- **THEN** the pushed commit's message names the failing test, and doesn't say that all passed

#### Scenario: The Change is archived after the run
- **WHEN** finalize has merged the built Change into the specs and archived it in one run, and in another has left it, since a task isn't ticked
- **THEN** the first commit's message says that the Change was archived after the tests ran, and the second's doesn't

#### Scenario: A test's name that tries to act
- **WHEN** the tests that failed are named `TestA/closes_loom#12`, `TestA/#00`, `TestA/@octocat`, `TestA/GH-1` and `TestA/https://example.com/1`
- **THEN** the pushed commit's message holds no reference, mention or address that GitHub acts on, and a reviewer of that commit is told the five names as `go test` printed them

#### Scenario: The result can't be read
- **WHEN** the act job handed on a patch that passes and a result that finalize can't read
- **THEN** the pull request is opened, the pushed commit's message is the title alone, and the job's log says that the result couldn't be read

#### Scenario: Another Step
- **WHEN** the Step `fix`, `propose` or `record` has pushed a commit
- **THEN** its message holds no result of tests
