## ADDED Requirements

### Requirement: What a commit changed is shown only for the files a step opens
The `change.diff` that the agent of a step whose result is findings gets SHALL hold what the commit changed from its parent in
the files that the step's definition makes readable or writable. It SHALL hold nothing of any other file, its name included.

#### Scenario: Code and tests in one commit
- **WHEN** a review whose definition opens `*_test.go` and `/change.diff` runs for a commit that changed `greet.go` and `greet_test.go`
- **THEN** its agent finds in `change.diff` the whole change to `greet_test.go`, and neither the name `greet.go` nor a line of that file

#### Scenario: Nothing that the step opens was changed
- **WHEN** a review whose definition opens `*_test.go` and `/change.diff` runs for a commit that changed only `greet.go`
- **THEN** its agent finds an empty `change.diff`, and the step runs

#### Scenario: A file that moves
- **WHEN** a review whose definition opens `*_test.go` and `/change.diff` runs for a commit that moved `names.go` to `names_test.go` and `words_test.go` to `words.go`, with their content unchanged
- **THEN** its agent finds in `change.diff` that `names_test.go` was added and `words_test.go` was deleted, each with its content, and neither of the names `names.go` and `words.go`

#### Scenario: A step that opens everything
- **WHEN** a review whose definition opens `/` runs for a commit that changed one file, deleted another and moved a third
- **THEN** its agent finds all three in `change.diff`, the third as moved from its old path to its new one
