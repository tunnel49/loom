## Why

The AI reviewers of a pull request write all they found in one ordinary comment. GitHub waits for nothing in it, and nobody
can mark one finding as dealt with. The first eight pull requests that were reviewed so got 28 findings that weigh `block`
or `soon`, spread over up to three comments each. Which of them are fixed, and which nobody looked at, can't be seen there.
`main` already refuses a pull request with an open review thread. So as threads, the same findings hold the merge until each
is dealt with.

Task: [loom#680](https://github.com/tunnel49/loom/issues/680), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- Each finding that weighs `block` or `soon` becomes a review thread on the pull request, at its place where GitHub allows it.
- The reviewer's comment keeps the counts. It holds the text of a finding only when no thread could be made for it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: adds "A finding to deal with is a thread" and modifies "A review's findings are a comment on the pull
  request".

## Impact

- `internal/finalize`, `internal/result`, `internal/github` if it lacks a call, and `docs/sandbox.md`. No workflow file changes:
  the token that writes the comment may write threads too, and it runs after the findings have passed the check.
- `soon` holds the merge as `block` does. The reviewers often give one fault different weights: in
  [PR 675](https://github.com/tunnel49/loom/pull/675) two called it `block` and the third `soon`. Dealt with doesn't have to mean fixed: a thread can be resolved with an answer
  that says why not, or with a link to an issue.
- Whoever deals with a finding resolves its thread, by hand. The factory resolves none in this change. That it fixes and
  resolves them itself is [loom#681](https://github.com/tunnel49/loom/issues/681). GitHub's API asks for the right to write to the code for
  that, which a review's job doesn't have and shall not get.
- `POST /repos/{owner}/{repo}/pulls/{number}/comments` makes a thread. It takes `body`, `commit_id`, `path`, and either `line` with
  `side` `RIGHT`, or `subject_type` `file`. Tried on 2026-12-25: a line near a change and a whole changed file answer 201. A
  line further away, and any file that the pull request doesn't change, answer 422.
- `GET /repos/{owner}/{repo}/pulls/{number}/files` lists the files that the pull request changes.
- A finding's place is free text that an agent wrote, most often `path:line`. Nothing but a path that the pull request changes,
  and a number, is taken from it for the request.
- Two reviewers that find the same fault make a thread each, which happened in four of the eight. A later review that finds it again makes another. Neither is put
  together in this change.
- The required threads are a rule of the organization's ruleset `protected-branches`, for every repository's `main`.
- It is archived after the change `comment-the-findings`, whose requirement it modifies.
