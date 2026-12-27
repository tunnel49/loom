## Why

The agent that builds a change runs the ordinary tests itself. In the last 14 builds, 34 of 378 turns did nothing but run tests
or checks, and every result, good or bad, is something the agent has to read from then on. All 14 did test after their last
change to a Go file, but only because the agent chose to.

The agent also can't tell its own faults from others. In two builds that were stopped at their limit of turns, tests in `build/`
failed whatever the agent changed. That cause is gone, but the next one would cost the same.

Task: [loom#895](https://github.com/tunnel49/loom/issues/895), part of
[loom#208](https://github.com/tunnel49/loom/issues/208).

## What Changes

- When the agent of the step `implement` wants to end, the repository's Go tests run by themselves. If one fails that didn't
  fail before the agent started, the agent is sent back with its name and output. Otherwise it hears nothing.
- It is sent back three times at most, and not close to its limits. The run page names the tests that still fail.
- The agent is told so, and can still run any test itself.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "A step's tests can run by themselves", "What failed before the agent started doesn't hold it", "An agent
  that can't get its tests to pass comes to an end" and "Tests that run by themselves take a limited time".
- `implement-step`: adds "The implement step's tests run by themselves".

## Impact

- `internal/definition`, `internal/act`, `internal/container`, a program that runs in the agent's container,
  `config/sandbox/implement.yaml` and `docs/sandbox.md`. The agent's image, the limit of 120 turns and the workflow files stay as
  they are.

What runs, and what counts:

- The step's definition names folders, and in each that has a `go.mod` it is `go test ./...` that runs. `implement` names the root
  and `build/`. `go vet` and `gofmt` aren't part of it: ci checks neither, and `go test` runs a part of `go vet` itself.
- The tests run before the agent starts, in the same container and workspace. A copy of the workspace wouldn't do: its files
  have other owners, and some tests turn out differently there.
- A test is known by its package and its full name, so a subtest counts by itself, and a test that fails only through its subtests
  isn't named beside them. A package that doesn't build, or stops before all its tests have run, fails as a whole. When it
  did so before the agent started, nothing in it counts afterwards, since nobody knows which of its tests failed.
- A run that ends without a result for any package, as when Go can't read the `go.mod`, counts as one that didn't finish.

What the agent is told, in `config/sandbox/implement.yaml`, after what is there:

> When you finish, the repository's tests run by themselves: `go test ./...` in the root and in `build/`, where there is a Go module.
> You hear of them only when one fails that didn't fail before you started. So run tests yourself only when you need a result before
> you go on, and leave the ones that run by themselves out of your report.

When it is sent back, it gets the names of the failing tests, then their output, and these words:

> These tests fail now and didn't before you started. Put right what your change broke. If you can't, end, and say in your report
> which fail and why. Your next last message replaces the report you just wrote, so write all of it again.

What is known of Claude Code 2.1.352, the version in the image. All but the last point was tried, outside the container and against
a stand-in for the model:

- `--settings` takes hooks as JSON: `{"hooks":{"Stop":[{"hooks":[{"type":"command","command":"..."}]}]}}`. A hook gets one JSON
  object on standard input.
- `Stop` fires when the agent wants to end. Exit code 0 lets it end. Exit code 2 sends it back, and it gets the text of the hook's
  command and then the hook's standard error. Being sent back takes a turn. Claude Code overrides the hook after the ninth
  refusal in a row.
- `PostToolBatch` fires once after the tools of a turn, Bash included. With exit code 0 and nothing on standard output, the agent
  hears nothing of it. The turns that an agent has used when it wants to end are the times this fired, the times it was sent
  back, and one more: three, two and one were the six that Claude Code gave.
- The `result` in the last line of Claude Code's output, which becomes the report, is the last message alone.
- From its documentation: a hook is stopped after 600 seconds unless its `timeout` says otherwise, and the agent gets at most a preview
  of 2,000 characters of a text over 10,000.

What else the build has to go by:

- The image has no program for this, and a new image takes a pull request of its own. So the act job brings the program from the
  runner, where Go is installed, and mounts it read-only. It has to be static (`CGO_ENABLED=0`), since the runner's C library
  isn't the image's, and readable for every user, since the agent's owns nothing on the runner.
- `/tmp` and the home folder are gone when the container stops. The act job reads Claude Code's standard output, whose last line
  has to stay the `result`. What the act job must learn of the tests can come by standard error. Claude Code's exit code
  has to stay the container's.
- Go reuses the results of packages that nothing touched only for the same flags: with `-json` or another `-timeout` it ran them
  again the first time. Go names a test that hangs only when `-timeout` ends it, in the package's output and not as a failed test.
- Tests of this call the code in-process. Those that need the agent's container skip themselves in the sandbox and run in ci.

What it costs: in a sandbox like the agent's, all of loom's tests took 1 minute 42 from a cold start, and a few seconds when nothing
had changed. The cold start fills Go's cache, which the agent's own first test run does today. Builds now spend 2 to 3 minutes in
turns with tests, so in time this comes out about even. What it saves is turns, about one in eleven at most.

By hand, after this:

- The first builds are counted as the 14 were, and the numbers go on the Task. That also shows whether the agent leaves the
  ordinary tests alone, and still runs one itself when it needs to.
- If the code gets a folder of its own under `cmd/` or `internal/`, it is added to the paths in `.github/workflows/sandbox.yaml`,
  which the agent can't change.

Not here: the other steps, repositories in other languages, and saving the work of an agent that was stopped.
