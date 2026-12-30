# Tasks

The scenarios are those of the spec `pillar-scores`. Its other scenarios still hold.

## 1. The metric

- [x] 1.1 Scenario "Either definition allows every file"
- [x] 1.2 Scenario "Only two definitions together allow every file", also for a pull request with 101 files whose first is allowed only by one
  definition and whose last only by the other
- [x] 1.3 Scenario "Another definition allows no file", also when that definition isn't valid and when it can't be read
- [x] 1.4 Scenario "No list of the files", also when `config/sandbox/implement.yaml` isn't there and another definition is

## 2. Documentation

- [x] 2.1 The section "Score the pillars" in `docs/usage.md` says that all definitions of the step `implement` are read and which files they are, that
  one of them has to allow every file, that the command is refused when any of them can't be used, and that neither a new definition nor a
  change of a list moves the metric's mark
