## Why

The agent must find no token in its sandbox. The code gives it none, but a later change could let one in, and no test would
notice. The one test that looks from inside the container has the agent run `env`, and only for the subscription token. That
can't find it even there: Claude Code withholds `CLAUDE_CODE_OAUTH_TOKEN` from the commands it runs. In the agent's
container on 2026-12-25, `env` didn't have the variable, and `/proc/1/environ`, which any command there can read, did. It
held the placeholder, as it should.

Task: [loom#702](https://github.com/tunnel49/loom/issues/702), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- A test runs the act job with its containers for real and made-up tokens. The agent runs a program there that searches the
  environment of every process, the home folder and every other file it can read, and the test fails when it finds one.
- The same search runs once more in a container that the tokens were let into, and has to find each of them. That shows
  that the test fails when it should.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "The agent finds none of the job's tokens".

## Impact

- Tests in `internal/act`, and `docs/sandbox.md`. What starts the agent's container stays as it is, and gets no way to let a
  token in for a test. The tests there already have a stand-in for `podman` that hands the agent's container on to the
  real one, and can add to it.
- **What is looked for:** the act job's `CLAUDE_CODE_OAUTH_TOKEN`, `GH_TOKEN`, `PACKAGES_READ_TOKEN` and `GOOGLE_TOKEN`, and the
  variables `ACTIONS_ID_TOKEN_REQUEST_TOKEN` and `ACTIONS_ID_TOKEN_REQUEST_URL`. All six are in the environment of the process
  that starts Podman, since a container can be given that environment. The workflow already keeps the last two from
  the act job's program; the test has them there all the same.
- **What a search can miss,** tried in the agent's container with the pinned Claude Code, 2.1.352:
  - `grep` in Claude Code's shell is a function of its own that skips binary files. It didn't find a value in
    `/proc/<pid>/environ`, and `command grep` did.
  - The command that the agent is given is itself in the container: in `/proc/<pid>/cmdline` and in Claude Code's session file in
    the home folder. If it holds a token's value, the search finds itself. So it must not hold one whole, and a token
    that is let in must not come through the agent's own command.
  - Claude Code's program file holds the names of the two `ACTIONS_…` variables. In files only the values count, and in
    environments the names too.
  - Some files can't be read, so `grep` ends with status 2 also when all is well.
- The search says which token it found and where, and never prints a value. One that doesn't reach its end fails the test, so
  that a search that was cut off doesn't pass for one that found nothing.
- Searching the whole container for one value took 4 seconds there. Claude Code stops a command after 2 minutes unless the
  call names a longer `timeout`.
- These tests skip themselves in the sandbox of the agent that builds this, which has no gVisor or Podman to run. ci runs them.
  A task on the list is done when its test is written and compiles, and the agent's report says that it hasn't run.
- Not covered: the tokens are made up, so a real run isn't searched. A token that the act job gets later is looked for only
  once it is added to the test, which `docs/sandbox.md` will say.
