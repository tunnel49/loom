# Tasks

The test list, from the spec scenarios, in the order they will be taken.

## 1. The prepare job (spec step-artifacts)

- [ ] 1.1 Scenario "A step's commit"
- [ ] 1.2 Scenario "Downloading a run's artifacts": no file in the upload folder is plaintext
- [ ] 1.3 Scenario "Cloud KMS refuses"
- [ ] 1.4 Case: the key and the step definitions on `main` are ones the job can use
- [ ] 1.5 Scenario "A step's commit" for real: the workflow's job on a hosted runner (on `main` only, so after the merge); before it, a run from this branch is refused by Google Cloud

## 2. Documentation

- [ ] 2.1 Update `docs/sandbox.md` and `CLAUDE.md` so they describe the prepare job as built
