# Tasks

## 1. The image for Rust

- [ ] 1.1 Scenario "A Rust workspace without other packages"
- [ ] 1.2 Scenario "A Rust workspace with packages in vendor/"
- [ ] 1.3 Scenario "The agent lints Rust code"
- [ ] 1.4 Scenario "The agent checks the format of Rust code", both cases
- [ ] 1.5 Scenario "A workspace that names another Rust"
- [ ] 1.6 Scenario "A build where the agent can write"

## 2. The other images

- [ ] 2.1 The tests of the base and of the image for Go stay as they are, and the ones for git and Claude Code run
  on the image for Rust too

## 3. Documentation

- [ ] 3.1 `docs/sandbox.md` says, under "The agent's container", what the image for Rust holds and is built on, and where
  Cargo takes packages from; and, where it says what `/tmp` and the home folder are for, that what Cargo builds goes in the
  home folder
