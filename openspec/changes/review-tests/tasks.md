# Tasks

## 1. What a review is shown of the commit (spec agent-sandbox)

- [ ] 1.1 Scenario "Code and tests in one commit"
- [ ] 1.2 Scenario "Nothing that the step opens was changed"
- [ ] 1.3 Scenario "A file that moves", in both directions
- [ ] 1.4 Scenario "A step that opens everything"

## 2. The step (spec review-step)

- [ ] 2.1 Scenario "What the tests' reviewer finds" runs in `TestReviewSpec`
- [ ] 2.2 Scenario "What the tests' reviewer is asked" runs in `TestReviewSpec`
- [ ] 2.3 Case: the definition has the effort `high`, and the point on weight that `review` has, word for word
- [ ] 2.4 Case: with the definitions on `main`, a build finds `review-tests` among the steps that review

## 3. Documentation

- [ ] 3.1 `docs/sandbox.md` says that `change.diff` holds only what the step opens, and what `review-tests` is asked and sees, where
  it now says that there are four reviewers and that all read the same files. `docs/factory-loop.md` names the fifth reviewer
