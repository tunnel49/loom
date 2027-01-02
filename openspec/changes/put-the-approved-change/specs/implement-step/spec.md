## MODIFIED Requirements

### Requirement: The implement step's agent finds no more than its work takes
The implement step's agent SHALL be able to read, and not change, the repository's `FACTORY.md`, its Go module files
and the modules they name, everything under `openspec/specs/`, `.github/` and `scripts/`, everything under `dialekt/` but its
`README.md` files, and the specs of the change that its issue names. A script that is executable in the commit SHALL be executable for the agent. Beside those and what
it can change, it SHALL find no file of the repository.

#### Scenario: What the agent finds
- **WHEN** the implement step runs for an issue that names no change, in a repository that also holds a `CLAUDE.md`, OpenSpec changes and decision records under `docs/decisions/`
- **THEN** its agent finds the repository's `FACTORY.md`, `go.mod`, specs, workflows, code, tests, configuration and the pages in `docs/`, and none of those three

#### Scenario: What the agent finds of its change
- **WHEN** the implement step runs for an issue that names a change, in a repository that holds that change with its design, and another change
- **THEN** its agent finds the specs and the task list of the change it builds beside what it finds otherwise, and neither the change's proposal and design as files nor the other change

#### Scenario: The agent finds the setup scripts
- **WHEN** the implement step runs for a repository that holds `scripts/repo-setup.sh`, which is executable, and `scripts/lib/plan.sh`, which isn't
- **THEN** its agent finds both as the commit has them, and only the first is executable

#### Scenario: The agent changes a setup script
- **WHEN** the implement step's agent tries to change `scripts/repo-setup.sh` and to add `scripts/new.sh`
- **THEN** both are refused, and the patch holds neither

#### Scenario: A patch that changes a setup script
- **WHEN** a patch of the implement step changes `scripts/repo-setup.sh` beside a file under `internal/`
- **THEN** the step fails, nothing is pushed, and the run page names `scripts/repo-setup.sh` and not the other file

#### Scenario: The agent changes a file in dialekt/
- **WHEN** the implement step runs in no sandbox for a Go repository that holds `dialekt/spec/count.feature` and `dialekt/dsl/count.yaml`, and its agent tries to change both and to add `dialekt/new.feature`
- **THEN** the agent finds the two files as the commit has them, all three are refused, and the patch holds none of them

### Requirement: The sandbox rust opens a Rust repository's files
In the sandbox `rust`, the implement step's agent SHALL be able to change `crates/`, `tests/`, `README.md`,
each `README.md` in `dialekt/`, `release/version` and the Markdown pages directly in `docs/`. It SHALL only read the rest of `dialekt/`,
`FACTORY.md`, `Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml`, `rustfmt.toml`, `.cargo/`, the packages they name,
`openspec/specs/`, `.github/`, and the specs of the change that its issue names. It SHALL find no other file.

#### Scenario: What the agent can change in a Rust repository
- **WHEN** the implement step runs in the sandbox `rust` for a repository that needs a package from crates.io, and its agent tries to change every file it finds
- **THEN** the patch changes those under `crates/`, the `Cargo.toml` of a crate included, each `README.md` in `dialekt/`, and `release/version`, and leaves `Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml` and `rustfmt.toml` in the root, the rest of `dialekt/`, `.cargo/` and `vendor/` as they were

#### Scenario: What the agent finds in a Rust repository
- **WHEN** the implement step runs in the sandbox `rust` for a repository that needs a package from crates.io, and has a `CLAUDE.md` and a `deny.toml` in its root and a `release/main.go`
- **THEN** its agent finds `Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml`, `rustfmt.toml`, what is under `.cargo/`, `crates/` and `dialekt/`, and the package under `vendor/`, and none of those three
