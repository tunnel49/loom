## Why

Three reviewers read each commit that the Step `implement` built in loom, loom-e2e or dialekt, and each begins without knowing whether its
tests pass. So they run them all again: in 72 of 137 reviews a reviewer ran every test on the unchanged commit. The factory knows the
answer by then. It runs all Go tests itself when the building agent says that it is done, but the result is only a line in the log of the job
`act`. Ci's result comes too late: on a commit that was looked at, ci was done 8 minutes after the reviews had started.

Task: [loom#1070](https://github.com/tunnel49/loom/issues/1070), part of [loom#1029](https://github.com/tunnel49/loom/issues/1029).

## What Changes

- The commit that finalize pushes for `implement` carries the result of the factory's last test run in its message, after the title.
- The prepare job of a review reads it there, and all three reviewers are told it before they start: that all tests passed, or which failed
  and which packages didn't build. They are also told what the result covers and what the factory changed after the run.
- Where a commit carries no result that holds for it, the reviewers are told nothing about tests, as today.
- The log's line for a test run also names the folders that passed when another one fails, the packages that didn't build, and a folder that has
  no tests.
- The workflow `factory-merge` makes the title on `main` from the whole message of the pushed commit. From now on it takes the first line.

## What a reviewer is told

It stands after the Step's instructions and `FACTORY.md` and before the Change or issue, since `review-with-history` is told that the discussion
comes last. When all passed, the first paragraph is:

> When the agent that built this commit said that it was done, the factory ran all Go tests in the root and in `build/`. All passed.

It names only the folders that had tests. When some failed, a sentence for each folder takes the place of "All passed.", such as:

> In the root all passed. In `build/` these tests failed: `TestFlowName`, `TestQueue/empty`. These packages failed: `example.com/loomed/build`, `example.com/loomed/build/cmd/run` (didn't build).

Then always:

> The tests ran in that agent's sandbox. Tests that lack something there, such as gVisor or a file that the agent wasn't given, skip themselves.

And when finalize archived the Change:

> After that run the factory merged the Change into `openspec/specs/` and moved it to `openspec/changes/archive/`. Tests that read files there have not run on them as they are now.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`
- `factory-merge`
- `step-artifacts`
- `step-result`

## Limits to hold to

- Only commits of `implement` carry a result. Those of `fix` come in a Task of their own.
- The reviewers' instructions and prompt stay as they are, and nothing tells a reviewer not to run tests.
- The result is bound to the commit by the ID of its git tree, which the message names. Finalize knows it before it makes the commit, and
  prepare compares it with the tree of the commit it has checked out.
- The result comes only from what Claude Code reports of the hook that runs the tests. A line that looks the same in the output of a command or in
  what the agent says doesn't count.
- When `go test` fails and names neither a test nor a package, the reviewer is told that the tests failed in that folder.
- Nothing in `.github/` changes, and no job gets a new input or permission. `.github/workflows/sandbox.yaml` lists the folders whose changes start a
  trial run, so the code goes in folders that are on that list, and `cmd/testhook` still uses the standard library only.
- No test runs that doesn't run today, and nothing waits for ci.

## What to know when building it

Claude Code 2.1.352, the version in the image, prints this for the hook, tried with a stand-in for the model:

- Each call ends with a line `{"type":"system","subtype":"hook_response","hook_event":"Stop",...,"stderr":"testhook: ...\n","exit_code":0,"outcome":"success"}`.
  `stderr` holds what the hook wrote to standard error, whole.
- A call that ran no tests, since no file had changed, has an empty `stderr` there. The run before it is then still the last one.
- A call that passed its `timeout` has the outcome `cancelled`, with whatever it had written until then. The agent then ends, so no result is known,
  also when an earlier run had one.
- A call that takes longer than about a second also has lines of the subtype `hook_progress` with the same `stderr`. They aren't results.

The hook's standard error is its only way out of the container: a file in the workspace would be in the patch, and the rest is thrown away.
The act job can't call Cloud KMS once the agent has started, so the key for the result is made before, as the report's is.

`TestImplementBreaksATestInBuild` counts the log's lines with `the Go tests failed in build: Failing tests: TestFlowName` and those with
`the Go tests passed in`, and wants one of each. It skips itself in the sandbox, so it has to be brought in line with the log's new wording there.

A test that needs the agent's container skips itself in the sandbox and runs in ci. Its task is done when the test is written and compiles, and the
agent's report says that it hasn't run.

## Impact

- `internal/testhook`, `internal/act`, `internal/finalize`, `internal/prepare`, `internal/factorymerge` and `docs/sandbox.md`.
- Anyone who can push to a pull request's branch could write such a message by hand. They could change the tests as well, and ci still decides.
- The commit on `main` doesn't carry the result: its text comes from the pull request, or from `factory-merge`.
- **After the merge, by hand:** compare what the three reviews of the next commit of `implement` are told, in their logs, with the last line on
  the tests in the log of the build's job `act`. Do the same for the first commit that is handed on with a failing test. After a few days, count
  again how many reviews of such commits ran all tests on the unchanged commit. The reviews of the pull request that builds this can't
  show it, since the jobs run from `main`.
