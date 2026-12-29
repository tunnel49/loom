## Why

A reviewer runs the repository's tests in a copy that it can't write in, so tests that write beside themselves fail there whatever the
reviewed change is. In loom these are the tests of `internal/finalize`: they stop with `remove agent-report.md: permission denied`. On
2026-12-29 a run of all of loom's Go tests as an agent has them, in folders it can't write in, had 17 failing tests, all in that
package and all with that message. Each reviewer that runs them has to find out that the change isn't at fault, and its prompt tells it that
the copy can't be changed.

Nothing is gained by that. Only the findings leave a reviewer's sandbox, never a file of its copy.

Task: [loom#1038](https://github.com/tunnel49/loom/issues/1038), part of [loom#1033](https://github.com/tunnel49/loom/issues/1033).

## What Changes

- The definitions of `review`, `review-general` and `review-with-history` have `writable: ["/"]` in place of `readable: ["/"]`. What is
  writable is also read, so they open the same files.
- A definition may make every path writable when its result is findings, and only then. Today every definition that does so is refused.
- The prompt of the reviewers says that they can write anywhere in their copy, and that it is thrown away.

## What a reviewer is told

In `config/sandbox/prompt-findings.md`, the second paragraph, which begins with "You work in a copy of the repository", becomes, word for word:

> You work in a copy of the repository. You can run things there, and write anywhere in it and in `/tmp`. When you finish, the factory takes the list of findings you hand back, and throws away the copy and all else that you wrote. Nobody can answer questions while you work.

The rest of the prompt stays, and so do the reviewers' instructions.

## Limits to hold to

- Reviewers keep the tools Bash and Read, and write through Bash.
- `discuss` and `split` hand back no patch either, but stay as they are: their copy is read-only, and `prompt-answer.md` and
  `prompt-tasks.md` don't change. The definitions and the prompt of the other Steps don't change either.
- The tests of `internal/finalize` aren't changed to get round this.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`
- `sandbox-definition`
- `review-step`

## New sentences

None. The scenario "What the review agent finds" uses sentences that the glossary has. `the agent changed no file` is still used by
`split-step`.

## Impact

- `internal/definition`, `config/sandbox/`, the tests of `internal/act`, `internal/definition` and `internal/workspace`, and `docs/sandbox.md`. No
  workflow file changes.
- The code that builds the workspace already makes a folder writable when the definition opens it whole, also one that holds only folders. It does
  so for the root only when a file stands directly in it. A review always has one there, `change.diff`.
- `TestReviewSpec` in `internal/act`, which runs the spec `review-step`, has to name this Change too. Without it, the scenario runs as it was before.
- Tests that start the containers skip themselves in the sandbox of the agent that builds this. ci runs them. Such a task is done when its test is
  written and compiles, and the agent's report says that it hasn't run.
- This keeps to the decision that the sandbox is guarded by narrow lists of what is allowed, and never by a list of what is forbidden: the
  opening is named in each reviewer's definition.
- **After the merge, by hand:** look at the log of a real review that ran all of loom's Go tests. Those of `internal/finalize` don't fail with
  `remove agent-report.md: permission denied`. The reviews of the pull request that builds this can't show it yet, since definitions and prompts
  are read from `main`.
