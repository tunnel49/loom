# Tasks

All scenarios are those that this Change adds to the spec `agent-sandbox`.

## 1. Temporal's server in the agent's image

- [x] 1.1 Scenario "Loom's tests in build/ in the agent's container"
- [x] 1.2 Scenario "Another file in the place of Temporal's server"

## 2. The same as in ci

- [x] 2.1 Scenario "The image and ci pin another Temporal", for the version and for the SHA-256

## 3. Documentation

- [x] 3.1 `docs/sandbox.md` names Temporal's server among what the agent's image holds, with `LOOM_TEMPORAL`. It says that the image is
  built on x86_64 only, and that a newer version is taken in `images/agent/` and in ci together
