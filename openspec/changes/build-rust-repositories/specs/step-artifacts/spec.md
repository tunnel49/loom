## ADDED Requirements

### Requirement: The Rust packages a commit needs come with it
When the step's definition asks for them with `packages: cargo`, the prepare job SHALL hand on, beside the commit's
files, the packages from outside the repository that the `Cargo.lock` in its root names, each checked against its hash
there. They SHALL come from crates.io alone. When the job can't hand on every file of them, it SHALL upload nothing.

#### Scenario: A commit that needs a package
- **WHEN** the prepare job runs for a step whose definition asks for Rust packages, and a commit whose `Cargo.lock` names a package from crates.io
- **THEN** that package's files are among the files handed on, under `vendor/` in the root

#### Scenario: A commit that needs no package
- **WHEN** the `Cargo.lock` of the commit names only the repository's own crates
- **THEN** the job succeeds, and hands on the commit's files alone

#### Scenario: A package from somewhere else
- **WHEN** the `Cargo.lock` of the commit names a package from a git address, or from another registry than crates.io
- **THEN** the job fails, its log names that source, no package is fetched, and nothing is uploaded

#### Scenario: A Cargo.lock that isn't written as Cargo writes it
- **WHEN** the `Cargo.lock` of the commit holds the line `"source" = "\u0067it+https://example.com/a"`, which Cargo reads as a git address
- **THEN** the job fails, its log holds that line and its number, no package is fetched, and nothing is uploaded

#### Scenario: A package that isn't the one in Cargo.lock
- **WHEN** Cargo refuses a package because its hash isn't the one in `Cargo.lock`
- **THEN** the job fails, its log holds Cargo's own message, and nothing is uploaded

#### Scenario: A package that can't be had
- **WHEN** a package can't be downloaded, or `Cargo.lock` doesn't fit the `Cargo.toml` files of the commit
- **THEN** the job fails, its log holds Cargo's own message, and nothing is uploaded

#### Scenario: A package with a file named like a secret
- **WHEN** a package that the commit needs holds the file `tests/server.pem`
- **THEN** the job fails, its log names that file with its path under `vendor/`, and nothing is uploaded

#### Scenario: A definition that doesn't ask for them
- **WHEN** the prepare job runs for a step that opens every file and doesn't ask for Rust packages, and a commit with a `Cargo.lock` and no `go.mod`
- **THEN** it fetches no package, and hands on the commit's files alone

#### Scenario: A repository with Go and Rust
- **WHEN** the prepare job runs for a commit with a `go.mod` and a `Cargo.lock` in its root that each need a package, once for a step that asks for Rust packages and once for one that opens `go.mod` and doesn't ask
- **THEN** the first gets the Rust package under `vendor/` and no Go module, and the second the Go module and no Rust package

### Requirement: A commit doesn't decide how its Rust packages are fetched
The commit's Cargo settings and the Rust toolchain that it names SHALL have no effect on where the prepare job gets packages
from, nor on what runs in that job. The packages SHALL take the place of whatever the commit has at `vendor`, and the job
SHALL change nothing outside the commit's folder on its account.

#### Scenario: A commit with its own settings
- **WHEN** the commit's `.cargo/config.toml` names another place for the packages of crates.io, and its `rust-toolchain.toml` names a toolchain that the runner doesn't have
- **THEN** the prepare job starts Cargo where it finds neither file and with the runner's own toolchain named, and hands on both files unchanged beside the packages

#### Scenario: A commit whose vendor is a link
- **WHEN** the commit needs a package, and its `vendor` is a link to a folder outside the commit that holds a file
- **THEN** the package's files are handed on under `vendor/`, and the folder outside holds that file and nothing new

#### Scenario: A commit with a vendor folder of its own
- **WHEN** the commit needs a package, and has a folder `vendor/` with a changed copy of that package and another file
- **THEN** the package is handed on as crates.io has it, and the other file isn't handed on

## MODIFIED Requirements

### Requirement: The Go modules a commit needs come with it
Unless the step's definition asks for Rust packages, the prepare job SHALL hand on, beside the commit's files and for every
`go.mod` in the commit that the definition opens, the Go modules that it names and the code of its module needs, each
checked against the `go.sum` beside it. When it can't, it SHALL upload nothing.

#### Scenario: A commit that needs another module
- **WHEN** the prepare job runs for a step that opens `go.mod`, and a commit whose code uses another module
- **THEN** that module's code is among the files handed on, where Go finds it with no network

#### Scenario: A commit with two Go modules
- **WHEN** the prepare job runs for a step that opens `go.mod` and `build/go.mod`, and a commit where the code of each uses another module
- **THEN** what each needs is among the files handed on, where Go finds it with no network from that module's folder

#### Scenario: A step that opens one of two Go modules
- **WHEN** the prepare job runs for a step that opens `go.mod` and not `build/go.mod`, and a commit that has both
- **THEN** it hands on what the module in the root needs, and downloads nothing for the one in `build/`

#### Scenario: A module that isn't the one in go.sum
- **WHEN** a module that the commit needs isn't the one its `go.sum` names
- **THEN** the job fails, its log holds Go's own message, and nothing is uploaded

#### Scenario: A module that can't be had
- **WHEN** a module that the commit needs can't be downloaded
- **THEN** the job fails, its log holds Go's own message, and nothing is uploaded

#### Scenario: A step that doesn't open go.mod
- **WHEN** the prepare job runs for a step that doesn't open `go.mod`
- **THEN** it downloads no module, and hands on the commit's files alone
