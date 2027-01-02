# Tasks

Scenarios without a spec's name are those of `pull-request-fix`.

## 1. A definition asks for it (spec sandbox-definition)

- [ ] 1.1 Scenario "A reviewer for 50 rounds after a fix"
- [ ] 1.2 Scenario "An `after-fix` that can't be used"

## 2. When it runs

- [ ] 2.1 Scenario "The last round"
- [ ] 2.2 Scenario "The round after the last"
- [ ] 2.3 Scenario "Rounds in three repositories"
- [ ] 2.4 Scenarios "A reviewer that runs only after a fix" and "The flow for a commit leaves it out" (spec change-build)

## 3. What counts as a round

- [ ] 3.1 Scenario "Its run fails"
- [ ] 3.2 Scenario "Claude's limit stops it"
- [ ] 3.3 Scenario "GitHub refuses to start it"
- [ ] 3.4 Scenario "The job is lost in a round"

## 4. Where the count is kept

- [ ] 4.1 Scenario "The first two rounds"
- [ ] 4.2 Scenario "The count can't be read"
- [ ] 4.3 Scenario "The round can't be written down"
- [ ] 4.4 Scenario "Somebody else's comment"

## 5. The rest

- [ ] 5.1 The other scenarios of the requirements that this Change modifies still hold
- [ ] 5.2 `docs/factory-loop.md` says how a definition asks for this, which flows leave such a reviewer out, what counts as a round, where
  the count is, what happens when it can't be read or written, and how to start it again. It no longer says that a build runs every step
  with `result: findings`, or that a fix has only a build's reviewers
