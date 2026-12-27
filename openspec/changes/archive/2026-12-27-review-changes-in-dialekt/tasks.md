# Tasks

- [x] 1.1 Scenario "Two reviewers", for a build in dialekt: both are started for the pushed commit
- [x] 1.2 Scenario "A fix is reviewed", for a fix in dialekt
- [x] 1.3 Scenario "A commit with known faults" of `commit-review`, for a commit in dialekt
- [x] 1.4 Scenarios "Another repository", "A fix in another repository" and "A repository whose changes aren't reviewed" still pass as they are
- [x] 2.1 `tests/fixtures/org.json` has dialekt: public, without a topic and without an open issue, so that the other tests expect what they do today
- [x] 2.2 Scenario "An issue that intake adds" of `project-intake`, in `tests/run.sh`: with loom's own list, a sweep puts an open issue in dialekt on the project with the Status Backlog
- [x] 2.3 The note `_repositories` in `config/planning.json` says why dialekt is listed by name
- [x] 3.1 `docs/factory-loop.md`, `docs/sandbox.md` and the comments in `config/sandbox/review.yaml` and `config/sandbox/review-with-history.yaml` name dialekt among the repositories whose changes are reviewed
- [x] 3.2 `docs/setup.md` names dialekt where it names the repositories that are listed for the board, and those that repo-setup leaves alone
