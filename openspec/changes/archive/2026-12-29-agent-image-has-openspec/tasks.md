# Tasks

All scenarios are those that this Change adds to the spec `agent-sandbox`.

## 1. OpenSpec in the agent's image

- [x] 1.1 Scenario "Loom's own specs and Changes"
- [x] 1.2 Scenario "A requirement that is too long"

## 2. The same as in ci

- [x] 2.1 Scenario "The image and ci differ", for the version of Deno, its hash, `deno.json` and `deno.lock`
- [x] 2.2 Scenario "A download that isn't the pinned one", for Deno and for a package

## 3. Documentation

- [x] 3.1 `docs/sandbox.md` names OpenSpec among what the image holds, and says how it is pinned and that a newer version is taken in
  `images/agent/` and for ci together. Under "A step that proposes" it no longer says that the agent's image has no OpenSpec
