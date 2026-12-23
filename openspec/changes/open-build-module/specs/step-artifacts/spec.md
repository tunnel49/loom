## MODIFIED Requirements

### Requirement: The Go modules a commit needs come with it
For every `go.mod` in the commit that the step's definition opens, the prepare job SHALL hand on, beside the
commit's files, the Go modules that it names and the code of its module needs, each checked against the `go.sum`
beside it. When it can't, it SHALL upload nothing.

#### Scenario: A commit that needs another module
- **WHEN** the prepare job runs for a step that opens `go.mod`, and a commit whose code uses another module
- **THEN** that module's code is among the files handed on, where Go finds it with no network

#### Scenario: A commit with two Go modules
- **WHEN** the prepare job runs for a step that opens `go.mod` and `build/go.mod`, and a commit where the code of each uses another module
- **THEN** what each needs is among the files handed on, where Go finds it with no network from that module's folder

#### Scenario: A step that opens one of two Go modules
- **WHEN** the prepare job runs for a step that opens `go.mod` and not `build/go.mod`, and a commit that has both
- **THEN** it hands on what the module in the root needs, and downloads nothing for the one in `build/`

#### Scenario: A module that isn't the one in go.sum
- **WHEN** a module that the commit needs isn't the one its `go.sum` names
- **THEN** the job fails, its log holds Go's own message, and nothing is uploaded

#### Scenario: A module that can't be had
- **WHEN** a module that the commit needs can't be downloaded
- **THEN** the job fails, its log holds Go's own message, and nothing is uploaded

#### Scenario: A step that doesn't open go.mod
- **WHEN** the prepare job runs for a step that doesn't open `go.mod`
- **THEN** it downloads no module, and hands on the commit's files alone
