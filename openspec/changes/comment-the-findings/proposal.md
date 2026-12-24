## Why

A build has its change reviewed by an agent, but the findings are only on the page of the review's own run. Whoever opens
the pull request to approve it sees nothing of them, not even that there was a review. A finding that weighs `block` can
so be merged unread.

Task: [loom#525](https://github.com/tunnel49/loom/issues/525), part of
[loom#169](https://github.com/tunnel49/loom/issues/169).

## What Changes

- When a review is done, finalize puts one comment on the open pull request whose newest commit was reviewed.
- It names the reviewer and lists the findings that weigh `block` or `soon`, or says that there are none.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: adds "A review's findings are a comment on the pull request", and modifies "Findings are checked and
  shown", which allowed no token that can write.

## Impact

- `internal/finalize`, `internal/result`, `cmd/finalize` and `docs/sandbox.md`.
- The comment is a second part of the job, as opening the pull request is: `cmd/finalize comment-findings`, run after the
  first part has passed the findings. It gets `STEP`, `REPOSITORY`, `COMMIT`, `RUNNER_TEMP` and `GH_TOKEN`, and GitHub's own
  `GITHUB_SERVER_URL`, `GITHUB_REPOSITORY`, `GITHUB_RUN_ID` and `GITHUB_SHA`, but no key to decrypt with. So the first part leaves the
  findings for it in `RUNNER_TEMP`, as it leaves the agent's report.
- The definition holds the reviewer's question and model, and changes over time. `GITHUB_SHA` is the commit of loom that the
  run's jobs check out, so a link to the file at that commit shows what this review was asked.
- The lines in `.github/workflows/finalize.yaml` that sign in and call it are a small pull request by hand after this one,
  since the factory can't change workflow files. The token may write to the pull requests of that one repository, and not
  to its code. Until then nothing changes for a review.
- `GET /repos/{owner}/{repo}/commits/{sha}/pulls` gives the pull requests that hold a commit, closed ones and ones that have
  moved on included. Each has `state` and `head.sha`.
- The findings are an agent's words, so they go in a code fence, as the agent's report does. There they notify nobody,
  close no issue and show no image.
- They may name a security flaw in code that isn't merged yet. For the repositories whose changes a build has reviewed,
  that is accepted: their pull requests and run pages are public already.
- A second review of the same commit gives a second comment. Nothing is edited or removed.
