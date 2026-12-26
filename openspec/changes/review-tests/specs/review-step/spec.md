## ADDED Requirements

### Requirement: A reviewer reads the tests without the code
The step `review-tests` SHALL hand back findings, on `claude-opus-5-6` at the effort `high`. Its agent SHALL be told of the issue
or its change what `review` is told, and SHALL find the commit's tests with the data and stand-ins that only they use, its
specs, its `FACTORY.md` and `change.diff`. It SHALL find no other code, neither as a file nor in `change.diff`.

#### Scenario: What the tests' reviewer finds
- **GIVEN** the issue names the change `count-words`
- **AND** the commit holds only the files:
  ```text
  FACTORY.md
  cmd/greet/main.go
  config/sandbox/review.yaml
  go.mod
  internal/greet/greet.go
  internal/greet/greet_test.go
  internal/greet/greettest/greettest.go
  internal/greet/testdata/names.txt
  openspec/changes/count-words/proposal.md
  openspec/changes/count-words/specs/words/spec.md
  openspec/changes/count-words/tasks.md
  openspec/specs/greet/spec.md
  scripts/greet.sh
  tests/run.sh
  ```
- **AND** the commit changed only the file `internal/greet/greet_test.go`
- **WHEN** the step `review-tests` runs for the issue
- **THEN** the agent finds these files and no others:
  ```text
  FACTORY.md
  change.diff
  internal/greet/greet_test.go
  internal/greet/greettest/greettest.go
  internal/greet/testdata/names.txt
  openspec/changes/count-words/specs/words/spec.md
  openspec/specs/greet/spec.md
  tests/run.sh
  ```
- **AND** the agent finds in `change.diff` what the commit changed
- **AND** the agent is told `openspec/changes/count-words/specs/words/spec.md`

### Requirement: The tests' reviewer goes through the change's scenarios
The step `review-tests` SHALL be asked, for each scenario of the change, whether a test really shows it and whether that test
would fail if the behaviour were wrong. It SHALL be asked to name in each finding the scenario and the test, or to say that
there is no test.

#### Scenario: What the tests' reviewer is asked
- **WHEN** the step `review-tests` runs for the issue
- **THEN** the agent is told `does a test really show it, and would that test fail if the behaviour were wrong?`
- **AND** the agent is told `the scenario by its name, the test by its name or that there is none`
- **AND** the agent runs on the model `claude-opus-5-6`
