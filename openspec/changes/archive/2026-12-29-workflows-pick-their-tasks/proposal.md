## Why

We want the factory to build [dialekt](https://github.com/tunnel49/dialekt), which is written in Rust. An agent can only build
what its sandbox is made for, and there is one sandbox for every build: its image has Go and no Rust. Rust needs about 440 MB,
too much to download for work in Go. So Rust gets a workflow with a sandbox of its own, and something has to say which
workflow builds which Task.

An earlier version of this change had the Task name its sandbox. That was the wrong way round: a Task says what is to be done,
and a workflow picks the Tasks that it can do.

Task: [loom#855](https://github.com/tunnel49/loom/issues/855), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

1. **A definition can name its image.** One that names none gets today's.
2. **A Task can say what kind of code it changes, and a build workflow's settings say which kinds it takes** and in which
   sandbox. Today's workflow is the first one, `go`. It takes what it takes today, in the sandbox it has now.

The one for Rust comes with [loom#846](https://github.com/tunnel49/loom/issues/846), its image, and
[loom#845](https://github.com/tunnel49/loom/issues/845), its definitions and its settings.

## How it works

- A definition's field `image` is the name of a file in `config/sandbox/` that holds one image, by its digest, in the form of
  `agent-image`. When the field isn't there, that file is `agent-image`.
- A Task's issue says the kind on the first line that isn't empty under `## Code`, with or without backticks, as `## Change`
  says the change (`changeNamed` in `build/task.go`). An issue without that heading counts as `go`.
- `config/build-workflows.yaml` holds each build workflow's settings: the kinds of code it takes, and its sandbox if it isn't
  today's. No two workflows take the same kind. With the one for Rust the file will look like this:

  ```yaml
  go:
    takes: {code: [go]}
  rust:
    takes: {code: [rust]}
    sandbox: rust
  ```

- The sandbox `rust` has the definitions `config/sandbox/implement-rust.yaml` and `config/sandbox/fix-rust.yaml`. The step is
  still called `implement`, so branches, titles and everything that depends on the step's name stay as they are.
- The flows `build` and `fix` find the workflow before they start their step, and start `sandbox.yaml` with the workflow's
  sandbox as the input `sandbox`. For `go` they leave the input out. The jobs get it as `SANDBOX`, and `prepare` and `finalize`
  read the definition by it.
- The names of a kind and of a sandbox have the form of a change's name (`definition.ChangeName`), so that they can't be
  paths.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `sandbox-definition`: adds "A definition can name its image" and "A step can have a definition for each sandbox".
- `agent-sandbox`: modifies "The act job gets the image pinned on loom's main", which speaks of one image.
- `change-build`: adds "A build workflow takes Tasks by the kind of code they change".

## Impact

- `internal/definition`, `internal/prepare`, `internal/act`, `internal/finalize`, `build/`, `config/build-workflows.yaml` and
  `docs/sandbox.md`.
- The check that an image was built on loom's `main` stays as it is, and holds for every image.
- The flows get one more Activity, so this is merged while no build and no fix is open in Temporal.
- Nothing in `.github/` changes here. By a person, before the merge: the input `sandbox` in `.github/workflows/sandbox.yaml` and
  `finalize.yaml`, and `SANDBOX` in the `env` of the jobs that read it. Until this is merged, nothing reads it.
