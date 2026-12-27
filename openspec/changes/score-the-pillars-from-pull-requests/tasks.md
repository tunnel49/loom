# Tasks

The scenarios are those of the spec `pillar-scores`, and run as tests.

## 1. The week

- [ ] 1.1 Scenario "The edges of the week", also with a pull request of the week that was updated after its end, one merged before
  the week and updated in it, and one that is open
- [ ] 1.2 Scenario "Every repository"
- [ ] 1.3 Scenario "More than GitHub gives at once", also for a pull request whose 101st file is its only code, whose 101st review
  is its only approval, and whose 101st commit is its only one by someone else
- [ ] 1.4 Without an end the week ends now, and an end that isn't a time is refused before GitHub is asked

## 2. The scores

- [ ] 2.1 Scenario "A share on an edge", and the scores of 0 of 5 (1), 1 of 5 (2), 2 of 5 (2), 3 of 6 (3), 4 of 5 (4), 18 of 20 (4), and
  473 of 498, which is shown as 95.0% and scores 4
- [ ] 2.2 Scenario "Fewer than five cases"
- [ ] 2.3 Scenario "Two measured metrics and one"
- [ ] 2.4 The counts in the proposal's example are printed exactly as shown there, and one with a metric that isn't measured as it says

## 3. The metrics

- [ ] 3.1 Scenario "A Story further up"
- [ ] 3.2 Scenario "Each way to name an issue"
- [ ] 3.3 Scenario "One of several issues", also with both on one line
- [ ] 3.4 Scenario "No way to a Story", also for an issue without a type
- [ ] 3.5 Scenario "Code by the factory and by a person", also for each ending in the spec, and for a deleted file
- [ ] 3.6 Scenario "No code"
- [ ] 3.7 Scenario "Designs that held and that didn't", also for a commit whose author GitHub doesn't know
- [ ] 3.8 Scenario "Main merged into the branch"
- [ ] 3.9 Scenario "Pull requests that don't belong to either"
- [ ] 3.10 Scenario "Reviews of every kind"

## 4. GitHub

- [ ] 4.1 Scenario "The limit is reached on the way", also when GraphQL answers with status 200 and an error, when one of the six
  repositories isn't found, and when GitHub can't be reached
- [ ] 4.2 Scenario "A week as large as the one counted by hand"

## 5. Documentation

- [ ] 5.1 `docs/usage.md` says how to score the pillars for the last seven days and for an earlier week, what the command needs, and
  that it gives no numbers when GitHub refuses. It links the spec `openspec/specs/pillar-scores/spec.md`
