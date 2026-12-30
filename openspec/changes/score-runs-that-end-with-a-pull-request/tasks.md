# Tasks

The scenarios are those of the spec `pillar-scores`.

## 1. The metric

- [ ] 1.1 Scenario "Runs with a pull request"
- [ ] 1.2 Scenario "Pull requests that belong to no run"
- [ ] 1.3 Scenario "Runs that count and runs that don't"
- [ ] 1.4 Scenario "The edges of the week for a run"
- [ ] 1.5 Scenario "A run that was run again"
- [ ] 1.6 Scenario "The runs of a week are scored and sent"

## 2. What is asked of GitHub

- [ ] 2.1 Scenario "A week as large as the one counted by hand", now with 125 runs
- [ ] 2.2 Scenario "The limit is reached on the way" still holds, also when the refused request is one for the runs, or one for the pull requests of a
  repository that only a run names

## 3. Documentation

- [ ] 3.1 The section "Score the pillars" in `docs/usage.md` says that the factory's runs are read too, which of them count and when one is good, and what the
  token has to be able to read for that. It is right about how many metrics there are and which pillars have one
