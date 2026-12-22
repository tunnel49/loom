# Tasks

The test list, from the spec scenarios, in the order they will be taken.

## 1. The step's command (spec agent-sandbox)

- [x] 1.1 Scenario "A step that opens some files"
- [x] 1.2 Scenario "The command fails"
- [x] 1.3 Case: a folder below one that holds a writable file still gives its files the workspace group (found while planning the trial: building the view dropped the folder's setgid bit)

## 2. The patch (spec step-artifacts)

- [x] 2.1 Scenario "The step's changes"
- [x] 2.2 Scenario "Cloud KMS refuses to encrypt the patch"
- [x] 2.3 Case: with rootless Podman and gVisor for real, the readable file stays as it was and only the writable one's change is in the patch

## 3. The job (both specs)

- [x] 3.1 Case: the act job gives the command the workspace group, runs it for `trial` and uploads the patch; its first real run is the one on `main` at the merge

## 4. Documentation

- [x] 4.1 Update `docs/sandbox.md` and `CLAUDE.md` so they describe the act job as built
