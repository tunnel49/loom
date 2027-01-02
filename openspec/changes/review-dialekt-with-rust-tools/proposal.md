## Why

[dialekt](https://github.com/tunnel49/dialekt) is written in Rust, and the factory builds it in a sandbox with Rust's tools. But its
three reviewers run in the image for Go, where `cargo` is missing. So they guess what Rust's tests and linter would say, and wrong
guesses have blocked a pull request: a `block` or `soon` finding stays as an open thread until somebody has dealt with it. With the
tools and the packages in their copy, they can try it.

Task: [loom#1246](https://github.com/tunnel49/loom/issues/1246), part of [loom#1236](https://github.com/tunnel49/loom/issues/1236).

## What Changes

- Every review of a commit in dialekt runs in the sandbox `rust`, whichever of the flows `build`, `fix` and `review` starts it. The
  repository decides, and neither `## Code` nor a named build workflow does: a Task without `## Code` counts as Go, and `fix` ignores
  a named workflow, so going by those would miss some reviews.
- `review`, `review-general` and `review-with-history` each get a second definition, for that sandbox. It differs from the first only in
  `image: agent-image-rust` and `packages: cargo`.
- The reviewer's comment links the definition that the review ran with.

What follows from it:

- When dialekt's Rust packages can't be fetched for a commit, for example because `Cargo.lock` doesn't fit, its reviews fail in the
  job `prepare`, before the agent starts, and the run page says why. Today such a commit is reviewed without Rust's tools.
- The image for Rust has no Go, and a definition gets one kind of package. So a reviewer of dialekt can still read the Go code there,
  but no longer run it.

## Limits to hold to

- Reviews in loom, loom-e2e and any later repository but dialekt keep their image, Go modules, files and instructions. The three
  definitions they use don't change.
- A review keeps its Step's name everywhere: on the run page, in Temporal, in Grafana, and in the title of its run.
- `review-general` and `review-with-history` are Steps of their own, and not `review` in a sandbox `general` or `with-history`. What
  tells a reviewer from a definition for a sandbox must not mix these up.
- The flows run the same Activities in the same order, and the one that finds the reviewers still gives their names. So a flow that is
  open in Temporal when this is merged can go on.
- No file in `.github/` changes. `sandbox.yaml` and `finalize.yaml` take the input `sandbox` already. The part of `finalize` that
  checks the findings gets it as `SANDBOX`. The part that comments them doesn't: it knows only what the first part left in
  `review-findings.json`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `change-build`
- `agent-sandbox`
- `step-result`

## Impact

- `build/`, `config/sandbox/`, `internal/finalize`, tests in `internal/act` and `internal/definition`, and the pages in `docs/`.
- The image for Rust stays as it is. It has Rust 1.100.0, and dialekt's `rust-toolchain.toml` names 1.100.1, which its ci uses. So the
  linter can still judge a line differently than ci does. Keeping the two the same isn't part of this.
- A reviewer can't build for WebAssembly, as dialekt's ci does: the image has no such target.
- `internal/prepare/cargotest` stands in for Cargo where the job `prepare` is tested. Tests that start the agent's container skip
  themselves in the sandbox of the agent that builds this, and run in ci. Such a task is done when its test is written and compiles, and
  the agent's report says that it hasn't run.

By hand, after the merge:

- Start the flow `review` for a commit in dialekt. It has three runs, each in the image for Rust. No log has `cargo: command not found`,
  and in the log of one that ran them, `cargo test` and `cargo clippy` came to their end on dialekt's code.
- Start it for a commit in loom. The same three reviewers run in the image for Go.
