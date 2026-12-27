## Why

We want the factory to build [dialekt](https://github.com/tunnel49/dialekt), which is written in Rust. An agent can only build
what its sandbox is made for. The sandbox's definition in `config/sandbox/` says which files the agent sees and may change,
but not which container image it works in: that is one image for every step, and it has Go and no Rust. Rust needs about
440 MB, too much to download for work in Go. There is also only one definition for the step `implement`, so every Task gets
the same sandbox.

Task: [loom#855](https://github.com/tunnel49/loom/issues/855), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

1. **A definition can name its image.** One that names none gets today's.
2. **A Task can name the sandbox that its change is built in,** and the workflow starts the steps `implement` and `fix` in
   it. A Task that names none is built as today.

Loom gets no notion of a programming language. A sandbox is a name with a definition behind it, and what that definition holds
is no concern of the code. The first one beside today's is `rust`. It comes with
[loom#846](https://github.com/tunnel49/loom/issues/846), its image, and
[loom#845](https://github.com/tunnel49/loom/issues/845), its definitions.

## How it works

- A definition's field `image` is the name of a file in `config/sandbox/` that holds one image, by its digest, in the form of
  `agent-image`. When the field isn't there, that file is `agent-image`. So the two definitions of a sandbox share one digest.
- The Task's issue says the sandbox on the first line that isn't empty under `## Sandbox`, with or without backticks, as
  `## Change` says the change (`changeNamed` in `build/task.go`).
- The definition of the step `implement` in the sandbox `rust` is `config/sandbox/implement-rust.yaml`, and that of `fix` is
  `config/sandbox/fix-rust.yaml`. The step is still called `implement`, so branches, titles and everything that depends on
  the step's name stay as they are.
- The flow reads the issue before it starts `implement` or `fix`, and starts `sandbox.yaml` with the input `sandbox` beside
  `step`. When the Task names none, it leaves the input out.
- The jobs get it as `SANDBOX`, empty for none. `prepare` and `finalize` read the definition by it. `finalize` hands it on in
  `pull-request.json`, and `cmd/factory-merge` checks the files against the same definition.
- A name of a sandbox has the form of a change's name (`definition.ChangeName`), so that it can't be a path.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `sandbox-definition`: adds "A definition can name its image" and "A step can have a definition for each sandbox".
- `agent-sandbox`: modifies "The act job gets the image pinned on loom's main", which speaks of one image.
- `change-build`: adds "A Task can name the sandbox it is built in".
- `factory-merge`: adds "The change is checked against the sandbox it was built in".

## Impact

- `internal/definition`, `internal/prepare`, `internal/act`, `internal/finalize`, `internal/factorymerge`, `build/` and
  `docs/sandbox.md`.
- The check that an image was built on loom's `main` stays as it is, and holds for every image.
- The flows get one more Activity, so this is merged while no build and no fix is open in Temporal.

By a person, after the merge: the input `sandbox` in `.github/workflows/sandbox.yaml` and `finalize.yaml`, and `SANDBOX` in the
`env` of the jobs that read it. Until then GitHub refuses to start a step for a Task that names a sandbox, and says why. Other
Tasks don't notice.
