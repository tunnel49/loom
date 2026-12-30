## ADDED Requirements

### Requirement: The sandbox rust opens a Rust repository's files
In the sandbox `rust`, the implement step's agent SHALL be able to change what is under `crates/`, `dialekt/` and `tests/`,
`README.md`, `release/version` and the Markdown pages directly in `docs/`. It SHALL be able to read, and not change, `FACTORY.md`, `Cargo.toml`, `Cargo.lock`,
`rust-toolchain.toml`, `rustfmt.toml`, `.cargo/`, the packages they name, `openspec/specs/`, `.github/`, and the specs of the
change that its issue names. It SHALL find no other file of the repository.

#### Scenario: What the agent can change in a Rust repository
- **WHEN** the implement step runs in the sandbox `rust` for a repository that needs a package from crates.io, and its agent tries to change every file it finds
- **THEN** the patch changes those under `crates/` and `dialekt/`, the `Cargo.toml` of a crate included, and `release/version`, and leaves `Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml` and `rustfmt.toml` in the root, `.cargo/` and `vendor/` as they were

#### Scenario: What the agent finds in a Rust repository
- **WHEN** the implement step runs in the sandbox `rust` for a repository that needs a package from crates.io, and has a `CLAUDE.md` and a `deny.toml` in its root and a `release/main.go`
- **THEN** its agent finds `Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml`, `rustfmt.toml`, what is under `.cargo/`, `crates/` and `dialekt/`, and the package under `vendor/`, and none of those three

### Requirement: The implement step builds Rust repositories
Where a repository has its crates in `crates/`, and a `Cargo.toml` and a `Cargo.lock` in its root, the implement step's agent
in the sandbox `rust` SHALL be able to build them and run their tests with no network, whether or not they need packages from crates.io.

#### Scenario: The agent changes a Rust repository
- **WHEN** a crate in `crates/` uses a package that the prepare job handed on, and the implement step's agent changes a file of that crate, adds a test that uses the package and runs `cargo test`
- **THEN** the crate is built, its tests run, the agent gets their results, and the patch holds the two files and no other change

#### Scenario: The agent changes a Rust repository without packages
- **WHEN** the same happens in a repository whose `Cargo.lock` names only its own crates, with a test that uses no package
- **THEN** the crate is built, its tests run, the agent gets their results, and the patch holds the two files and no other change
