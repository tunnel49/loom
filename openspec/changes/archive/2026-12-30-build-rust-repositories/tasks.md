# Tasks

## 1. The packages (spec step-artifacts)

- [x] 1.1 Scenario "A commit that needs a package"
- [x] 1.2 Scenario "A commit that needs no package"
- [x] 1.3 Scenario "A package from somewhere else", for a git address and for another registry
- [x] 1.4 Scenario "A Cargo.lock that isn't written as Cargo writes it"
- [x] 1.5 Scenario "A package that isn't the one in Cargo.lock"
- [x] 1.6 Scenario "A package that can't be had", and Cargo is told to leave `Cargo.lock` as it is (`--locked`)
- [x] 1.7 Scenario "A package with a file named like a secret"
- [x] 1.8 Case: a file named like a secret among the commit's own files, outside `vendor/`, is left out as before, and the job
  succeeds
- [x] 1.9 Scenarios "A definition that doesn't ask for them" and "A repository with Go and Rust"
- [x] 1.10 Scenario "A commit with its own settings"
- [x] 1.11 Scenario "A commit whose vendor is a link"
- [x] 1.12 Scenario "A commit with a vendor folder of its own"

## 2. The step (spec implement-step)

- [x] 2.1 Scenario "What the agent finds in a Rust repository"
- [x] 2.2 Scenario "What the agent can change in a Rust repository"
- [x] 2.3 Scenario "The two definitions" (spec `fix-step`), for each sandbox
- [x] 2.4 Scenario "The agent changes a Rust repository", in the containers
- [x] 2.5 Scenario "The agent changes a Rust repository without packages", in the containers
- [x] 2.6 Scenario "A Task about Rust in loom's own settings" (spec `change-build`)
- [x] 2.7 The scenarios on Go modules in both specs still hold

## 3. Documentation

- [x] 3.1 `docs/sandbox.md` says what the sandbox `rust` opens, where the Rust packages come from, what
  stops the prepare job, and what a person has to do first for a new package or crate
