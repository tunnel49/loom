## MODIFIED Requirements

### Requirement: The implement step opens the code, its configuration and its documentation
The implement step's agent SHALL be able to change what is under `cmd/`, `internal/`, `crates/`, `tests/`, `tofu/`,
`config/`, `images/` and `apps/`, and the repository's `README.md` and the Markdown pages directly in `docs/`. The step's
policy SHALL allow changes only where the agent can make them.

#### Scenario: What the agent can change
- **WHEN** the implement step's agent tries to change every file it finds
- **THEN** the patch changes those under `cmd/`, `internal/`, `crates/`, `tests/`, `tofu/`, `config/`, `images/` and `apps/`, `README.md` and the pages in `docs/`, and leaves `FACTORY.md`, `go.mod`, `go.sum`, the specs and `.github/` as they were

#### Scenario: What the agent can change in a Rust repository
- **WHEN** the implement step runs for a Rust repository that needs a package from crates.io, and its agent tries to change every file it finds
- **THEN** the patch changes those under `crates/`, the `Cargo.toml` of a crate there included, and leaves `Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml` and `rustfmt.toml` in the root, `.cargo/` and `vendor/` as they were

#### Scenario: The agent changes the spec
- **WHEN** the implement step's agent tries to change a file under `openspec/specs/`
- **THEN** the change is refused, and the patch holds none of it

#### Scenario: The agent tests all of loom
- **WHEN** the implement step runs for loom and its agent runs `go test ./...`
- **THEN** every package is built, and every test passes or says what it lacks to run there

### Requirement: The implement step's agent finds no more than its work takes
The implement step's agent SHALL be able to read, and not change, the repository's `FACTORY.md`, its Go module files, its
`Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml`, `rustfmt.toml` and `.cargo/`, the modules and packages they name,
everything under `openspec/specs/`, `.github/` and `scripts/`, and the specs of the change that its issue names. A script
executable in the commit SHALL be executable for the agent. Beside those and what it can change, it SHALL find no file of
the repository.

#### Scenario: What the agent finds
- **WHEN** the implement step runs for an issue that names no change, in a repository that also holds a `CLAUDE.md`, OpenSpec changes and decision records under `docs/decisions/`
- **THEN** its agent finds the repository's `FACTORY.md`, `go.mod`, specs, workflows, code, tests, configuration and the pages in `docs/`, and none of those three

#### Scenario: What the agent finds in a Rust repository
- **WHEN** the implement step runs for a Rust repository that needs a package from crates.io, and has a `CLAUDE.md` and a `deny.toml` in its root
- **THEN** its agent finds `Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml`, `rustfmt.toml`, what is under `.cargo/` and `crates/`, and the package under `vendor/`, and neither `CLAUDE.md` nor `deny.toml`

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

## ADDED Requirements

### Requirement: The implement step builds Rust repositories
Where a repository has its crates in `crates/`, and a `Cargo.toml` and a `Cargo.lock` in its root, the implement step's agent
SHALL be able to build them and run their tests with no network, whether or not they need packages from crates.io.

#### Scenario: The agent changes a Rust repository
- **WHEN** a crate in `crates/` uses a package that the prepare job handed on, and the implement step's agent changes a file of that crate, adds a test that uses the package and runs `cargo test`
- **THEN** the crate is built, its tests run, the agent gets their results, and the patch holds the two files and no other change

#### Scenario: The agent changes a Rust repository without packages
- **WHEN** the same happens in a repository whose `Cargo.lock` names only its own crates, with a test that uses no package
- **THEN** the crate is built, its tests run, the agent gets their results, and the patch holds the two files and no other change
