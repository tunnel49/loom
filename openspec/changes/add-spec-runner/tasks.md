## 1. Test list (from the spec scenarios, in order)

Until the runner can run its own spec, each item gets a plain Go test naming its scenario; once
it can, the spec itself is the test and those bootstrap tests go.

- [x] 1.1 Scenario: Two scenarios run as two tests
- [x] 1.2 Scenario: Every kind of step runs, in order
- [ ] 1.3 Scenario: Values in backticks are the step's arguments
- [ ] 1.4 Scenario: A fenced block under a step is passed to it
- [ ] 1.5 Scenario: A step with no definition
- [ ] 1.6 Scenario: A step whose definition fails
- [ ] 1.7 The runner runs its own spec (`spec-runner`) in `go test`, and the bootstrap tests go

## 2. Documentation

- [ ] 2.1 Update CLAUDE.md and docs/ so they say scenarios can run as tests, and how
