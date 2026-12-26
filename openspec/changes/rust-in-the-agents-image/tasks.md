# Tasks

## 1. Rust in the agent's image

- [ ] 1.1 Scenario "A Rust workspace without other packages"
- [ ] 1.2 Scenario "A Rust workspace with packages in vendor/"
- [ ] 1.3 Scenario "The agent lints Rust code"
- [ ] 1.4 Scenario "The agent checks the format of Rust code", both cases
- [ ] 1.5 Scenario "A workspace that names another Rust"
- [ ] 1.6 Scenario "A build where the agent can write"

## 2. Go as before

- [ ] 2.1 Scenario "A Go module with a file for cgo"
- [ ] 2.2 The tests of the image that are there already, for Go, git and Claude Code, stay as they are and run on the new image

## 3. Documentation

- [ ] 3.1 `docs/sandbox.md` says, under "The agent's container", what the image holds and is based on now, that Go does
  without cgo although there is a C compiler, and where Cargo takes packages from; and, where it says what `/tmp` and the
  home folder are for, that what Cargo builds goes in the home folder
