## Why

A serious finding of an AI reviewer becomes a review thread that holds the merge of the factory's pull request
([loom#680](https://github.com/tunnel49/loom/issues/680)). The step `fix` can put such a pull request right, but it is told only
what people with Write wrote there, and leaves out what an App wrote. So a person would have to copy each finding into a
comment of their own first. The first eight pull requests that were reviewed got 28 findings that weigh `block` or `soon`.

Task: [loom#708](https://github.com/tunnel49/loom/issues/708), part of [loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- The agent of the step `fix` is told what stands in each open thread that the factory's reviewers started.
- Such a thread is enough for the step to run, with no comment by a person and no failed check.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `fix-step`: adds "The fix step's agent is told the reviewers' open threads", and modifies "Only what someone with Write in
  loom wrote reaches the fix step's agent" and "The fix step needs something to fix".

## Impact

- `internal/prepare` and `docs/sandbox.md`. No workflow file changes.
- The reviewers' threads are written by the App `tunnel49-loom-finalize`, the same that opens the factory's pull requests.
  GraphQL gives it as an author of the type `Bot` whose login lacks the ending `[bot]`.
- GraphQL's `reviewThreads`, which the step reads already, has `isResolved` for each thread. A thread on a whole file has
  neither `line` nor `originalLine`.
- A thread counts while it is open, whatever its age. So a thread whose fault was fixed and that nobody resolved is told
  again in the next run.
- The step answers no thread and resolves none. People do, as today. That the factory does it itself is
  [loom#681](https://github.com/tunnel49/loom/issues/681).
- A reviewer's text comes from an agent that read the repository, so it can be wrong. What the step can change stays as
  narrow as it is, and its commit is on the pull request that a person or the reviewers look at.
- It is built after the change `findings-as-threads`, which makes the threads.
