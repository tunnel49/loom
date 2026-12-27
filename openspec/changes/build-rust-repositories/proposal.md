## Why

The factory can build Go repositories only. [dialekt](https://github.com/tunnel49/dialekt) is written in Rust, and the step
`implement` can do nothing there: it doesn't open a Rust repository's files, and nothing fetches Rust packages for an agent
that has no network.

Task: [loom#845](https://github.com/tunnel49/loom/issues/845), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- For work in Rust, the prepare job hands on the packages that the `Cargo.lock` in the root names, in `vendor/`, as it does
  with the modules of a `go.mod`. They come from crates.io alone.
- It fetches packages only for the language of the step's Task. So a repository can have Go and Rust side by side.
- The steps `implement` and `fix` open `crates/` for change, and `Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml` and
  `rustfmt.toml` in the root, `.cargo/` and `vendor/` for reading.

A Go repository is built as before.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-artifacts`: adds "The Rust packages a commit needs come with it" and "A commit doesn't decide how its Rust packages
  are fetched", and modifies "The Go modules a commit needs come with it", which now holds for work in Go.
- `implement-step`: modifies "The implement step opens the code, its configuration and its documentation" and "The implement
  step's agent finds no more than its work takes", and adds "The implement step builds Rust repositories". `fix-step` stays as
  it is: it already says that `fix` opens and allows the same as `implement`.

## Impact

- `internal/prepare`, `internal/workspace`, `config/sandbox/implement.yaml`, `config/sandbox/fix.yaml` and `docs/sandbox.md`.

Before this is built:

- [loom#855](https://github.com/tunnel49/loom/issues/855), which finds the language of a step, is merged.
- [loom#846](https://github.com/tunnel49/loom/issues/846) and the pull request that starts using its image are merged. The
  image has Rust, and its own settings make Cargo take the packages of crates.io from `/workspace/vendor`. They also have to
  make Cargo build outside `/workspace`: the agent can't add a folder `target/` to the root. This change leaves the image as
  it is.

How the packages are fetched:

- Go and Cargo both fill `vendor/` in the root, and each removes what the other put there. The prepare job knows the language
  of the step already (the change `an-image-for-each-language`, spec `agent-sandbox`), so it fetches for that one alone. A
  step that runs in the default image because the root tells several languages, or none, fetches nothing.
- The prepare job runs outside the sandbox, on GitHub's runner, with the Cargo that is installed there. Cargo reads
  `.cargo/config.toml` from the folder it is started in and those above it, and `rustup` downloads the toolchain that a
  `rust-toolchain.toml` there names. Started from an empty folder outside the commit, with `RUSTUP_TOOLCHAIN` set, it read
  neither. This got all 14 packages of dialekt's trial version:
  `cargo vendor --locked --manifest-path <commit>/Cargo.toml <commit>/vendor`. `RUSTUP_TOOLCHAIN` is `stable`, the runner's
  own.
- Cargo checks each package against its hash in `Cargo.lock`. A package from a git address has no hash there, so the prepare
  job reads the sources in `Cargo.lock` before it starts Cargo. Cargo writes them one to a line. Crates.io is
  `source = "registry+https://github.com/rust-lang/crates.io-index"`, and the repository's own crates have no such line. Loom
  has no module that reads TOML, and the agent can't add one. TOML has other ways to write the same source, and Cargo 1.97.0
  fetched from a git address written in one of them. So the job lets through only the kinds of lines that Cargo itself writes
  in a `Cargo.lock`, and stops at any other.
- `cargo vendor` follows a `vendor` that is a link: it writes where the link points, and deletes what was there. So the job
  first removes what the commit has at `vendor`, the link itself and not what it points to.
- The workspace never holds a file named like a secret (`*.pem`, `*.key`, `.env` and the others in `internal/workspace`), and
  Cargo checks every file of a package. A package with such a file would therefore fail in the agent's hands without a clear
  reason. So the prepare job stops and names the file. The commit's own files of that kind are left out as before.
- A repository can need no package at all, as dialekt today. Then there is no `vendor/`, and Cargo doesn't look for it.
- The tests use a stand-in for Cargo in the prepare job, and never crates.io. Those that run the agent's container need
  gVisor and Podman, so they skip themselves in the agent's sandbox and run in ci.

What follows from it:

- Every step that opens the whole repository, such as the reviews and `propose`, gets the packages too, as it gets Go's
  modules, and stops when they can't be had.
- A new package is added by hand first, as with Go. `Cargo.lock` lists the repository's own crates and what each one needs
  too. So a new crate, or a crate that begins to use another one of the repository, also takes a `Cargo.lock` that a person
  has brought up to date first. The agent can't change that file.

Not here:

- A `Cargo.lock` in another folder than the root.

By hand, after this: start the step `implement` on an issue in dialekt, and see in its log that the agent ran that
repository's tests. No test here fetches from crates.io for real.
