# Tasks

## 1. The reviewers (spec review-step)

- [ ] 1.1 Scenario "The same question on another model", as this change words it, with the definitions in `config/sandbox/`. The
  test that compared `review-second-model` with `review` is gone, and so is `config/sandbox/review-second-model.yaml`
- [ ] 1.2 Scenarios "The general review", "What a general review is given" and "The two reviewers' definitions" still pass, with the
  definitions of `review`, `review-general` and `review-with-history` unchanged

## 2. Documentation

- [ ] 2.1 `docs/sandbox.md` names three reviewers and what each is asked, and has the proposal's sentence on missed faults and on
  what brings the second model back, word for word
- [ ] 2.2 `docs/factory-loop.md` names three reviewers
- [ ] 2.3 The comment beside the 48 hours in `build/job.go` counts three reviews and 27 hours. The limit itself stays
