## Why

The agent that builds a change starts the ordinary tests itself. In the last 14 builds, 34 of 378 turns did nothing but run tests
or checks. What it runs is up to it, so a fault can also stay unseen for many turns.

Task: [loom#895](https://github.com/tunnel49/loom/issues/895), part of
[loom#208](https://github.com/tunnel49/loom/issues/208).

## What Changes

- After each turn in which the agent of the step `implement` changed a file, a hook runs the repository's Go tests, and the agent
  gets the result with that turn: one short line when they pass, the failing tests and their output when they don't.
- What the agent does with the result is up to it. The hook never holds it back, and ci still tests the pull request.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "The agent gets the tests' result after a change".
- `implement-step`: adds "The implement step's agent gets the tests' result".

## Impact

`internal/definition`, `internal/act`, `internal/container`, a small program for the hook, `config/sandbox/implement.yaml` and
`docs/sandbox.md`. The agent's image and the workflow files stay as they are.

- The step's definition names the folders, and in each that has a `go.mod` it is `go test -timeout 5m ./...` that runs. `implement`
  names the root and `build/`. With that time limit Go stops a test that hangs, and names it. The limit
  holds for a whole package, and the slowest one took up to 140 seconds in the sandbox.
- `config/sandbox/implement.yaml` tells the agent, after what is there:

  > After each turn in which you change a file, `go test ./...` runs by itself in the root and in `build/`, where there is a Go
  > module, and you get the result. Run tests yourself when you want something else.

What is known of Claude Code 2.1.352, the version in the image, tried against a stand-in for the model:

- `--settings` takes hooks as JSON: `{"hooks":{"PostToolBatch":[{"hooks":[{"type":"command","command":"..."}]}]}}`.
- `PostToolBatch` fires once after the tools of a turn, whichever they were. Agents make many of their changes with Bash, so the hook
  looks at the files and not at the tool.
- With exit code 0, this on standard output reaches the agent with the tools' results, and takes no turn:
  `{"hookSpecificOutput":{"hookEventName":"PostToolBatch","additionalContext":"..."}}`. Exit code 2 would end the run.
- `SessionStart` fires once before the agent's first turn, so what the files were like can be noted there.
- From its documentation: a text over 10,000 characters reaches the agent only as a preview, and a hook is stopped after 600 seconds
  unless its `timeout`, in seconds, says otherwise.

What else the build has to go by:

- The image has no program for this. The act job can build it on the runner, where Go is installed, and mount it read-only. It
  has to be static (`CGO_ENABLED=0`) and readable for every user.
- A test that needs the agent's container skips itself in the sandbox and runs in ci.

If the program gets a folder of its own under `cmd/` or `internal/`, a person adds it to the paths in
`.github/workflows/sandbox.yaml` afterwards.
