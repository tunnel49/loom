## Why

Behaviour is defined by spec scenarios, but nothing runs them: a test names its scenario only in
a comment, so nothing checks that the test does what the scenario says, and a reviewer can't
read the tests as the specification. Scenarios should be executable, read straight from
`spec.md` and run by `go test`. The first runner must be expressive enough to execute its own
specification; that is this change's deliverable, and everything after it (other specs, other
repos, a glossary of steps, perhaps godog) builds on it.

Task: [#285](https://github.com/tunnel49/loom/issues/285) (Story [#284](https://github.com/tunnel49/loom/issues/284)).

## What Changes

- A spec runner for Go tests: it reads the scenarios of a `spec.md`, runs each one as its own
  test, and runs its steps (GIVEN, WHEN, THEN, AND) in order through step definitions the test
  registers.
- Values in backticks are the step's arguments; a fenced block under a step is passed to it
  whole.
- A step with no definition, or a step that fails, fails its scenario and says which step.
- The runner's own spec, `spec-runner`, is written in its own step language and run by the
  runner in ci.

## Capabilities

### New Capabilities

- `spec-runner`: adds the requirements "Each scenario runs as a test", "Steps run in order
  through their definitions", "A step's arguments come from the step's text" and "A step that
  can't run fails its scenario".

### Modified Capabilities

None.

## Impact

New Go package in `internal/`, standard library only. No workflow change: ci's `go test ./...`
runs it. Existing specs are untouched; moving them onto the runner is later work.
