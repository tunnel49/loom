## ADDED Requirements

### Requirement: The agent builds and tests Rust itself
The agent SHALL be able to build, test, lint and format a Rust workspace in its own container with `cargo`, from a cold
start and with no network. Packages of crates.io SHALL come from the folder `vendor/` at the workspace's root. The Rust
that runs SHALL be the image's.

#### Scenario: A Rust workspace without other packages
- **WHEN** the agent runs `cargo test` in a Rust workspace of two packages, one of which uses the other, that needs no package from outside and has no `vendor/`
- **THEN** both are built, their tests run, and the agent gets the results

#### Scenario: A Rust workspace with packages in vendor/
- **WHEN** the agent runs `cargo test` in a Rust workspace that uses a package of crates.io, which is in `vendor/`
- **THEN** both are built, the tests run, and the agent gets their results

#### Scenario: The agent lints Rust code
- **WHEN** the agent runs `cargo clippy` in a workspace with a package in `vendor/`, whose own code has something that only `clippy` warns about
- **THEN** the agent gets that warning

#### Scenario: The agent checks the format of Rust code
- **WHEN** the agent runs `cargo fmt --check` in a workspace with a package in `vendor/`, once with its own code formatted and once not
- **THEN** the command succeeds the first time, and the second time it fails and shows what would change

#### Scenario: A workspace that names another Rust
- **WHEN** the agent runs `cargo test` in a workspace whose `rust-toolchain.toml` names a newer Rust than the image's
- **THEN** the tests run with the image's Rust, and nothing is downloaded

### Requirement: What Cargo builds stays out of the workspace
Cargo SHALL put what it builds in the agent's home folder and not in the workspace, so that none of it can reach the
patch.

#### Scenario: A build where the agent can write
- **WHEN** the agent runs `cargo test` in a Rust workspace that has its `Cargo.lock` and in which the agent may change everything
- **THEN** the tests run, and the workspace holds the same files as before

### Requirement: Steps in a Rust repository run in the image for Rust
A step whose target commit has a `Cargo.toml` in its root, and no other language's file there, SHALL run in the image for
Rust that is recorded on loom's `main`. When none is recorded, the step SHALL fail before an agent starts.

#### Scenario: A step in a Rust repository
- **WHEN** a step runs on a commit that has a `Cargo.toml` in its root and no `go.mod`
- **THEN** the act job checks and pulls the image for Rust, and the agent works in it

#### Scenario: No image for Rust yet
- **WHEN** a step runs on such a commit, and no image for Rust is recorded on loom's `main`
- **THEN** the job fails without pulling an image, and says that there is no image for Rust
