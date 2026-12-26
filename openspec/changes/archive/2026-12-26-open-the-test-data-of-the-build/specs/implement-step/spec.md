## MODIFIED Requirements

### Requirement: The implement step opens the module in build/
Where a repository has a Go module of its own in `build/`, the implement step's agent SHALL be able to change and add
Go files directly in `build/` and anything under `build/cmd/` and `build/testdata/`, and to build and test that module. It
SHALL be able to read, and not change, the module's `go.mod`, its `go.sum` and the modules they name.

#### Scenario: The agent changes the module in build/
- **WHEN** the module in `build/` uses another module, and the implement step's agent changes a Go file there, adds a test beside it and runs `go test ./...` in `build/`
- **THEN** the module is built, its tests run, the agent gets their results, and the patch holds the two files and no other change

#### Scenario: The agent changes the module's test data
- **WHEN** a test in `build/` passes only with what the agent writes to a file under `build/testdata/`, and the implement step's agent changes that file, adds another one beside it and runs `go test ./...` in `build/`
- **THEN** the agent gets the result that the test passes, and the patch holds the two files and no other change

#### Scenario: The agent changes a dependency
- **WHEN** the implement step's agent tries to change `build/go.mod` and a file of a module that it names
- **THEN** both changes are refused, and the patch holds neither
