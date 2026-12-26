## Purpose

Says what the linters for loom's Go code find, that loom's own code has nothing for them to find, and how one is exempted.

## ADDED Requirements

### Requirement: The linters find what a review would have to look for
golangci-lint, run with `config/golangci.yaml`, SHALL find an error that the code ignores, a comparison that misses a
wrapped error, a function outside of the tests whose cognitive complexity is over 30, and a test in the same package as
the code it tests. It SHALL show every finding, however many there are of one kind.

#### Scenario: An ignored error
- **WHEN** a function calls `os.WriteFile` and does nothing with the error it gives
- **THEN** golangci-lint fails and names the file, the line and `errcheck`

#### Scenario: An error that nothing can be done about
- **WHEN** a function defers the `Close` of a file and calls `os.Remove`, both without looking at the error
- **THEN** golangci-lint finds nothing

#### Scenario: A comparison that misses a wrapped error
- **WHEN** a function compares an error with `io.EOF` by `==`
- **THEN** golangci-lint fails and names the file, the line and `errorlint`

#### Scenario: A function that is too complex
- **WHEN** a function has a cognitive complexity of 31, and another one of 30
- **THEN** golangci-lint fails and names the first with `gocognit`, and not the other

#### Scenario: A long fake server in a test
- **WHEN** a function with a cognitive complexity of 31 that ignores the error of `io.WriteString` is in `server_test.go`, or in a package whose folder's name ends in `test`
- **THEN** golangci-lint finds nothing

#### Scenario: A test inside the package it tests
- **WHEN** the package `tally` has a test file of the package `tally`, one of the package `tally_test`, and an `export_test.go` of the package `tally`
- **THEN** golangci-lint fails and names only the first, with `testpackage`

#### Scenario: Many findings of one kind
- **WHEN** a file ignores the error of `os.WriteFile` on 60 lines
- **THEN** golangci-lint names all 60

### Requirement: loom's own code has no finding
golangci-lint, run with `config/golangci.yaml`, SHALL find nothing in loom's main module and nothing in `build/`.

#### Scenario: Both modules
- **WHEN** golangci-lint runs in the repository's root and in `build/`, each time on all packages
- **THEN** it finds nothing and succeeds both times

### Requirement: An exemption names its linter and its reason
golangci-lint, run with `config/golangci.yaml`, SHALL refuse a comment that silences it unless the comment names the
linter, gives a reason, and silences something.

#### Scenario: An exemption with a reason
- **WHEN** a comparison that `errorlint` would find has `//nolint:errorlint // the reader never wraps it` on its line
- **THEN** golangci-lint finds nothing

#### Scenario: An exemption that says too little
- **WHEN** that comment is `//nolint:errorlint` without a reason, or `//nolint // the reader never wraps it` without a linter
- **THEN** golangci-lint fails and names the line with `nolintlint`

#### Scenario: An exemption that nothing needs
- **WHEN** a line that no linter finds anything in has `//nolint:errcheck // not needed`
- **THEN** golangci-lint fails and names the line with `nolintlint`
