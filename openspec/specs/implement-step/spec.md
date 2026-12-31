# implement-step Specification

## Purpose

Says what the agent of the implement step is asked for, what it can see and change, and what the step
hands back.

## Requirements

### Requirement: The implement step builds one change
The implement step's agent SHALL be asked to build the change that its issue names, or what the issue itself
asks for, and nothing beyond it, with tests that show its scenarios. It SHALL NOT be told to work test-first.
The step SHALL hand back a patch with the code and its tests.

#### Scenario: An issue with one scenario
- **WHEN** the implement step runs for an issue in a Go repository that holds one scenario, and its agent writes the code and a test and runs the repository's tests
- **THEN** the tests run in the agent's container, and the patch handed back holds the code and the test and no other change

### Requirement: The implement step opens the code, its configuration and its documentation
The implement step's agent SHALL be able to change what is under `cmd/`, `internal/`, `tests/`, `tofu/`, `config/`,
`images/` and `apps/`, and the repository's `README.md` and the Markdown pages directly in `docs/`. The step's policy
SHALL allow changes only where the agent can make them.

#### Scenario: What the agent can change
- **WHEN** the implement step's agent tries to change every file it finds
- **THEN** the patch changes those under `cmd/`, `internal/`, `tests/`, `tofu/`, `config/`, `images/` and `apps/`, `README.md` and the pages in `docs/`, and leaves `FACTORY.md`, `go.mod`, `go.sum`, the specs and `.github/` as they were

#### Scenario: The agent changes the spec
- **WHEN** the implement step's agent tries to change a file under `openspec/specs/`
- **THEN** the change is refused, and the patch holds none of it

#### Scenario: The agent tests all of loom
- **WHEN** the implement step runs for loom and its agent runs `go test ./...`
- **THEN** every package is built, and every test passes or says what it lacks to run there

### Requirement: The implement step's agent finds no more than its work takes
The implement step's agent SHALL be able to read, and not change, the repository's `FACTORY.md`, its Go module files
and the modules they name, everything under `openspec/specs/`, `.github/` and `scripts/`, and the specs of the change
that its issue names. A script that is executable in the commit SHALL be executable for the agent. Beside those and what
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

### Requirement: The implement step opens the module in build/
Where a repository has a Go module of its own in `build/`, the implement step's agent SHALL be able to change and add
Go files directly in `build/` and anything under `build/cmd/` and `build/testdata/`, and to build and test that module. It
SHALL be able to read, and not change, the module's `go.mod`, its `go.sum` and the modules they name.

#### Scenario: The agent changes the module in build/
- **WHEN** the module in `build/` uses another module, and the implement step's agent changes a Go file there, adds a test beside it and runs `go test ./...` in `build/`
- **THEN** the module is built, its tests run, the agent gets their results, and the patch holds the two files and no other change

#### Scenario: The agent changes the module's test data
- **WHEN** a test in `build/` passes only with what the agent writes to a file under `build/testdata/`, and the implement step's agent changes that file, adds another one beside it and runs `go test ./...` in `build/`
- **THEN** the agent gets the result that the test passes, and the patch holds the two files and no other change

#### Scenario: The agent changes a dependency
- **WHEN** the implement step's agent tries to change `build/go.mod` and a file of a module that it names
- **THEN** both changes are refused, and the patch holds neither

### Requirement: An outdated change isn't built
When a requirement that the issue's change modifies, removes or renames has another text in the step's commit than in the
commit that last edited the change, the run of the step `implement` SHALL stop before the agent starts. The prepare job's
log SHALL name each such requirement with its spec and link the commit that last edited the change, and SHALL say that
the change has to be brought up to date first. Differences in spaces and line breaks alone SHALL NOT count.

#### Scenario: The requirement was edited afterwards
- **WHEN** a change modifies a requirement, and another commit on `main` has since added words to that requirement
- **THEN** the prepare job fails, its log names the requirement and its spec and links the commit that last edited the change, and nothing is uploaded

#### Scenario: The change was brought up to date
- **WHEN** the change's folder was edited on `main` after that
- **THEN** the change is built

#### Scenario: Something else in the spec was edited
- **WHEN** another requirement of the same spec was edited after the change was, or the text of the change's own was only broken into other lines
- **THEN** the change is built

#### Scenario: The history can't be read
- **WHEN** GitHub refuses to give the commit that last edited the change, or the spec as it was then
- **THEN** the prepare job fails, its log holds GitHub's own message, and nothing is uploaded

### Requirement: The implement step's agent ticks what it did
The implement step's agent SHALL be able to change the `tasks.md` of the change that its issue names, and nothing else
under `openspec/changes/`. The step SHALL fail when its patch does anything to a `tasks.md` there but turn `[ ]` into
`[x]` at the start of a task.

#### Scenario: Tasks that were done
- **WHEN** the agent built a change with three tasks, and turned `[ ]` into `[x]` for the first two in its `tasks.md`
- **THEN** the patch passes and holds those two ticks beside the code, and the third task stays unticked

#### Scenario: Another change to the task list
- **WHEN** a patch reworded a task, added or removed one, or took away a tick in a change's `tasks.md`, beside a tick
- **THEN** the step fails, nothing is pushed, and the run page says that only ticking a box is allowed in a task list

#### Scenario: The task list itself goes or comes
- **WHEN** a patch deletes a change's `tasks.md`, or adds one to a change
- **THEN** the step fails, nothing is pushed, and the run page says that only ticking a box is allowed in a task list

### Requirement: The implement Step's tests run when its agent says that it is done
The Go tests in the repository's root and in `build/` SHALL run by themselves when the implement Step's agent says that it is done, and the
lines that no test runs and what the linters find SHALL be looked up with them, as the spec `agent-sandbox` says. The agent SHALL be told so
before it starts.

#### Scenario: The agent is done while a test in build/ fails
- **WHEN** the implement Step runs for a repository with a Go module in its root and one in `build/`, its agent breaks a test in `build/`, says that it is done, and puts the test right once it hears of it
- **THEN** the model's request after the first "done" holds that test's name and its output and asks for the whole report again, the tests run a second time, and the job succeeds

#### Scenario: The agent is done with an untested line and a finding
- **WHEN** the implement Step runs in an image with golangci-lint for a repository with loom's `config/golangci.yaml`, its agent adds a function that no test runs and that ignores the error of `os.WriteFile`, says that it is done, and puts both right once it hears of them
- **THEN** the model's request after the first "done" holds the function's untested line and the finding with `errcheck`, the tests run a second time, the model is told nothing more, and the job succeeds

#### Scenario: What the agent is told of the tests
- **WHEN** the implement Step runs for an issue
- **THEN** the model gets, with the Step's instructions, that all Go tests run in the root and in `build/` when it says that it is done, that in a repository with a `config/golangci.yaml` the changed lines that no test runs and what the linters find are looked up too, and that it hears of it only if there is something to put right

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
