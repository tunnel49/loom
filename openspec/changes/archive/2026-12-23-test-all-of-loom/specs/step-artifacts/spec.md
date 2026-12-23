## ADDED Requirements

### Requirement: The Go modules a commit needs come with it
When the step's definition opens the commit's `go.mod`, the prepare job SHALL hand on, beside the commit's
files, the Go modules that `go.mod` names and the commit's code needs, each checked against the commit's
`go.sum`. When it can't, it SHALL upload nothing.

#### Scenario: A commit that needs another module
- **WHEN** the prepare job runs for a step that opens `go.mod`, and a commit whose code uses another module
- **THEN** that module's code is among the files handed on, where Go finds it with no network

#### Scenario: A module that isn't the one in go.sum
- **WHEN** a module that the commit needs isn't the one its `go.sum` names
- **THEN** the job fails, its log holds Go's own message, and nothing is uploaded

#### Scenario: A module that can't be had
- **WHEN** a module that the commit needs can't be downloaded
- **THEN** the job fails, its log holds Go's own message, and nothing is uploaded

#### Scenario: A step that doesn't open go.mod
- **WHEN** the prepare job runs for a step that doesn't open `go.mod`
- **THEN** it downloads no module, and hands on the commit's files alone
