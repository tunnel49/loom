# Tasks

The test list, from the spec scenarios, in the order they will be taken.

## 1. The prepare job (spec step-artifacts)

- [x] 1.1 Scenario "A step's commit"
- [x] 1.2 Scenario "Downloading a run's artifacts": no file in the upload folder is plaintext
- [x] 1.3 Scenario "Cloud KMS refuses"
- [x] 1.4 Case: the key and the step definitions on `main` are ones the job can use
- [x] 1.5 Case: the workflow's sign-in reaches Loom's provider, which refuses a run from this branch ([run](https://github.com/tunnel49/loom/actions/runs/51004815433)); the first upload is the run on `main` at the merge

## 2. Documentation

- [x] 2.1 Update `docs/sandbox.md` and `CLAUDE.md` so they describe the prepare job as built
