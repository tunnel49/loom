# Tasks

## 1. The packages (spec step-artifacts)

- [ ] 1.1 Scenario "A commit that needs a package"
- [ ] 1.2 Scenario "A commit that needs no package"
- [ ] 1.3 Scenario "A package from somewhere else", for a git address and for another registry
- [ ] 1.4 Scenario "A Cargo.lock that isn't written as Cargo writes it"
- [ ] 1.5 Scenario "A package that isn't the one in Cargo.lock"
- [ ] 1.6 Scenario "A package that can't be had", and Cargo is told to leave `Cargo.lock` as it is (`--locked`)
- [ ] 1.7 Scenario "A package with a file named like a secret"
- [ ] 1.8 Case: a file named like a secret among the commit's own files, outside `vendor/`, is left out as before, and the job
  succeeds
- [ ] 1.9 Scenario "A step that doesn't open Cargo.lock"
- [ ] 1.10 Scenario "A commit with its own settings"
- [ ] 1.11 Scenario "A commit whose vendor is a link"
- [ ] 1.12 Scenario "A commit with a vendor folder of its own"
- [ ] 1.13 Scenarios "A step in Go in a repository that also has Rust", "A step whose Task is in another language" and
  "Several languages and no change to say which"

## 2. The step (spec implement-step)

- [ ] 2.1 Scenario "What the agent finds in a Rust repository"
- [ ] 2.2 Scenarios "What the agent can change", also for a file under `crates/`, and "What the agent can change in a Rust
  repository"
- [ ] 2.3 Scenario "The two definitions" (spec `fix-step`) still holds, with the same files open in both
- [ ] 2.4 Scenario "The agent changes a Rust repository", in the containers
- [ ] 2.5 Scenario "The agent changes a Rust repository without packages", in the containers
- [ ] 2.6 The scenarios on Go modules in both specs still hold

## 3. Documentation

- [ ] 3.1 `docs/sandbox.md` says what the step `implement` opens in a Rust repository, where the Rust packages come from, what
  stops the prepare job, and what a person has to do first for a new package or crate. The comment at the top of
  `config/sandbox/implement.yaml` no longer says that the step is for Go repositories alone
