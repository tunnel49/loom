## MODIFIED Requirements

### Requirement: The implement Step's tests run when its agent says that it is done
The Go tests in the repository's root and in `build/` SHALL run by themselves when the implement Step's agent says that it is done, and the
lines that no test runs and what the linters find SHALL be looked up with them, as the spec `agent-sandbox` says. The agent SHALL be told so
before it starts.

#### Scenario: The agent is done while a test in build/ fails
- **WHEN** the implement Step runs for a repository with a Go module in its root and one in `build/`, its agent breaks a test in `build/`, says that it is done, and puts the test right once it hears of it
- **THEN** the model's request after the first "done" holds that test's name and its output and asks for the whole report again, the tests run a second time, and the job succeeds

#### Scenario: The agent is done with an untested line and a finding
- **WHEN** the implement Step runs in an image with golangci-lint for a repository with loom's `config/golangci.yaml`, its agent adds a function that no test runs and that ignores the error of `os.WriteFile`, says that it is done, and puts both right once it hears of them
- **THEN** the model's request after the first "done" holds the function's untested line and the finding with `errcheck`, the tests run a second time, the model is told nothing more, and the job succeeds

#### Scenario: What the agent is told of the tests
- **WHEN** the implement Step runs for an issue
- **THEN** the model gets, with the Step's instructions, that all Go tests run in the root and in `build/` when it says that it is done, that in a repository with a `config/golangci.yaml` the changed lines that no test runs and what the linters find are looked up too, and that it hears of it only if there is something to put right
