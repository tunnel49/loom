## MODIFIED Requirements

### Requirement: The Go tests run when the agent says that it is done
A Step's definition SHALL be able to name folders whose Go tests run by themselves when the agent says that it is done, and at no
other time. They SHALL run only if a file has changed since their last run or, before the first, since the agent started. What the
tests themselves leave behind SHALL NOT count as a change. A folder without a `go.mod` SHALL be passed over. When a run gives
nothing to put right, or none takes place, the agent SHALL end and be told nothing.

#### Scenario: The agent changes files over several turns
- **WHEN** a Step's definition names the root, and its agent changes files there in three turns, one of them with Bash, and then says that it is done
- **THEN** no tests run by themselves before it says so, and then they run once

#### Scenario: All tests pass
- **WHEN** the agent has changed a file, says that it is done, all tests pass, they run every line it changed, and the linters find nothing new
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

## ADDED Requirements

### Requirement: The agent hears of changed lines that no test runs
In a repository with a `config/golangci.yaml`, the tests that run by themselves SHALL also measure which lines they run, in the same run.
For each folder whose tests all passed, the agent SHALL be told of each line it has changed since it started that the command of the spec
`untested-lines` names, in that command's words. When the command fails for another reason, the agent SHALL be told that reason.

#### Scenario: A new line without a test
- **WHEN** the agent adds a function to `internal/tally/tally.go`, no test runs its `return` on line 14, and the agent says that it is done
- **THEN** the model's next request holds `internal/tally/tally.go:14: ` with the line's text, names no other line, and asks for the whole report again, with what is left

#### Scenario: The agent adds the test
- **WHEN** the agent then adds a test that runs this line, and says again that it is done
- **THEN** the tests run a second time, the model gets no further request, and the job succeeds and hands back the function and the test

#### Scenario: Old code without a test
- **WHEN** the agent changes a line that a test runs, in a file with another line that no test runs and that it leaves as it was
- **THEN** the agent is told of neither line

#### Scenario: The tests run once for both
- **WHEN** the agent says that it is done, and a test notes each of its runs outside of the repository
- **THEN** the test has run once, and the agent is told of the lines that the tests of that run didn't reach

#### Scenario: A line in build/ while a test in the root fails
- **WHEN** a test fails in the root, all pass in `build/`, and no test runs a line that the agent added to `internal/tally/tally.go` and one that it added to `build/job.go`
- **THEN** the model's next request holds the failing test's name and the line of `build/job.go`, with its path from the repository's root, and not the line of `internal/tally/tally.go`

#### Scenario: Code that can't be measured
- **WHEN** the agent changes `internal/tally/tally.go` and adds a `//line` comment to another file of the package that gives code there the name `tally.go`
- **THEN** the model's next request says which file has the comment

#### Scenario: A repository without a list of linters
- **WHEN** a repository has a `go.mod` and no `config/golangci.yaml`, all tests pass, and the agent has added a line that no test runs and one that ignores an error
- **THEN** the agent is told of neither, and the model gets no further request

### Requirement: The agent can tell what only ci can run
When the agent is told of lines that no test runs, it SHALL also be told which tests of that folder skipped themselves in its container, with
their packages and the reasons they gave. It SHALL be told that a line that one of them runs needs no other test when ci runs that test,
and is to be named in its report.

#### Scenario: A test that needs gVisor
- **WHEN** no test but `TestStepInItsContainer` in `internal/act` runs a line that the agent changed, and that test skips itself with the reason `no gVisor set up`
- **THEN** the model's next request holds the line, and after it that test's name, its package and its reason, and says that ci has gVisor and that the line needs no other test if this one runs it

#### Scenario: No test skipped itself
- **WHEN** the agent is told of a line in a folder in which no test skipped itself
- **THEN** it is told nothing about tests that skip themselves

### Requirement: The agent hears of what the linters find in what it changed
In a repository with a `config/golangci.yaml`, golangci-lint SHALL run with that file in each folder whose tests all passed. The agent
SHALL be told each finding that wasn't there when it started, with the file's path from the repository's root, the line, the text and
the linter. A finding that was there, with the same linter and text in the same file, SHALL NOT be told, also when its line has moved.

