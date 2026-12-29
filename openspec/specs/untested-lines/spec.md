# untested-lines Specification

## Purpose

Says which changed lines of Go code count as run by no test, and what the command that looks for them writes when it finds one.

## Requirements

### Requirement: A changed line that no test runs fails the command
The command SHALL read profiles of `go test -coverprofile` for one Go module and the diff of what changed. It SHALL name each line
that the diff adds or changes and that no profile says was run, and SHALL fail when there is one, however few they are. It SHALL
succeed when there is none. A line that the diff leaves as it was SHALL NOT be named.

#### Scenario: A changed line without a test
- **WHEN** a diff adds lines 12 to 15 of `internal/tally/tally.go`, and the profile says that of these only the `return` on line 14 wasn't run
- **THEN** the command fails and names line 14 of `internal/tally/tally.go`, and no other line

#### Scenario: Tests run every changed line
- **WHEN** the profile says that every line of code that the diff adds was run
- **THEN** the command succeeds and names no line

#### Scenario: Old code without a test
- **WHEN** the diff changes line 12 of a file, which a test runs, and no test runs line 30, which the diff leaves as it was
- **THEN** the command succeeds and names no line

#### Scenario: Two profiles of one commit
- **WHEN** the command gets two profiles, the diff adds lines 12, 14 and 16, only the first profile says that line 12 was run, only the second that line 14 was, and neither that line 16 was
- **THEN** the command fails and names line 16 alone

#### Scenario: Two pieces of code on one line
- **WHEN** the diff adds the line `defer func() { n++ }()`, and the profile says that the `defer` was run and `n++` wasn't
- **THEN** the command fails and names that line

#### Scenario: No Go code changed
- **WHEN** the diff changes only `README.md`
- **THEN** the command succeeds and names no line

### Requirement: Only the code of a function counts
A changed line SHALL count when it holds code of a statement in a function. A blank line, a comment, a line that only opens or closes a
block, a declaration outside of functions, a function's signature, a label and a `case` line SHALL NOT count, and neither
SHALL a file whose name ends in `_test.go`. Of a statement that goes over several lines, each line with code SHALL count, and it was run when the
statement's beginning was.

#### Scenario: A statement over several lines
- **WHEN** no test runs a `return` that goes over five lines, and the diff changes the third, which holds a field of a struct, and adds a comment as the fourth
- **THEN** the command fails and names the third line alone

#### Scenario: Lines without code
- **WHEN** the diff adds a comment, a blank line, a `}` and a `} else {` in a function that no test runs
- **THEN** the command succeeds and names no line

#### Scenario: Lines that a profile doesn't measure
- **WHEN** the diff adds a type, a constant, a function's parameter and a label, and changes `case "a":` to `case "a", "b":`
- **THEN** the command succeeds and names no line

#### Scenario: A test file
- **WHEN** the diff adds a function to `internal/tally/tally_test.go` that nothing calls
- **THEN** the command succeeds and names no line

### Requirement: A main that only calls Main isn't counted
The function `main` of a package `main` SHALL NOT count when all it does is call a function named `Main` of another package, by itself or
within `os.Exit`, with no function written among the arguments. Every other `main` SHALL count, and so SHALL everything else in its
package.

#### Scenario: A main that only calls Main
- **WHEN** the diff adds `cmd/tally/main.go`, whose `main` holds only `os.Exit(tally.Main(os.Args[1:], os.Getenv, os.Stderr))`, and no test runs it
- **THEN** the command succeeds and names no line

#### Scenario: A main that does more
- **WHEN** the diff adds a `main` that no test runs, and that chooses by an argument between `tally.Main` and `tally.Check`, only calls `tally.Report`, only calls a `Main` of its own package, or gives `tally.Main` a function that is written there
- **THEN** the command fails and names the lines of that `main`

