## Why

A hook runs all Go tests after each turn in which the agent of the Step `implement` changed a file. The agent runs the same tests itself
too: in 24 of 124 turns of nine builds they ran twice with nothing changed in between, and builds took as many turns as before. What a run
by itself can add is the last look: when the agent says that it is done, it can still put right what fails, before ci finds it on the pull
request.

Task: [loom#1031](https://github.com/tunnel49/loom/issues/1031), part of
[loom#1023](https://github.com/tunnel49/loom/issues/1023).

## What Changes

- No tests run by themselves while the agent works. They run when it says that it is done, and only if a file has changed since the last
  run or, before the first, since the agent started.
- When all pass, the agent ends and is told nothing. When some fail, it gets the result and can go on, or say again that it is done.
- The job's log has a line for each run, also when all tests passed.
- What only the run after each turn needed goes, from the code, the tests and `docs/sandbox.md`.

In `config/sandbox/implement.yaml`, this sentence takes the place of the two on the tests:

> When you say that you are done, all Go tests run in the root and in `build/`, and you hear of it only if some fail.

After the result of tests that fail, the agent is told:

> Put right what you can. When you are done, give your whole report again, with what still fails: only your last message becomes the report on the pull request.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`
- `implement-step`

## Impact

`cmd/testhook`, `internal/testhook`, `internal/act`, `config/sandbox/implement.yaml` and `docs/sandbox.md`. The hook's program stays in its two
folders, since `.github/workflows/sandbox.yaml` names them and the agent can't change that file.

Limits that no scenario shows:

- Leaving out tests and documents, the pull request removes more lines of code than it adds. Code that only tests use counts as tests.
- The hook only checks. It changes and formats no file of the repository.
- Nothing but a changed file decides whether the tests run again: no count, and no use of the `stop_hook_active` that Claude Code gives the hook.
- As today, `go test -timeout 5m ./...` runs in each folder, and the hook has a `timeout` of 900 seconds.
- Linters and the check for changed lines that no test runs are not part of this.

What is known of Claude Code 2.1.352, the version in the image, tried with `-p` and a stand-in for the model:

- The hook `Stop` fires each time the agent says that it is done, and is set up in `--settings` as `SessionStart` is.
- With exit code 0 and `{"decision":"block","reason":"..."}` on standard output, the agent gets the reason as a message and goes on. One of
  9,500 characters arrived whole. With nothing on standard output, the agent ends.
- With `--include-hook-events`, the log has a line of the subtype `hook_response` for each call of a hook, with what the hook wrote to standard
  error. The agent doesn't get that text. Without the flag, only the lines of `SessionStart` are there.
- The line of the type `result` stays the last one, and holds the agent's last message.
- A hook that passes its `timeout` is stopped. The agent then ends and is told nothing, and the `hook_response` line has the outcome `cancelled`.

A test that needs the agent's container skips itself in the sandbox and runs in ci. Its task is done when the test is written and compiles, and the
agent's report says that it hasn't run.

By hand, after the merge: `docs/decisions/0043-a-hook-earns-its-place/adr.md` says of this run that it is "not built yet".
