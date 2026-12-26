## Why

[dialekt](https://github.com/tunnel49/dialekt) is written in Rust. The image in which the factory's agents work has no
Rust, and no C compiler, which Rust needs to link a program. So no agent can build or test a change there. The image is
published only once it is on `main`, so it has to have Rust before a step can work on such a repository.

Task: [loom#846](https://github.com/tunnel49/loom/issues/846), part of
[loom#284](https://github.com/tunnel49/loom/issues/284). It is the first half of what
[loom#845](https://github.com/tunnel49/loom/issues/845) needs.

## What Changes

- The agent's image has Rust 1.100.0 with Cargo, `clippy` and `rustfmt`, and a C compiler and C library to link with.
- Cargo builds there without a network. It takes packages of crates.io from the workspace's folder `vendor/`, and puts what
  it builds outside the workspace.
- Go works as before. It would start to use the C compiler by itself, so the image turns that off.

## What the image is made of

An image made this way ran the tests of dialekt's workspace, `clippy` and `rustfmt` on 2026-12-26, with the settings of the
agent's container. `CGO_ENABLED=0` came later and wasn't part of that.

- **Rust is Rust's own archive, checked against a hash in `images/agent/Containerfile`,** in a build stage of its own:
  `https://static.rust-lang.org/dist/rust-1.100.0-<arch>-unknown-linux-gnu.tar.xz`, with the SHA-256
  - x86_64: `98ee6bec240e1cfe944f17e7092412dc5ef6e008484bb668c6936d35a7d15acd`
  - aarch64: `a21f6a21818df07c1e2e7addb570af5444b3fa9dd61e3a207f4fb1c5a5e665c9`

  The stage runs `curl -fsSLo`, `sha256sum -c`, `tar -xJf … --strip-components=1` and then `install.sh
  --prefix=/usr/local/rust --disable-ldconfig
  --components=rustc,cargo,clippy-preview,rustfmt-preview,rust-std-<arch>-unknown-linux-gnu`. The build fails when the hash
  is another one, and on any other architecture. Only `/usr/local/rust` is copied into the image, and its `bin` is on the
  `PATH`.
- **The hash is checked in a `RUN`,** not with `ADD --checksum`, which Podman on GitHub's runner may not know (4.9.3
  doesn't).
- **No `rustup`, and not the official Rust image.** That image has neither `clippy` nor `rustfmt`, and `rustup` would
  download them, or another Rust, outside what is pinned.
- **The base of the image and of the stage for Rust** is
  `docker.io/library/buildpack-deps:trixie@sha256:9ee2912b56201d736f585ef31f2ded84cd003b072c500d771d754d02c7f66dcc`, in
  place of `trixie-scm`. It has git as before, and `gcc`, the C library and `xz` too. Nothing is installed with `apt-get`,
  which wouldn't be pinned.
- **Cargo's settings are in the image, in `/.cargo/config.toml`,** which Cargo finds from any folder. They replace the
  source `crates-io` with the folder `/workspace/vendor`. They can't be in `/home/agent`, which is empty at each start.
- **The image's environment** has `CARGO_NET_OFFLINE=true`, `CARGO_TARGET_DIR=/home/agent/target` and `CGO_ENABLED=0`, beside
  `GOTOOLCHAIN=local`, which stays.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirements "The agent builds and tests Rust itself", "What Cargo builds stays out of the
  workspace" and "Go does without the image's C compiler".

## Impact

- `images/agent/`, tests in `internal/container`, and `docs/sandbox.md`. The settings of the agent's container stay as they
  are.
- `internal/patch` and the tests of `internal/modelproxy` use `trixie-scm` too, and keep it. `internal/finalize` reads the
  `FROM` line of the node stage in the Containerfile, so that line stays as it is.
- **The tests that build and run the image need a network, Podman and gVisor.** They skip themselves in the sandbox of the
  agent that builds this change, and first run in ci on its pull request. That agent's report says so.
- For those tests, about Cargo:
  - Cargo writes `Cargo.lock` anew when it is missing or isn't word for word what Cargo itself would write, its first two
    comment lines included. It fails where the agent can't write the workspace's root.
  - A package in `vendor/<name>/` needs a `.cargo-checksum.json` beside its `Cargo.toml`, as
    `{"files":{},"package":"<64 hex digits>"}`, with the same digits as that package's `checksum` in `Cargo.lock`. Cargo
    compares the two, so a small package made up for the test will do.
- ci runs on x86_64 only, so nothing there tries the archive for aarch64.
- The image grows by about 440 MB packed, for every step in every repository. If ci's job `go` or the workflow that publishes
  the image then takes longer than its 15 minutes, a person raises that limit: the agent can't change workflows.
- **After the merge,** `main` publishes the image, and a pull request of its own puts its digest in
  `config/sandbox/agent-image`. Until then the agents work in the image they have now.
- Not in this change: getting a repository's packages into `vendor/`, and the files that a step opens in a Rust repository
  ([loom#845](https://github.com/tunnel49/loom/issues/845)). The second container that `docs/sandbox.md` calls `run-tests`,
  which no step uses yet, has another home folder and isn't prepared for Cargo.
