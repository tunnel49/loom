## Why

ci takes 14 to 20 minutes on a change of code, up from 5 on 24 December
([measured](https://github.com/tunnel49/loom/issues/560#issuecomment-8242678243)). Two whole test suites run a second time there, inside the
agent's container: `tests/run.sh`, and the tests in `build/`, 387 seconds as one test. They were meant to show that the image has
`jq` and Temporal's server. The image's build shows that already: it installs both, and stops when a download isn't the pinned one.

## What Changes

- The two tests that repeat a suite go, and so do the sentences that promise them. The suites still run in ci's own jobs.
- That `LOOM_TEMPORAL` names a program that starts in the container keeps its test, and gets a scenario of its own.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`

## Impact

- `internal/buildtestsincontainer/`, `internal/container/` and two test files in `build/`. Nothing that runs in production changes.
- A test in one of the suites that works in ci and not in the agent's container is no longer found in ci. The agent that next runs it finds it.
