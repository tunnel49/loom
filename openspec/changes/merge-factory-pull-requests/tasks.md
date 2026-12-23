# Tasks

One test for each scenario of `factory-merge`, with a fake GitHub on which everything but that one condition
holds.

## 1. Merge (spec factory-merge)

- [x] 1.1 Scenario "Every condition holds"
- [ ] 1.2 Scenario "An edited description"
- [ ] 1.3 Scenario "Someone pushes during the check": the merge names the commit
- [ ] 1.4 Scenario "GitHub refuses the merge"
- [ ] 1.5 Scenario "Started twice for the same run"

## 2. What it refuses

- [ ] 2.1 Scenario "A repository that isn't on the list", and the list on `main` is empty
- [ ] 2.2 Scenario "A run of another workflow": another workflow, another branch, a run that a push started
- [ ] 2.3 Scenario "A run that failed or hasn't ended"
- [ ] 2.4 Scenario "A run that opened no pull request"
- [ ] 2.5 Scenario "Someone pushed to the branch"
- [ ] 2.6 Scenario "Opened by someone else"
- [ ] 2.7 Scenario "Another branch than main"
- [ ] 2.8 Scenario "A closed pull request"
- [ ] 2.9 Scenario "Main has moved"
- [ ] 2.10 Scenario "A commit on top of one that isn't on main"
- [ ] 2.11 Scenario "A commit with two parents"
- [ ] 2.12 Scenario "A file outside the step's policy", and a file renamed from outside it
- [ ] 2.13 Scenario "A file under .github"
- [ ] 2.14 Scenario "More files than GitHub lists"
- [ ] 2.15 Scenario "A red ci", and a red run after a green one
- [ ] 2.16 Scenario "ci hasn't ended": still running, and never ran
- [ ] 2.17 Scenario "Another workflow's check named ci"

## 3. The workflow

- [ ] 3.1 Scenario "A refused merge": in `factory-merge.yaml` the sign-in comes after the checks and is skipped when they fail
- [ ] 3.2 It starts by hand or by API on `main` alone, has a time limit, and its own token can only read

## 4. Documentation

- [ ] 4.1 `docs/sandbox.md` and `docs/factory-loop.md` say how a factory pull request is merged
