## Why

Loom's specs are to be converted into another form, and the folder `openspec/` goes with that. Specs are for Behaviour: what a user of loom can
observe from outside. Eleven scenarios say nothing of that kind. They say that loom's own tests pass or fail, which versions are pinned, or
what is in the agent's image. Dropped now, they needn't be converted or approved again, and the pull request that converts the rest can leave
every word as it is.

Task: [loom#1239](https://github.com/tunnel49/loom/issues/1239), part of [loom#1200](https://github.com/tunnel49/loom/issues/1200).

## What Changes

- The eleven scenarios below go from the specs. Six requirements that have no other scenario go with them.
- Everything that checked them stays. Their tests no longer name a scenario.
- A new page, `docs/dropped-scenarios.md`, holds the list with the reasons, so that it can still be read without `openspec/`.

## The scenarios that go

The last one is from the spec `implement-step`, all others are from `agent-sandbox`. The tests are in `internal/container`.

| Scenario | What it said | Why it goes | What still checks it |
|---|---|---|---|
| The image and ci differ | When the image and ci pin another version or hash of Deno, OpenSpec or a package below it, loom's Go tests fail and name the files. | Pinned versions: all that happens is that loom's own tests fail. | `TestAgentImageAndCiPinTheSame` |
| A download that isn't the pinned one | The image isn't built when Deno or a package of OpenSpec has another hash than the pinned one. | Pinned versions: only loom builds the image, and agents stay in the one they had when a build fails. | `TestAgentImageBuildRefusesOtherDeno`, `TestAgentImageBuildRefusesOtherPackage` |
| Another file in the place of jq | The image isn't built when `jq` has another SHA-256 than the pinned one. | Pinned versions: only loom builds the image, and agents stay in the one they had when a build fails. | `TestAgentImageBuildRefusesOtherJq` |
| The agent starts Temporal's program | The program that `LOOM_TEMPORAL` names in the agent's container answers with its version. | What is in the image: Temporal's server is there only for loom's own tests in `build/`. | `TestAgentImageSetsLoomTemporal` |
| The image and ci pin another Temporal | When the image and ci pin another version or SHA-256 of Temporal's server, loom's Go tests fail and name both places. | Pinned versions: all that happens is that loom's own tests fail. | `TestImageAndCiPinTheSameTemporal` |
| Another file in the place of Temporal's server | The image isn't built when Temporal's server has another SHA-256 than the pinned one. | Pinned versions: only loom builds the image, and agents stay in the one they had when a build fails. | `TestAgentImageBuildRefusesOtherTemporal` |
| Another file in the place of Rust | The image for Rust isn't built when Rust's archive has another SHA-256 than the pinned one. | Pinned versions: only loom builds the image, and agents stay in the one they had when a build fails. | `TestRustImageBuildRefusesOtherRust` |
| The linters' tests in the agent's container | `go test ./internal/golangci` passes in the agent's container and skips nothing, and golangci-lint there has the version that `config/golangci.yaml` names. | Loom's own tests, and a pinned version. That an agent hears of what the linters find stays in the spec. | `TestAgentImageRunsTheLintersTests` |
| The image and the list name another version | When the image and `config/golangci.yaml` name another version of golangci-lint, loom's Go tests fail and name both. | Pinned versions: all that happens is that loom's own tests fail. | `TestImageAndListNameTheSameGolangciLint` |
| Another file in the place of golangci-lint | The image isn't built when golangci-lint's release has another SHA-256 than the pinned one. | Pinned versions: only loom builds the image, and agents stay in the one they had when a build fails. | `TestAgentImageBuildRefusesOtherGolangciLint` |
| The agent tests all of loom | When the implement step's agent runs `go test ./...` in loom, every package is built, and every test passes or says what it lacks. | Loom's own tests. That an agent can build and test a Go repository stays in the spec. | No test did. It was tried by hand when it was written. |

## Limits to hold to

- In the tests, only comments change. No test, assertion, message or check goes or changes, and none moves.
- Nothing in `images/` changes, comments included: a change there makes loom publish new images.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`
- `implement-step`

## What to know when building it

- "The agent tests all of loom" shares its requirement with two scenarios that stay. Finalize refuses a modified requirement that leaves out a
  scenario, so that requirement is removed and added again under a new name, with the same text and the two scenarios word for word.
- Tests in `internal/container` that build or run the image skip themselves without Podman or gVisor. Ci runs them.

## Impact

- Comments in `internal/container` and `internal/act`, `docs/dropped-scenarios.md` and `docs/sandbox.md`. Nothing that runs changes.
- With the six requirements go sentences that no scenario showed: that `jq` is on the `PATH` for every Step, and that neither npm nor npx is used
  for OpenSpec. `docs/sandbox.md` has both already.
