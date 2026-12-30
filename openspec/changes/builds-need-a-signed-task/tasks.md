# Tasks

Scenarios without a spec's name are those of `signed-builds`. Tests use a stand-in for the action and never ask GitHub.

## 1. The list

- [ ] 1.1 `config/unsigned-repositories.yaml` has the text of the proposal: scenario "The list as it begins"
- [ ] 1.2 Scenario "A repository on the list"
- [ ] 1.3 Scenario "A repository that nobody put on the list"
- [ ] 1.4 Scenario "The list can't be read", for each of the cases it names, in `build.yaml` and in `sandbox.yaml`

## 2. A Step

- [ ] 2.1 Scenario "A Step for a Task that nobody approved", for `implement`, `fix` and each reviewer that loom has
- [ ] 2.2 Scenario "A Step for an approved Task"
- [ ] 2.3 Scenario "A copy that doesn't count"
- [ ] 2.4 Scenario "The Task was edited after its approval"
- [ ] 2.5 Scenario "A Step that needs no signature", and `trial`, which a push starts without an issue
- [ ] 2.6 Scenario "A Step that is added later"

## 3. The run of a Flow

- [ ] 3.1 Scenario "A build of a Task that nobody approved", for each of the three flows
- [ ] 3.2 Scenario "The flow task finds that a build is due"
- [ ] 3.3 Scenario "The flow task finds that the design is due"
- [ ] 3.4 Scenario "The next job is for a Task that isn't signed" (spec `change-build`); the requirement's other scenarios still hold

## 4. The signed copy

- [ ] 4.1 Scenario "The Task was edited since", in both jobs
- [ ] 4.2 Scenario "No copy for a repository on the list", in both jobs
- [ ] 4.3 The jobs `build` and `prepare` have `attestations: read` and no other new right, and the rest of each runs with the Go version it sets up

## 5. The comment on a Task

- [ ] 5.1 Scenario "The comment on an approved Task"
- [ ] 5.2 Scenario "The comment after an edit"

## 6. Documentation

- [ ] 6.1 The header of `approve-task.yaml` says that builds use the copy, whose approval counts, and that an approval counts for a build also after an
  edit. The headers of `build.yaml` and `sandbox.yaml` say which Tasks need a signature
- [ ] 6.2 `docs/design.md` says which Tasks need a signature and where the list is
- [ ] 6.3 `docs/factory-loop.md` and `docs/sandbox.md` say, where they tell which Tasks and issues a Flow or a Step works on, when a signature is needed
  and what to do when it is missing