#### Scenario: A new finding
- **WHEN** the agent adds a call of `os.WriteFile` on line 9 of `internal/tally/tally.go` that ignores its error, and says that it is done
- **THEN** the model's next request holds `internal/tally/tally.go:9`, the finding's text and `errcheck`, and asks for the whole report again, with what is left

#### Scenario: A finding that was there before
- **WHEN** a file has an ignored error when the agent starts, and the agent adds a tested function above it
- **THEN** the agent is told nothing of the ignored error

#### Scenario: A function that was too complex and has grown
- **WHEN** a function has a cognitive complexity of 37 when the agent starts, and of 47 when it says that it is done
- **THEN** the agent is told of the function, with `gocognit`

#### Scenario: A finding in build/
- **WHEN** the agent ignores an error on line 12 of `build/job.go`, and `build/` has a `go.mod` of its own
- **THEN** the agent is told of `build/job.go:12` once

### Requirement: The agent can end with lines and findings left
What the agent is told after a run SHALL have at most 8,000 characters, with failing tests first, then lines, then findings, and SHALL say when
something is left out. The agent SHALL be able to go on, or to say again that it is done, and SHALL then end if it has changed no file. When
the lines or the findings can't be looked up, the agent SHALL be told the rest, and SHALL NOT be held back for it.

#### Scenario: The agent leaves some of it
- **WHEN** the agent is told of a line and a finding, and says again that it is done without having changed a file
- **THEN** the tests have run once, and the job succeeds and hands back the patch, with the agent's last message as its report

#### Scenario: More than fits
- **WHEN** no test runs 300 lines that the agent changed, and the linters find 100 things in them
- **THEN** the model gets at most 8,000 characters, with lines first, is told that something is left out, and is still asked for the whole report again

#### Scenario: An image without golangci-lint
- **WHEN** the agent's image has no `golangci-lint`, and no test runs a line that the agent changed
- **THEN** the agent is told of the line and nothing of linters, and the log says that golangci-lint is missing

#### Scenario: golangci-lint fails
- **WHEN** golangci-lint ends with an error of its own, or is stopped after 2 minutes, and all tests pass and run every changed line
- **THEN** the model gets no further request, the job succeeds, and the log says for that folder that the linters gave no result, and why

### Requirement: The log counts what the agent was told of
In a repository with a `config/golangci.yaml`, the act job's log SHALL say for each run and each folder whose tests all passed how many
changed lines no test ran and how many new findings the linters had, also when there are none, or that one of the two couldn't be looked
up. This SHALL be apart from the line on the tests, and the agent SHALL NOT get it.

#### Scenario: The numbers of two runs
- **WHEN** the agent is told of 3 lines and 2 findings in the root, puts right all but 1 line, says that it is done, and then says so again
- **THEN** the log has 3 lines and 2 findings for the root's first run, and 1 line and no finding for its second, and no request to the model holds these counts from the log

### Requirement: The agent's image has the golangci-lint that loom's list names
The image for Go SHALL have `golangci-lint` on its `PATH`, in the version that `config/golangci.yaml` names. It SHALL work in the agent's
container, from a cold start and with no network. The image SHALL be built only with the
release of golangci-lint whose SHA-256 loom pins.

#### Scenario: The linters' tests in the agent's container
- **WHEN** `go test ./internal/golangci` runs in the agent's container under gVisor, with loom's repository in the workspace as the Step `implement` opens it
- **THEN** every test passes and none skips itself, and `golangci-lint version` there names the version in `config/golangci.yaml`

#### Scenario: The image and the list name another version
- **WHEN** a commit names another version of golangci-lint in `images/agent/` than in `config/golangci.yaml`
- **THEN** loom's Go tests fail, and the failure names both files and both versions

#### Scenario: Another file in the place of golangci-lint
- **WHEN** the image is built, and the file that the build gets as golangci-lint's release has another SHA-256 than the pinned one
- **THEN** the build fails, and there is no image
