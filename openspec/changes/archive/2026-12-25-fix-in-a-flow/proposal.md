## Why

The step `fix` goes on with a pull request that the factory opened, when people have written there what is wrong with it.
It can't be used yet. Every step of the factory runs in a Temporal flow, and Google refuses a sandbox run that no flow
started. The step also takes the newest commit of the pull request, which someone would have to look up.

Task: [loom#536](https://github.com/tunnel49/loom/issues/536), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- A flow `fix` in `build/` finds the open pull request that the factory opened for a Task, runs the step `fix` on its newest
  commit, and ends with a link to the pull request.
- When there is no such pull request, or nothing to fix, it fails and says so.

## Capabilities

### New Capabilities

- `pull-request-fix`: the flow that has a pull request of the factory's fixed.

### Modified Capabilities

None.

## Impact

- `build/` alone, and `docs/factory-loop.md`. The form of `build.yaml` takes the name of any flow in `build/`, so no
  workflow file changes.
- `build/` already starts a step's run, follows it, stops it, says which of its jobs failed and why, and reads which pull
  request it hands on. The flow is those parts for one step on a commit, and leaves the other flows as they are.
- `GET /repos/{owner}/{repo}/pulls?state=open&per_page=100` gives the open pull requests, the newest first, 100 at most. The
  factory's for issue 7 has `user.login` `tunnel49-loom-finalize[bot]`, `base.ref` `main`, a `head.ref` that begins with
  `implement/7-`, and `head.repo.full_name` of the repository itself. `head.sha` is its newest commit. The build's token
  may read this in tunnel49's public repositories.
- A Task has two such pull requests when it was built again after its title changed.
- The step's own prepare job finds out whether there is anything to fix, and checks the commit again. When there is
  nothing, it fails before an agent starts, with a message that says so.
- The fixed commit isn't reviewed by an agent in this change, and ci runs on it as on any other push. The flow waits
  for neither.
