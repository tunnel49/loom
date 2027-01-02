## Why

When the Step `fix` has put a pull request right, its agent says for each open finding whether it is fixed, and the factory closes the
threads of those that are. That is the agent's own word. The reviewers that then look at the new commit can't check it: they get the
whole change of the pull request since `main`, and are told neither what the fix changed nor which findings it was meant to solve.

The factory is to try one more reviewer after a fix, which looks at just that. Its definition has no way to ask for either today.

Task: [loom#1249](https://github.com/tunnel49/loom/issues/1249), part of [loom#1241](https://github.com/tunnel49/loom/issues/1241).

## What Changes

- The definition of a reviewer can say `last-fix: true`. Its agent then finds what the fix changed in `fix.diff`, beside `change.diff`,
  and is told the findings that were open when the fix began, also those that the fix closed.
- No definition asks for it yet, so nobody sees a difference.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`

## Limits to hold to

- No file in `.github/` changes, and none in `config/sandbox/`. A definition there whose result is findings runs as a reviewer after every
  build and fix, so the new reviewer is a Task of its own.
- Findings of the weight `note` aren't told. They have no thread, so nothing says whether they are open.
- Nothing checks that the reviewed commit is a fix. `fix.diff` holds what that commit changed from its parent, whatever made it.

## What to know when building it

- The prepare job's checkout holds the commit and its parent. `fix` always adds one commit to the one it began with.
- The prepare job already reads a pull request's threads, and the roles of those who wrote in them, for the Step `fix`, with the
  same token. All threads that the factory's App starts are reviewers' findings.
- GitHub says whether a thread is closed, and not when that happened. But the finalize job closes a thread only after it has written the
  fix's answer in it, and it answers only in open threads. That answer is a comment of the App's that links the pushed commit by its
  full ID (`answerBody` in `internal/finalize/threads.go`). So a closed thread with such an answer for the reviewed commit was open when
  the fix began, and one without it counts as closed before. That also holds for one that a person closed without such an answer,
  during the fix or after it: they want it left alone.
- The other reviewers run at the same time, and their threads on the same commit can turn up at any moment. Reviewers start
  only once the commit is pushed, so these threads are younger than the commit's `committedDate`.

## Impact

- `internal/definition`, `internal/prepare` and `docs/sandbox.md`.
