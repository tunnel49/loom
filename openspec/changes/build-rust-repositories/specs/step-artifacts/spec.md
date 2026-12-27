## ADDED Requirements

### Requirement: The Rust packages a commit needs come with it
When the step's definition opens the `Cargo.lock` in the commit's root, the prepare job SHALL hand on, beside the commit's
files, the packages from outside the repository that it names, each checked against its hash there. They SHALL come from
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
