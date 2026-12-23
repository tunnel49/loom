## Why

A step's patch is checked and then thrown away. The factory's first run is to end in a pull request
that a person can review and merge.

Task: [loom#358](https://github.com/tunnel49/loom/issues/358), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- For a step that works on an issue, finalize pushes the checked patch to a branch of the step's own and
  opens a pull request that closes the issue.
- The pull request follows `docs/conventions.md`, so the repo's title and description check passes.
- finalize signs in as a GitHub App of its own, for which no private key is stored.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: modifies "The finalize job checks the step's patch", which now gets a token that can
  write once the patch has passed. Adds "A step on an issue ends in a pull request" and "The pull request
  follows the conventions". "Pushed only to the step's own branch" moves here from the change
  `add-agent-sandbox`.

## Impact

- `.github/workflows/sandbox.yaml`, `internal/finalize`, `internal/result`, `internal/prepare` (hands on
  the issue's title), `apps/finalize.json`, docs.
- Operator: create the App, install it on loom-e2e and let this workflow sign in as it.
- Not here: the agent's report in the pull request, which act doesn't hand on yet.
