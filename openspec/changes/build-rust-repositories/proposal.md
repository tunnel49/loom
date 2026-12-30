## Why

The factory can build Go repositories only. [dialekt](https://github.com/tunnel49/dialekt) is written in Rust, and the step
`implement` can do nothing there: it doesn't open a Rust repository's files, and nothing fetches Rust packages for an agent
that has no network.

Task: [loom#845](https://github.com/tunnel49/loom/issues/845), part of
[loom#284](https://github.com/tunnel49/loom/issues/284).

## What Changes

- A sandbox `rust` for the steps `implement` and `fix`: the definitions `config/sandbox/implement-rust.yaml` and
  `fix-rust.yaml`. They name the image for Rust. They open `crates/` and `dialekt/` for change, and `Cargo.toml`,
  `Cargo.lock`, `rust-toolchain.toml` and `rustfmt.toml` in the root, `.cargo/` and `vendor/` for reading.
- A build workflow `rust`, which takes the Tasks that say `rust` under `## Code`, and builds them in that sandbox. It is an entry
  in `config/build-workflows.yaml`.
- A definition can ask for the packages that the `Cargo.lock` in the root names, with `packages: cargo`. The prepare job then
  hands them on in `vendor/`, in place of the modules of a `go.mod`. They come from crates.io alone.

Every other definition stays as it is, and so does all work in Go. Whatever is only for Rust is in the two new definitions and
in the image they name, but for the code that fetches the packages.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-artifacts`: adds "The Rust packages a commit needs come with it" and "A commit doesn't decide how its Rust packages
  are fetched", and modifies "The Go modules a commit needs come with it".
- `change-build`: adds "Rust has a build workflow".
- `implement-step`: adds "The sandbox rust opens a Rust repository's files" and "The implement step builds Rust
  repositories".
- `fix-step`: modifies "The fix step can change what the implement step can", which now holds in each sandbox.

## Impact

- `internal/definition`, `internal/prepare`, `internal/workspace`, `config/sandbox/implement-rust.yaml`,
  `config/sandbox/fix-rust.yaml`, `config/build-workflows.yaml` and `docs/sandbox.md`.

Before this is built:

- [loom#855](https://github.com/tunnel49/loom/issues/855), with which a build workflow picks its Tasks, is merged.
- [loom#846](https://github.com/tunnel49/loom/issues/846) and the pull request that puts its digest in
  `config/sandbox/agent-image-rust` are merged. The image has Rust, and its own settings make Cargo take the packages of crates.io from `/workspace/vendor`. This change leaves the image as it is.

The definitions:

- `implement-rust.yaml` and `fix-rust.yaml` have the instructions, the rule for the task list and the answers of
  `implement.yaml` and `fix.yaml`, but for the sentence on Go's tests. `implement-rust.yaml` has no `test-folders`, since those
  run Go's tests. Beside the files above they open `FACTORY.md`, `openspec/specs/` and `.github/` for reading, and `tests/`,
  `README.md`, the pages in `docs/` and the file `release/version` for change.
- With these files alone, without a network and in an image made as loom#846 says, all of dialekt's tests, `clippy` and
  `rustfmt` passed on 2026-12-29. Two of its tests read `openspec/specs/`. Its `release/version` is the number that a change
  raises when it adds something for those who use dialekt.
- Both have `image: agent-image-rust` and `packages: cargo`.

How the packages are fetched:

- Go and Cargo both fill `vendor/` in the root, and each removes what the other put there. So a definition gets one or the
  other: with `packages: cargo` Cargo's, and without it Go's modules, as today. A repository can then hold both Go and Rust.
- The prepare job runs outside the sandbox, on GitHub's runner, with the Cargo that is installed there. Cargo reads
  `.cargo/config.toml` from the folder it is started in and those above it, and `rustup` downloads the toolchain that a
  `rust-toolchain.toml` there names. Started from an empty folder outside the commit, with `RUSTUP_TOOLCHAIN` set, it read
  neither. This is the command, and it gets all 17 packages of dialekt:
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
- A repository can need no package at all. Then there is no `vendor/`, and Cargo doesn't look for it.
- The tests use a stand-in for Cargo in the prepare job, and never crates.io. Those that run the agent's container need
  gVisor and Podman, so they skip themselves in the agent's sandbox and run in ci.

What follows from it:

- The reviews and `propose` get no Rust packages, since their image has no Rust. They read a change in Rust and can't run its
  tests. The building agent and ci do.
- A new package is added by hand first, as with Go. `Cargo.lock` lists the repository's own crates and what each one needs
  too. So a new crate, or a crate that begins to use another one of the repository, also takes a `Cargo.lock` that a person
  has brought up to date first. The agent can't change that file.

Not here:

- A `Cargo.lock` in another folder than the root.
- Running the Rust tests by themselves when the agent says that it is done, as Go's are.

By hand, after this: build a Task in dialekt that says `rust` under `## Code`, and see in its log that the agent ran that
repository's tests. No test here fetches from crates.io for real.
