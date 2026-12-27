## ADDED Requirements

### Requirement: The Rust packages a commit needs come with it
When the step's language is Rust and its definition opens the `Cargo.lock` in the commit's root, the prepare job SHALL
hand on, beside the commit's files, the packages from outside the repository that it names, each checked against its hash there. They SHALL come from
crates.io alone. When the job can't hand on every file of them, it SHALL upload nothing.

#### Scenario: A commit that needs a package
- **WHEN** the prepare job runs for a step that opens `Cargo.lock`, and a commit whose `Cargo.lock` names a package from crates.io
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

#### Scenario: A step in Go in a repository that also has Rust
- **WHEN** the prepare job runs for an issue whose change names the language `go`, and a commit that has `go.mod` and `Cargo.lock` in its root, each of which needs a package
- **THEN** the Go module is handed on under `vendor/`, and Cargo isn't started

#### Scenario: Several languages and no change to say which
- **WHEN** the prepare job runs for the step `propose` and the same commit
- **THEN** it fetches no package, and hands on the commit's files alone

#### Scenario: A step that doesn't open Cargo.lock
- **WHEN** the prepare job runs for a step that doesn't open `Cargo.lock`, and a commit that has one
- **THEN** it fetches no package, and hands on the commit's files alone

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
When the step's language is Go, the prepare job SHALL hand on, beside the commit's files and for every `go.mod` in the
commit that the step's definition opens, the Go modules that it names and the code of its module needs, each checked
against the `go.sum` beside it. When it can't, it SHALL upload nothing.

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

#### Scenario: A step whose Task is in another language
- **WHEN** the prepare job runs for an issue whose change names the language `rust`, and a commit that has `go.mod` and `Cargo.lock` in its root, each of which needs a package
- **THEN** the package that `Cargo.lock` names is handed on under `vendor/`, and no Go module is
