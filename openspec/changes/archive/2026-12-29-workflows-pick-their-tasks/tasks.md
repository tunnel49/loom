# Tasks

## 1. The definition and its image

- [x] 1.1 Scenario "A definition that names no image"
- [x] 1.2 Scenario "A definition that names its image"
- [x] 1.3 Scenario "An image that isn't there", and the same for a name that is a path
- [x] 1.4 Scenarios "The pinned image", "The registry refuses the login" and "No registry token" still hold

## 2. The sandbox of a step

- [x] 2.1 Scenario "A step in a sandbox"
- [x] 2.2 Scenario "A patch from a step in a sandbox"
- [x] 2.3 Scenario "A sandbox that has no definition", and the same for a name that is a path

## 3. The workflow that takes a Task

- [x] 3.1 Scenario "A Task about Rust", with the kind in backticks too
- [x] 3.2 Scenario "A Task that says no kind", with `config/build-workflows.yaml` as it is for today's workflow
- [x] 3.3 Scenario "A fix for a Task about Rust"
- [x] 3.4 Scenario "A kind that no workflow takes"
- [x] 3.5 Scenario "Two workflows that take the same kind"
- [x] 3.6 Scenario "An issue that can't be read"

## 4. Documentation

- [x] 4.1 `docs/sandbox.md` says how a definition names its image, how a sandbox gets its definitions, and how a build
  workflow gets its sandbox and its Tasks
