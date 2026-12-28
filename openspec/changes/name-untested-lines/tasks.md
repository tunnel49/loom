# Tasks

The scenarios are those of the spec `untested-lines`.

## 1. Which lines are named

- [ ] 1.1 Scenario "A changed line without a test"
- [ ] 1.2 Scenario "Tests run every changed line"
- [ ] 1.3 Scenario "Old code without a test"
- [ ] 1.4 Scenario "Two profiles of one commit", also when one profile has the same block several times
- [ ] 1.5 Scenario "Two pieces of code on one line"
- [ ] 1.6 Scenario "No Go code changed", also for a diff that is empty and for a Go file that is deleted
- [ ] 1.7 Case: the profile is one that `go test -coverpkg=./... -coverprofile` itself wrote for a small module, in which one package is tested only
  from another
- [ ] 1.8 Case: a file that is new, one that is renamed and changed, one whose path git writes in quotes, and one without a newline at its end
- [ ] 1.9 Scenario "A statement over several lines", also for the lines after a function that is written inside the statement
- [ ] 1.10 Scenario "Lines without code"
- [ ] 1.11 Scenario "Lines that a profile doesn't measure"
- [ ] 1.12 Scenario "A test file"

## 2. What can be left out

- [ ] 2.1 Scenario "A main that only calls Main", with `os.Exit` and without it
- [ ] 2.2 Scenario "A main that does more", each case
- [ ] 2.3 Scenario "A package that no profile has"
- [ ] 2.4 Scenario "A file that the tests' build leaves out"
- [ ] 2.5 Scenario "A line comment that names another file"
- [ ] 2.6 Scenario "A comment that asks to be left out", each case
- [ ] 2.7 Scenario "A module that is measured by itself", from the root and from the inner module
- [ ] 2.8 Scenario "A module that nobody measures"

## 3. What it writes

- [ ] 3.1 Scenario "Lines to put right", with the words of the proposal, also for a single line
- [ ] 3.2 Scenario "Nothing to put right"
- [ ] 3.3 Scenario "A profile that can't be read", each case
- [ ] 3.4 Scenario "A diff that can't be read", each case
- [ ] 3.5 Scenario "A diff of another commit"
- [ ] 3.6 Case: a folder without a `go.mod`, a Go file that can't be parsed, and arguments that are missing or unknown fail the command, each with
  its reason

## 4. Documentation

- [ ] 4.1 `docs/usage.md` says how to measure a module and run the command for the root and for `build/`, what it counts, what to do with a line it
  names, and that lines whose tests need gVisor, Podman or Temporal's server show as untested where those are missing. It links the spec
  `openspec/specs/untested-lines/spec.md`
