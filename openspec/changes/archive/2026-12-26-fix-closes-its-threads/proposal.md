## Why

Each serious finding of an AI reviewer is a review thread that holds the merge until someone resolves it. The factory's step
`fix` can put the faults right, but it says so only in one report on the pull request. A person then has to match that report
with the threads and resolve each by hand, also when nothing in it needs a person. The reviewers often find the same fault: in
the first twelve pull requests that three of them looked at, they wrote 39 findings for 23 faults. All of those would be
threads to close.

Task: [loom#681](https://github.com/tunnel49/loom/issues/681), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- The agent of the step `fix` hands back an answer to each open thread of the reviewers: that it is fixed, or that it is for a
  person, and why.
- Once the fix is pushed, the factory writes each answer in its thread, and resolves the threads that are fixed. The others
  stay open.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `fix-step`: adds "The fix step's agent answers each open thread".
- `step-result`: adds "A fix's answers go in the threads" and "Only a fixed thread of the factory's is resolved".
- `step-artifacts`: modifies "The act job hands back the step's patch", since the answers are handed on beside the report.

## Impact

- `internal/act`, `internal/prepare`, `internal/finalize`, `internal/github`, `config/sandbox/fix.yaml` and `docs/sandbox.md`.
  No workflow file changes: the act job's artifact is uploaded as a whole, and the token that pushes a fix has the rights to
  write in a pull request and to the code. GitHub asks for the second to resolve a thread
  ([discussion](https://github.com/orgs/community/discussions/204269)).
- The agent hands the answers back in a form of their own, as a review's agent hands back its findings: with Claude Code's
  `--json-schema`, whose output is in the last line as `structured_output`. The report is then a part of that form.
- The finalize job isn't told what the prepare job read. So a thread is named by the ID of its first comment, which the agent is
  told and hands back, and the finalize job looks for it among the pull request's threads. An agent can hand back any
  number, and the finalize job acts on none that isn't an open thread of the factory's on that pull request.
- `POST /repos/{owner}/{repo}/pulls/{number}/comments/{comment_id}/replies` answers in a thread, with the ID of its first
  comment. GraphQL's `reviewThreads` gives that ID as `databaseId`, and `resolveReviewThread` takes the thread's own `id`.
- The App starts no threads today but the reviewers'. The threads for what a person has to try are started by whoever finishes
  the pull request, so the step leaves them alone.
- That a thread is fixed is the agent's own word. What checks it is the review of the new commit
  ([loom#726](https://github.com/tunnel49/loom/issues/726)): a fault that is still there comes back as a new thread. When that
  review fails, the thread stays resolved, and the person who approves the pull request sees the answer in it.
- When the agent changes nothing, since it thinks that every finding is wrong, the step fails as it does today. Nothing is
  answered then, and its reasons are in the log.
- It is built after the changes `fix-reads-open-threads` and `review-the-fix`.
