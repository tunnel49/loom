## Why

[dialekt](https://github.com/tunnel49/dialekt) is written in Rust, and the factory builds it in a sandbox with Rust's tools. But its
three reviewers run in the image for Go, where `cargo` is missing. So they guess what Rust's tests and linter would say, and wrong
guesses have blocked a pull request: a `block` or `soon` finding stays as an open thread until somebody has dealt with it. With the
tools and the packages in their copy, they can try it.

Task: [loom#1246](https://github.com/tunnel49/loom/issues/1246), part of [loom#1236](https://github.com/tunnel49/loom/issues/1236).

## What Changes

- A review runs in the sandbox that the code was written in: after a build in the one of the build's workflow, and after a fix in the
  one that the step `fix` ran in. dialekt is built with the workflow `rust`, so its reviewers get Rust's tools. loom needs no list of
  repositories for this, and Go code in dialekt is reviewed with Go's tools when it is built with the workflow `go`.
- The flow `review`, which a person starts for one commit, goes by `## Code` in the issue, as the flow `fix` does.
- `review`, `review-general` and `review-with-history` each get a second definition, for that sandbox. It differs from the first only in
  `image: agent-image-rust` and `packages: cargo`.
- The reviewer's comment links the definition that the review ran with.

What follows from it:

- When the Rust packages can't be fetched for a commit, for example because `Cargo.lock` doesn't fit, its reviews fail in the
  job `prepare`, before the agent starts, and the run page says why. Today such a commit is reviewed without Rust's tools.
- A fix still goes by `## Code`, so for a Task without it, a fix and its reviews get Go's tools, as today.
  [loom#1187](https://github.com/tunnel49/loom/issues/1187) changes that for the fix, and the reviews then follow without more work.

## Limits to hold to

- Reviews of code that was written in no sandbox, as all of loom's is, keep their image, Go modules, files and instructions. The three
  definitions they use don't change.
- A review keeps its Step's name everywhere: on the run page, in Temporal, in Grafana, and in the title of its run.
- `review-general` and `review-with-history` are Steps of their own, and not `review` in a sandbox `general` or `with-history`. What
  tells a reviewer from a definition for a sandbox must not mix these up.
- The flows `build`, `task` and `fix` run the same Activities in the same order, and the one that finds the reviewers still gives
  their names. So one that is open in Temporal when this is merged can go on. The flow `review` reads the issue first now. It is
  started by hand, so this is merged while none is open.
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

- The next build in dialekt with the workflow `rust` has three reviews, each in the image for Rust. No log has `cargo: command not found`,
  and in the log of one that ran them, `cargo test` and `cargo clippy` came to their end on dialekt's code.
- The next build in loom has the same three, in the image for Go.
