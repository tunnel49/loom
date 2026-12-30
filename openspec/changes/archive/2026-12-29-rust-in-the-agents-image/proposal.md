## Why

We want the factory to build [dialekt](https://github.com/tunnel49/dialekt), which is written in Rust. The image in which the
factory's agents work has no Rust, and no C compiler, which Rust needs to link a program. So no agent can build or test a
change there. An image is published only once it is on `main`, so it has to be there before a step can work in Rust.

Task: [loom#846](https://github.com/tunnel49/loom/issues/846), part of
[loom#284](https://github.com/tunnel49/loom/issues/284). It comes after the change `workflows-pick-their-tasks`
([loom#855](https://github.com/tunnel49/loom/issues/855)), with which a sandbox's definition can name its image.

## What Changes

- `images/agent/Containerfile` gets a second target, `rust`: an image for Rust, beside today's, which is the one for Go.
- That image has Rust 1.100.0 with Cargo, `clippy` and `rustfmt`, and a C compiler and C library to link with. It has Claude
  Code, git, `openspec` and `jq` as today's has.
- Cargo builds there without a network. It takes packages of crates.io from the workspace's folder `vendor/`, and puts what
  it builds outside the workspace.
- The image for Go stays as it is, so work in Go downloads none of this.

## What the image is made of

An image made this way ran the tests of dialekt's workspace, `clippy`, `rustfmt` and `openspec` on 2026-12-29, without a
network and with a read-only root.

- **Rust is Rust's own archive,** in a build stage of its own:
  `https://static.rust-lang.org/dist/rust-1.100.0-x86_64-unknown-linux-gnu.tar.xz`, with the SHA-256
  `98ee6bec240e1cfe944f17e7092412dc5ef6e008484bb668c6936d35a7d15acd`. The stage checks the hash and the architecture in a
  `RUN`, as the stage for `jq` does, and its address is an argument for the same reason. Then it runs `tar -xJf …
  --strip-components=1` and `install.sh --prefix=/usr/local/rust --disable-ldconfig
  --components=rustc,cargo,clippy-preview,rustfmt-preview,rust-std-x86_64-unknown-linux-gnu`. Only `/usr/local/rust` is
  copied into the image, and its `bin` is on the `PATH`.
- **No `rustup`, and not the official Rust image.** That image has neither `clippy` nor `rustfmt`, and `rustup` would
  download them, or another Rust, outside what is pinned.
- **Claude Code, `openspec` and `jq`** are copied from the same stages as in the image for Go, and the user is the same.
- **What this image and the stage for Rust are built on** is
  `docker.io/library/buildpack-deps:trixie@sha256:9ee2912b56201d736f585ef31f2ded84cd003b072c500d771d754d02c7f66dcc`. It has
  git, `gcc`, the C library and `xz`.
- **Cargo's settings are in the image, in `/.cargo/config.toml`,** which Cargo finds from any folder. They replace the
  source `crates-io` with the folder `/workspace/vendor`. They can't be in `/home/agent`, which is empty at each start.
- **The image's environment** has `CARGO_NET_OFFLINE=true` and `CARGO_TARGET_DIR=/home/agent/target`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "The agent builds and tests Rust itself", "What Cargo builds stays out of the workspace" and "The
  image for Rust has the Rust that loom pins". "The agent builds and tests Go itself" and "The tests in build/ find Temporal's
  server in the agent's container" now hold in the image for Go.

## Impact

- `images/agent/Containerfile`, tests in `internal/container`, and `docs/sandbox.md`.
- The image for Go stays the last stage of the Containerfile, since the workflow builds without naming a target.
- `internal/finalize` reads the `FROM` line of the node stage in the Containerfile, so that line stays as it is.
- The tests that build and run the image need a network, Podman and gVisor. They skip themselves in the sandbox of the
  agent that builds this change, and first run in ci on its pull request. That agent's report says so.
- For those tests, about Cargo:
  - It writes `Cargo.lock` anew when it is missing or isn't word for word what Cargo itself would write, its first two
    comment lines included. It fails where the agent can't write the workspace's root.
  - A package in `vendor/<name>/` needs a `.cargo-checksum.json` beside its `Cargo.toml`, as
    `{"files":{},"package":"<64 hex digits>"}`, with the same digits as that package's `checksum` in `Cargo.lock`. Cargo
    compares the two, so a small package made up for the test will do.
- After the merge, by hand: the workflow publishes the image as `ghcr.io/tunnel49/loom/agent-rust`, and a pull request puts
  its digest in `config/sandbox/agent-image-rust`. Nothing uses it before
  [loom#845](https://github.com/tunnel49/loom/issues/845) is built.
- Not in this change: getting a repository's packages into `vendor/`, and the files that a step opens in a Rust repository
  (both loom#845). Rust's target for WebAssembly isn't in the image: dialekt's own ci builds that file.
