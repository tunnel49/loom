## Why

The factory refuses the Tasks it files itself until a person has edited each one, because `github-actions[bot]`, the name it files them under, has no
role in loom. On 2026-12-28 that stopped the designs of three Tasks ([run](https://github.com/tunnel49/loom/actions/runs/52350905359)).

Task: [loom#1007](https://github.com/tunnel49/loom/issues/1007).

## What Changes

- A Step works on an issue in loom that `github-actions[bot]` opened and whose title and text nobody has changed since, that name included.
- For every other issue, today's check and its messages stay.

GitHub's GraphQL API gives this name as the login `github-actions` with the `__typename` `Bot`. The stand-in in `internal/prepare/githubtest` has to
answer the same way; today it gives an issue's writers no `__typename`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: one exception and three scenarios in "Only an issue from someone with Write in loom reaches the agent".

## Impact

`internal/prepare`, `docs/sandbox.md` and `docs/factory-loop.md`. By hand: a line in decision record 0007, and the comments in `sandbox.yaml` and
`build.yaml` that say who must have written the issue.
