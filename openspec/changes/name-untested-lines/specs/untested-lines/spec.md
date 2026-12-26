## Purpose

Says which of the lines that a pull request changes are listed because no Go test runs them, and what the list is based on.

## ADDED Requirements

### Requirement: The changed lines that no test runs are listed
Given a profile of `go test -coverprofile` and a diff, the command SHALL write to its standard output each line that the
diff adds or changes, that holds code by the profile, and that no test ran. Each SHALL have a line of its own, as the
file's path from the repository's root, a colon and the line's number in the changed file, sorted by path and then by
number. After them it SHALL write how many there are.

#### Scenario: A changed line that no test runs
- **WHEN** a pull request changes lines 12, 13 and 40 of `internal/tally/tally.go`, and by the profile a test runs line 12 and none runs 13 and 40
- **THEN** the command lists `internal/tally/tally.go:13` and `internal/tally/tally.go:40`, in that order, and the total 2

#### Scenario: Tests run every changed line
- **WHEN** by the profile tests run every line that a pull request changes, and other lines of the same file are run by none
- **THEN** the command lists no line and gives the total 0, and succeeds

#### Scenario: Changed lines without code
- **WHEN** a pull request adds to a function that no test runs a comment between two statements, a blank line and the closing bracket after its last statement, and changes a line in `README.md` and one in `internal/tally/tally_test.go`
- **THEN** the command lists none of them

#### Scenario: A renamed and a deleted file
- **WHEN** a pull request renames `internal/tally/old.go` to `internal/tally/new.go` and changes its line 7, which no test runs, and deletes `internal/tally/gone.go`
- **THEN** the command lists `internal/tally/new.go:7` and nothing else

### Requirement: A line counts as run when any test runs it
The command SHALL take a line for run when a test ran any of the code on it, whichever package the test is in. It SHALL
accept several profiles of the same commit, and take a line for run when it is run by any one of them.

#### Scenario: A line that a test of another package runs
- **WHEN** a profile holds the block of a changed line twice, as run for one package's tests and as not run for another's, in either order
- **THEN** the command doesn't list the line

#### Scenario: Tests that ran in two parts
- **WHEN** the command gets two profiles, and one changed line is run only by the first, another only by the second, and a third by neither
- **THEN** it lists the third alone, once, and the total 1

#### Scenario: A line that is run in part
- **WHEN** a changed line holds an `if` whose condition a test runs and, on the same line, a body that none runs
- **THEN** the command doesn't list the line

### Requirement: The list is about one module
The command SHALL measure the Go module whose folder it is given, SHALL find its files by the module path in that
folder's `go.mod`, and SHALL pass over changed files outside of it.

#### Scenario: A module in a folder of the repository
- **WHEN** the command is run for the module `github.com/tunnel49/loom/build` in the folder `build/`, with that module's profile, and the pull request changes line 9 of `build/lock.go`, which no test runs, and a line of `internal/tally/tally.go`
- **THEN** it lists `build/lock.go:9` and nothing else

#### Scenario: A module whose path doesn't end in its folder's name
- **WHEN** the command is run for the module `example.com/counting` in the folder `tools/`, and no test runs the changed line 3 of `tools/tally/tally.go`
- **THEN** it lists `tools/tally/tally.go:3`

### Requirement: Only unreadable input makes the command fail
The command SHALL succeed whatever it lists. When it can't read a profile, the diff or the module's `go.mod`, or one of
them isn't what it should be, it SHALL fail, name that file and the reason on its standard error, and list nothing.

#### Scenario: Many untested lines
- **WHEN** no test runs any of the 500 lines of code that a pull request adds
- **THEN** the command lists all 500 and the total 500, and succeeds

#### Scenario: Nothing was changed
- **WHEN** the diff is empty
- **THEN** the command lists no line and gives the total 0, and succeeds

#### Scenario: Input that can't be read
- **WHEN** a profile is missing, is empty or has a line that isn't in the format of a profile, or the diff is missing or is some other text
- **THEN** the command fails, names the file and the reason, and gives neither a list nor a total
