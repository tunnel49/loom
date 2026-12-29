## REMOVED Requirements

### Requirement: The implement step's agent gets the tests' result
**Reason**: The tests no longer run after each turn.
**Migration**: "The implement Step's tests run when its agent says that it is done" takes its place.

## ADDED Requirements

### Requirement: The implement Step's tests run when its agent says that it is done
The Go tests in the repository's root and in `build/` SHALL run by themselves when the implement Step's agent says that it is done, as the
spec `agent-sandbox` says. The agent SHALL be told so before it starts, in one sentence.

#### Scenario: The agent is done while a test in build/ fails
- **WHEN** the implement Step runs for a repository with a Go module in its root and one in `build/`, its agent breaks a test in `build/`, says that it is done, and puts the test right once it hears of it
- **THEN** the model's request after the first "done" holds that test's name and its output and asks for the whole report again, the tests run a second time, and the job succeeds

#### Scenario: What the agent is told of the tests
- **WHEN** the implement Step runs for an issue
- **THEN** the model gets, with the Step's instructions, one sentence on the tests that run by themselves: that all Go tests run in the root and in `build/` when it says that it is done, and that it hears of it only if some fail
