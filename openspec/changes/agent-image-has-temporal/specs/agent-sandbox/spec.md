## ADDED Requirements

### Requirement: The tests in build/ find Temporal's server in the agent's container
The agent's image SHALL hold Temporal's local server, and `LOOM_TEMPORAL` SHALL name its program in the agent's container for every Step.
There, from a cold start and with no network but the container's own localhost, each test in loom's `build/` SHALL have the same result as in
ci. `go test -timeout 5m ./...` in `build/` SHALL end there without reaching its time limit.

#### Scenario: Loom's tests in build/ in the agent's container
- **WHEN** `go test -timeout 5m ./...` runs in `build/` in the agent's container under gVisor, with loom's repository in the workspace as the Step `implement` opens it, at a commit whose tests in `build/` pass in ci
- **THEN** every test passes within the time limit, and none skips itself for want of Temporal's server

### Requirement: The image has the Temporal that ci runs
Temporal's server SHALL have the same version and SHA-256 in the agent's image as in `.github/workflows/ci.yaml`. The image SHALL be built only
with a download that has that SHA-256.

#### Scenario: The image and ci pin another Temporal
- **WHEN** a commit pins another version or another SHA-256 of Temporal's server in `images/agent/` than in `.github/workflows/ci.yaml`
- **THEN** loom's Go tests fail, and the failure names both places and what differs

#### Scenario: Another file in the place of Temporal's server
- **WHEN** the agent's image is built, and the download of Temporal's server has another SHA-256 than the pinned one
- **THEN** the build fails, and there is no image
