## ADDED Requirements

### Requirement: A reviewer in the sandbox rust has Rust's tools
Each reviewer SHALL have a definition for the sandbox `rust`. There its agent SHALL be able to run `cargo test` and `cargo clippy`
in its copy with no network, with the packages that the commit's `Cargo.lock` names. In all else it SHALL be the reviewer that it is
in no sandbox: asked the same, on the same model and effort, with the same files of the commit, and able to write anywhere in its copy.

#### Scenario: A reviewer's two definitions
- **WHEN** the definition of each reviewer on loom's `main` for the sandbox `rust` is compared with the one it has for no sandbox
- **THEN** both are there, and they differ only in the image, which is the one for Rust, and in the packages, which are those that `Cargo.lock` names

#### Scenario: A reviewer runs Rust's tests and linter
- **WHEN** the Step `review` runs in the sandbox `rust` for a commit whose crate uses a package of crates.io and has a passing test and something that only `clippy` warns about, and its agent runs `cargo test` and `cargo clippy`
- **THEN** the agent gets the result of the test and the warning, and the Step hands back its findings and nothing else
