# Tasks

The scenarios are those of the spec `pillar-scores`.

## 1. The metric

- [x] 1.1 Scenario "Files that the factory may change and one that it may not", also for a pull request with 101 files whose only code is the first and
  whose only file outside the list is the last, and for one where it is the other way round
- [x] 1.2 Scenario "The list has become longer"
- [x] 1.3 Scenario "No list of the files", also when `config/sandbox/implement.yaml` isn't there and when it isn't a valid definition

## 2. Documentation

- [x] 2.1 The section "Score the pillars" in `docs/usage.md` says where the list of files comes from, that it is today's list for an earlier week too, that the
  command is started in the checkout's root and is refused without the list, and that a change of the list doesn't move the metric's mark. It
  is right about how many metrics there are and which pillars have one