### Requirement: Nothing in the repository leaves code out
Every changed Go file but a test SHALL count, whatever its package, folder, comments or build tags. Code that is in no profile SHALL count
as not run, and SHALL be named as not measured. Only a file of another Go module SHALL be passed over, and only when the command was told,
as it was started, that this module is measured by itself. It SHALL fail when it was told so of a folder that is no module.

#### Scenario: A package that no profile has
- **WHEN** the diff adds a function to a package that is in none of the profiles
- **THEN** the command fails, and names the function's lines of code as not measured

#### Scenario: A file that the tests' build leaves out
- **WHEN** the diff adds a function to a file with `//go:build windows`, and the profile has the package's other files and not this one
- **THEN** the command fails, and names the function's lines of code as not measured

#### Scenario: A line comment that names another file
- **WHEN** the diff adds `//line other.go:100` and below it a function to `internal/tally/tally.go`, and the profile has this function under `other.go` and the file's other functions under `tally.go`
- **THEN** the command fails, and names the function's lines of code in `internal/tally/tally.go`, with their real numbers, as not measured

#### Scenario: A line comment that puts other code in a changed file's place
- **WHEN** the diff changes `internal/tally/tally.go`, and a `//line` comment in that file or in another of its package gives some other code the name `tally.go` and a line there
- **THEN** the command fails, says which file has the comment, and doesn't say that tests run every changed line

#### Scenario: A comment that asks to be left out
- **WHEN** a changed line that no test runs has `//nolint // can't be tested` on it, or its file begins with `// Code generated by hand. DO NOT EDIT.`
- **THEN** the command fails and names the line

#### Scenario: A module that is measured by itself
- **WHEN** the command runs for the module in the root and is told that `build` is measured by itself, and the diff adds a line that no test runs to `build/job.go` and another to `internal/tally/tally.go`
- **THEN** the command fails and names the line of `internal/tally/tally.go` alone

#### Scenario: A module that nobody measures
- **WHEN** the diff adds `internal/tally/go.mod` and a function in `internal/tally/tally.go`, and the command runs for the module in the root and isn't told of this one
- **THEN** the command fails, and names the function's lines of code as not measured

### Requirement: What the command writes is enough to put it right
The command SHALL write each line that it names on a line of its own: the file's path from the repository's root, the line's number and
its text, in the order of the files and their lines. After them it SHALL write how many there are, that each needs a test or has to go
from the code, and that none can be exempted. When it succeeds, it SHALL write how many changed lines counted.

#### Scenario: Lines to put right
- **WHEN** no test runs the changed line 14 of `internal/tally/tally.go`, and line 9 of `internal/tally/clock_windows.go` is in no profile
- **THEN** the output holds `internal/tally/clock_windows.go:9 (not measured): ` and `internal/tally/tally.go:14: ` in this order, each followed by the line's text
- **AND** after them it says that 2 changed lines are run by no test, that each needs a test or a change that makes it go, that no line can be exempted, and what "not measured" means

#### Scenario: Nothing to put right
- **WHEN** the diff changes 12 lines that count, and tests run all of them
- **THEN** the output says that tests run every changed line that counts, and gives the number 12

### Requirement: Input that can't be read fails the command
When the command can't read a profile, the diff or a changed Go file, or when the diff doesn't fit the files it is run on, it SHALL fail,
say which input is at fault and why, and SHALL NOT say that tests run every changed line.

#### Scenario: A profile that can't be read
- **WHEN** no profile is given, or one of two is missing, is empty, doesn't begin with `mode:`, or has a line that isn't a block
- **THEN** the command fails and says so, with the name of that profile if there is one

#### Scenario: A diff that can't be read
- **WHEN** the diff is missing, is some other text, ends in the middle of a change, is git's combined diff of a merge, or says only that a Go file differs, as git does for a file that it takes for binary
- **THEN** the command fails and says that it can't read the diff, and why

#### Scenario: A diff of another commit
- **WHEN** the diff adds a line 14 to `internal/tally/tally.go`, and line 14 of that file has another text, or there is no such file
- **THEN** the command fails and says that the diff doesn't fit that file
