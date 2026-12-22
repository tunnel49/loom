# Tasks

The test list, from the spec scenarios, in the order they will be taken.

## 1. The act job opens the workspace (spec step-artifacts)

- [ ] 1.1 Case: an archive prepare packs unpacks to the same files, with their executable bits
- [ ] 1.2 Scenario "The run's workspace"
- [ ] 1.3 Scenario "Cloud KMS refuses to decrypt"
- [ ] 1.4 Scenario "Not the files prepare packed"
- [ ] 1.5 Case: prepare and act run as jobs of one workflow run, act with prepare's artifact and SHA-256; the first decryption with the real key is the run on `main` at the merge

## 2. Documentation

- [ ] 2.1 Update `docs/sandbox.md` and `CLAUDE.md` so they describe the two jobs as built
