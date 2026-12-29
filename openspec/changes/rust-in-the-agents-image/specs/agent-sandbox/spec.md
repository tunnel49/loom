## ADDED Requirements

### Requirement: The agent builds and tests Rust itself
In the image for Rust, the agent SHALL be able to build, test, lint and format a Rust workspace in its own container with `cargo`, from a cold
start and with no network. Packages of crates.io SHALL come from the folder `vendor/` at the workspace's root. The Rust
that runs SHALL be the image's. `git`, `openspec` and `jq` SHALL be on the `PATH` there too.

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

#### Scenario: The other tools in the image for Rust
- **WHEN** the agent runs `git`, `jq` and `openspec validate --all --strict` in the image for Rust, with all of loom's `openspec/` folder in the workspace
- **THEN** each of them succeeds

### Requirement: What Cargo builds stays out of the workspace
Cargo SHALL put what it builds in the agent's home folder and not in the workspace, so that none of it can reach the
patch.

#### Scenario: A build where the agent can write
- **WHEN** the agent runs `cargo test` in a Rust workspace that has its `Cargo.lock` and in which the agent may change everything
- **THEN** the tests run, and the workspace holds the same files as before

### Requirement: The image for Rust has the Rust that loom pins
The image for Rust SHALL be built only with the archive of Rust whose SHA-256 loom pins.

#### Scenario: Another file in the place of Rust
- **WHEN** the image for Rust is built, and the file that the build gets as Rust's archive has another SHA-256 than the pinned one
- **THEN** the build fails, and there is no image

## MODIFIED Requirements

### Requirement: The agent builds and tests Go itself
In the image for Go, the agent SHALL be able to build, run and test a Go module in its own container, from a cold start
and with no network, also one that needs other modules or whose tests run git.

#### Scenario: The agent tests a Go module
- **WHEN** the agent runs `go test` in its workspace on a module that uses only the standard library, one of whose tests starts a local server
- **THEN** the module is built, its tests run, and the agent gets their results

#### Scenario: The agent runs a Go program twice
- **WHEN** the agent runs the module's program with `go run`, and then again
- **THEN** the program runs both times

#### Scenario: A Go module that needs another module
- **WHEN** the agent runs `go test` on a module that uses another one, which the prepare job handed on
- **THEN** both are built, the tests run, and the agent gets their results

#### Scenario: A test that runs git
- **WHEN** the agent runs a test that makes a git repository in a temporary folder and commits to it
- **THEN** the test passes

#### Scenario: git at the workspace's root
- **WHEN** the agent runs `git init` at the root of its workspace, which the step's definition doesn't make writable
- **THEN** it is refused, and the patch is made as if it hadn't tried

### Requirement: The tests in build/ find Temporal's server in the agent's container
The image for Go SHALL hold Temporal's local server, and `LOOM_TEMPORAL` SHALL name its program in the container of every agent that works in it.
There, from a cold start and with no network but the container's own localhost, each test in loom's `build/` SHALL have the same result as in
ci. `go test -timeout 5m ./...` in `build/` SHALL end there without reaching its time limit.

#### Scenario: Loom's tests in build/ in the agent's container
- **WHEN** `go test -timeout 5m ./...` runs in `build/` in the agent's container under gVisor, with loom's repository in the workspace as the Step `implement` opens it, at a commit whose tests in `build/` pass in ci
- **THEN** every test passes within the time limit, and none skips itself for want of Temporal's server
