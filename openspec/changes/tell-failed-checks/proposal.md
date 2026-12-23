## Why

The step `fix` is told what people wrote on a pull request. When ci fails, somebody still has to read the log and copy the
error into a comment before the factory can fix it.

Task: [loom#483](https://github.com/tunnel49/loom/issues/483), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The agent of the step `fix` is told which checks failed on the commit it works on, and how each one's log ends.
- A failed check is enough for the step to run. Nobody has to write anything.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `fix-step`: modifies "The fix step needs something to fix", and adds "The fix step's agent is told which checks failed".

## Impact

- `internal/prepare` and `docs/sandbox.md`. No workflow file changes.
- It is built after `fix-own-pull-request`.
- Tried on loom, loom-e2e and tackler, which are public: the prepare job's token, with only `contents: read` and
  `issues: read`, reads `GET /repos/{owner}/{repo}/commits/{sha}/check-runs` and
  `GET /repos/{owner}/{repo}/actions/jobs/{id}/logs`. A check run's `id` is its job's, where its `app.slug` is
  `github-actions`. Other Apps' checks have no such log.
- GitHub answers for a log with a redirect to another host. That address carries its own key and must not get the token.
- A log holds what the pull request's code printed when it ran. That code is the agent's own or was pushed by someone
  who can write to the repository, and the agent that reads it is in the same sandbox as before.
- GitHub masks its secrets in a log, and the logs are public already.
