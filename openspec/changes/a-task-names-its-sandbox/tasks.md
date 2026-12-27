# Tasks

## 1. The definition and its image

- [ ] 1.1 Scenario "A definition that names no image"
- [ ] 1.2 Scenario "A definition that names its image"
- [ ] 1.3 Scenario "An image that isn't there", and the same for a name that is a path
- [ ] 1.4 Scenarios "The pinned image", "The registry refuses the login" and "No registry token" still hold

## 2. The sandbox of a step

- [ ] 2.1 Scenario "A step in a sandbox"
- [ ] 2.2 Scenario "A patch from a step in a sandbox", and `finalize` hands the sandbox on
- [ ] 2.3 Scenario "A sandbox that has no definition", and the same for a name that is a path
- [ ] 2.4 Scenario "A pull request from a sandbox" (spec `factory-merge`)

## 3. The flow

- [ ] 3.1 Scenario "A Task that names a sandbox", with the name in backticks too
- [ ] 3.2 Scenario "A Task that names no sandbox"
- [ ] 3.3 Scenario "A fix for a Task that names a sandbox"
- [ ] 3.4 Scenario "An issue that can't be read"

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md` says how a definition names its image, how a sandbox gets its definitions, and how a Task names
  its sandbox
