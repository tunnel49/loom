## Why

An agent that changes the code in `build/` can't see whether it broke what runs on Temporal. The tests there that need Temporal's
local server skip themselves in the agent's container, which has none. Run there on 2026-12-29, 66 tests skipped themselves, and
`go test` said `ok` all the same. Ci on the pull request is the first to run them, and by then the agent has ended.

Task: [loom#999](https://github.com/tunnel49/loom/issues/999), part of [loom#975](https://github.com/tunnel49/loom/issues/975).

## What Changes

- The agent's image has Temporal's local server, and sets `LOOM_TEMPORAL`, the variable by which the tests in `build/` find it.
- A test in ci runs the tests in `build/` in the agent's container under gVisor.
- A test fails when the image and ci don't pin the same server.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`

## Limits to hold to

- The server is the program `temporal` of Temporal's CLI, from the release that the job `build` in `.github/workflows/ci.yaml` downloads.
  Neither npm nor npx is used to get it.
- It is in the image that `images/agent/` defines, which all Steps share, and the image itself sets `LOOM_TEMPORAL`. No Step's definition
  and no argument of the container is needed for it, so an image for another language that is built on that one has it too.
- It is pinned for x86_64 alone, as in ci. On any other machine the image's build stops.
- Nothing is taken out of the image.
- Nothing in `.github/` changes: a person writes what goes there.
- `config/sandbox/agent-image` stays as it is. The new image has a digest only once `main` has built it.
- `go test -timeout 5m ./...` is what the Step `implement` runs by itself in `build/`. That command, its 5 minutes and the 900 seconds
  that its hook has for the root and `build/` together stay as they are.
- The test that runs `build/`'s tests in the container is alone in a Go package, whose name says what it runs. Ci calls `go test` without
  `-v`, which shows nothing that a passing test prints, only a line with the package and its time. That line is how ci's log
  shows that these tests ran there and how long they took, the building of the image included.

## What to know when building it

- The container's file system is read-only but for the workspace, `/tmp` (1 GB) and `/home/agent` (2 GB). The last two are empty folders
  mounted over the image's, so the server can't be in either. The agent runs as the user 64000.
- Ci's checkout has no `build/vendor/`, and the container has no network. So the test first gets the modules with `go mod vendor`, as the
  prepare job does, in a copy of the repository and not in the checkout.
- The sandbox of the agent that builds this has no network, Podman or gVisor to start a container with, and its image has no Temporal yet.
  The tests that build or run the image skip themselves there, as the others of that kind do, and run in ci. The task for such a test is
  done when the test is written and compiles, and the agent's report says that it hasn't run. The test that compares the pins needs none
  of these and runs there.
- Nobody has run the server under gVisor yet, or measured the tests with it there. Ci runs 12 of them at once (`-parallel 12`), because
  they mostly wait for Temporal. The plain command runs as many as there are cores. If ci shows that they don't end in 5 minutes,
  the tests in `build/` may set by themselves how many run at once, and those against Temporal's server may wait less for it than
  production does. No test is left out, and what each checks stays. (Added when ci had measured it: one test alone waits 5 minutes
  for lost jobs, with production's heartbeat of 30 seconds, so running more at once isn't enough.)
- The 900 seconds are enough if the 5 minutes are. In an agent's container on 2026-12-29, from a cold start, the root took about 160
  seconds and `build/` 50, of which 35 went to building.

## Impact

- `images/agent/`, tests in `internal/`, and `docs/sandbox.md`. Tests in `build/` only if they take too long.
- A newer Temporal is from now on taken in `images/agent/` and `.github/workflows/ci.yaml` in the same pull request. The test
  says so when one is forgotten. The factory's agents can't change the second file, so a person or a Claude session does it.
- **Before the merge, by hand:** see that the pinned release is at least 7 days old. The agent has no network to look it up.
- **After the merge, by hand:** a pull request puts the new image's digest in `config/sandbox/agent-image`. Agents have the server
  from then on.
