## Why

A build reviews only the change it has just made. So a review can't be repeated on the same commit, two reviewers can't be
compared, and a reviewer can't be tried on a commit whose faults are known beforehand. Such commits are what the reviewers'
instructions are to be tested on.

Task: [loom#532](https://github.com/tunnel49/loom/issues/532), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- A flow `review` in `build/` has a commit that already exists reviewed, for the issue it is told. It writes no code and
  opens no pull request.
- The form's job takes the commit from `COMMIT` and hands it to the flow.

## Capabilities

### New Capabilities

- `commit-review`: the flow that has a commit reviewed.

### Modified Capabilities

None.

## Impact

- `build/` and `docs/factory-loop.md`. It is built after the form can start any flow by its name
  ([loom#476](https://github.com/tunnel49/loom/issues/476)).
- `build.yaml` gets a field `commit`, empty unless it is filled in, and passes it to the job as `COMMIT`. That is a workflow
  file, so it is a small pull request by hand, once this change is built.
- A build and this flow use the same code to start a review, follow it and read what it found. A build stays as it is.
- The flows and the job share one type for what a flow works on. The commit is a new part of it, empty for a build. A build
  that is open in Temporal when this is merged goes on.
- When a lost job's flow is finished first, it is the one asked for only if the commit is the same too.
- The same commit can be reviewed again: two reviews of it are two flows, one after the other.
- The findings are public, so the flow keeps to the repositories whose changes a build has reviewed: today loom-e2e.
- The sandbox takes a commit of the repository, by its SHA, and fails with git's own message on one that it can't get.
- The review sees what the commit changed from its parent, so a branch of several commits isn't reviewed as a whole.
