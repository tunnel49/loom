# Tasks

## 1. Which sandbox a review runs in (spec change-build)

- [ ] 1.1 Scenario "Reviews of a build in Rust"
- [ ] 1.2 Scenario "Reviews of a fix in Rust"
- [ ] 1.3 Scenario "Reviews of a build in Go"
- [ ] 1.4 Scenario "Reviews of one commit"
- [ ] 1.5 Scenario "Loom's own reviewers"
- [ ] 1.6 Scenarios "A Task about Rust" and "Rust is named for a Task that says no kind", with their reviews in the sandbox `rust`

## 2. What a reviewer has there (spec agent-sandbox)

- [ ] 2.1 Scenario "A reviewer's two definitions"
- [ ] 2.2 Scenario "A reviewer runs Rust's tests and linter", in the containers for real

## 3. The comment (spec step-result)

- [ ] 3.1 Scenario "A review in a sandbox"

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md` says which reviews run in the sandbox `rust` and what they get there, and no longer that every review runs in
  no sandbox and gets no Rust packages
- [ ] 4.2 `docs/factory-loop.md` says what a new reviewer takes now, and `docs/design.md` what decides the sandbox of a review
