## Why

Ci names each changed line of Go code that no test runs, and one such line holds the merge. The agent that wrote the line hears of it only on
the pull request, when it is done. Putting it right then takes a run of the Flow `fix` and another round of reviews. In ten merged pull requests
of loom, each had 2 to 27 such lines, 116 together, so nearly every build would need that. 107 of them only needed a test. Ci is to hold a merge for
what the linters in `config/golangci.yaml` find too, and new code brings such findings: in loom there were 15 on 2026-12-25 and 27 two days later.

All Go tests already run by themselves when the building agent says that it is done, and it can still put right what fails. That is the moment to
tell it of these lines and findings too, while it knows the code.

Task: [loom#972](https://github.com/tunnel49/loom/issues/972), part of [loom#969](https://github.com/tunnel49/loom/issues/969).

## What Changes

- The tests that run by themselves also measure which lines they run. The agent is told of each line it changed that no test runs, in the words
  that ci uses.
- It is told which tests skipped themselves in its sandbox, so that it can tell a line that needs a test from one that only ci can run.
- golangci-lint then runs with the repository's `config/golangci.yaml`, and the agent is told what it finds that wasn't there before.
- The agent can put these right or end with some left. Ci is what holds the merge.
- The log of the job `act` counts what the agent was told of.
- The agent's image for Go gets golangci-lint.

Only a repository with a `config/golangci.yaml` gets this. Today that is loom alone. In every other one the tests run as before.

## What the agent is told

In `config/sandbox/implement.yaml`, this takes the place of the sentence on the tests:

> When you say that you are done, all Go tests run in the root and in `build/`. Where the repository has a `config/golangci.yaml`, the lines you changed that no test runs are then looked up too, and what the linters find in what you changed. You hear of it only if there is something to put right.

For a folder with untested lines, it gets what `untested-lines` writes when it fails, word for word. When tests in that folder skipped themselves,
this follows, with a line for each package and reason:

> These tests skipped themselves here for want of something. Ci has gVisor and Podman and runs those that need them. If one of these runs a line above, that line needs no other test: name both in your report.
> `internal/act` (no gVisor set up: LOOM_RUNSC is not set): TestStepInItsContainer, TestOnlyFactoryMDReachesTheModel

For a folder with findings:

> The linters in `config/golangci.yaml` find this in what you changed:
> internal/tally/tally.go:9:14: Error return value of `os.WriteFile` is not checked (errcheck)

Last, when no test failed:

> Put right what you can. When you are done, give your whole report again, with what is left and why: only your last message becomes the report on the pull request.

When a test failed too, the words that are used today for failing tests come last instead.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`
- `implement-step`

## Limits to hold to

- The lines are looked up by the code of `cmd/untested-lines`, as it is. No second way to tell which lines count, and no way to exempt one.
- The tests run with `-coverpkg=./...`, as in ci. `go test -timeout 5m` in each folder and the 900 seconds of the hook stay. Each run of
  golangci-lint is stopped after 2 minutes.
- What the agent gets of failing tests stays as it is. `go test` shows a test that skipped itself only with `-v` or `-json`, which also print what
  passing tests print. The agent gets none of that.
- The hook changes no file of the repository. It writes what it needs elsewhere, and golangci-lint runs without `--fix`.
- The log's line on the tests stays as it is and comes first. What is new gets lines of its own after it. Another Change,
  `reviewers-know-the-test-result`, reads the line on the tests, and may be built before or after this one.
- Only `implement` names folders whose tests run by themselves. That stays so.
- `cmd/testhook` still uses the standard library only, as `internal/untestedlines` does. It stays in its two folders, with that package beside them.
- golangci-lint is built from its Go module, `github.com/golangci/golangci-lint/v2/cmd/golangci-lint`, at 2.16.0, with `go install` and
  `CGO_ENABLED=0`, in a stage on the `golang` image that the Containerfile already pins. Go checks it and every module below it against its
  public checksum database. Nothing turns that check off. The image for Rust doesn't get it.
- `config/sandbox/agent-image` stays as it is: the new image has a digest only once `main` has built it. Nothing in `.github/` changes.
- Ci holds this pull request too for each changed line of Go code that no test runs in ci.

## What to know when building it

- The agent's workspace has no git repository. The job `act` has the same files a second time, as the agent got them, which it makes the patch
  from. `git` is in the image. The container's `/tmp` holds 1 GB, and the agent can't change `vendor/` or `build/vendor/`.
- golangci-lint prints a finding as `<file>:<line>:<column>: <text> (<linter>)`, with the file from the folder it runs in, and ends with exit code 1
  when it has found something. `internal/golangci` has a test that reads this.
- `gocognit` reports a function at its first line, with its complexity in the text. So a function that was over the limit and has grown has a
  finding with another text.
- Measured in the agent's container on 2026-12-30: the root's tests took 119 seconds as they run today and 101 with `-coverpkg=./...`, run second.
  Those in `build/` took 194 and 202, each from an empty cache. 109 tests in the root skipped themselves, in 7 packages. golangci-lint hasn't been
  measured there.
- With `-coverpkg=./...`, a change in one package makes the tests of all of them run again.
- The sandbox of the agent that builds this has no network, Podman, gVisor or golangci-lint. Tests of the hook use a stand-in for golangci-lint on
  the `PATH`. A test that builds the image or runs the agent's container skips itself there and runs in ci. Its task is done when the test is written
  and compiles, and the agent's report says that it hasn't run.

## Impact

- `internal/testhook`, `internal/act`, `images/agent/`, tests in `internal/container`, `config/sandbox/implement.yaml` and `docs/sandbox.md`.
- The tests of `internal/golangci` run in the agent's container from then on. Today they skip themselves there.
- Building the image takes longer, since golangci-lint is compiled. Ci's limit for the Go tests is 25 minutes, and that of the workflow that
  publishes the image 15.
- A newer golangci-lint is from now on taken in `images/agent/` and in the first line of `config/golangci.yaml`, which names the version, in the same
  pull request.

By hand:

- **After the merge:** a pull request puts the new image's digest in `config/sandbox/agent-image`. Until then the agent hears of untested lines only,
  and the log says that golangci-lint is missing.
- **After the first real build with that image:** its numbers go on the Task's issue: how many lines and findings the agent was told of, from the log
  of `act`, and how many ci then named.
- `.github/workflows/sandbox.yaml` lists the folders whose changes start a trial run. A person adds `internal/untestedlines/**`.
- When ci starts to run golangci-lint ([loom#506](https://github.com/tunnel49/loom/issues/506)), it takes the version that `config/golangci.yaml` names.
