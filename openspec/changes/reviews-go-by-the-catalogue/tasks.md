# Tasks

Tests read catalogues from a stand-in for GitHub, never from GitHub itself.

## 1. What the catalogue says (spec `change-build`)

- [ ] 1.1 Scenario "The label allows it", for the flows `build`, `fix` and `review`
- [ ] 1.2 Scenario "There is no label that counts"
- [ ] 1.3 Scenario "The catalogue of another repository"
- [ ] 1.4 Scenario "The commit has another catalogue than main"
- [ ] 1.5 Scenario "The label changes while the step runs"

## 2. What the run says (spec `change-build`)

- [ ] 2.1 Scenario "Each reason in a build or a fix", with the words of the proposal
- [ ] 2.2 Scenario "Each reason in the flow for a commit", with the words of the proposal
- [ ] 2.3 Scenario "GitHub gives the catalogue late"
- [ ] 2.4 Scenario "The catalogue can't be read", for a refusal, no answer, and a file that isn't valid YAML

## 3. The flows

- [ ] 3.1 Scenarios "A change to loom" and "Another repository" of `change-build`
- [ ] 3.2 Scenario "A fix in another repository" of `pull-request-fix`
- [ ] 3.3 Scenario "A repository whose changes aren't reviewed" of `commit-review`
- [ ] 3.4 The other scenarios of the three specs still hold, with loom, loom-e2e and dialekt reviewed because their catalogues have the label

## 4. The list

- [ ] 4.1 `reviewed` is gone from `build/build.go`, and neither code nor config names the repositories in its place

## 5. Documentation

- [ ] 5.1 `docs/factory-loop.md` says how a repository gets its changes reviewed and how it takes that back, that only its `main` counts, and that the
  run's page names the reason when nothing is reviewed
- [ ] 5.2 `docs/design.md`, `docs/factory-loop.md`, `docs/sandbox.md` and the comments in `config/sandbox/` no longer say that only loom, loom-e2e and
  dialekt are reviewed, and still say that the findings are public
