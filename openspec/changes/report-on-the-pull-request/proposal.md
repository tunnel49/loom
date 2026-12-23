## Why

A pull request that the factory opens says nothing of what its agent wrote about the work: what it tested,
what it couldn't, what it left out. It only links to the run, where the report is at the end of the act job's
log. Whoever reviews the change should have it on the pull request.

Task: [loom#380](https://github.com/tunnel49/loom/issues/380), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The act job hands on the agent's report, encrypted, beside the patch.
- The finalize job puts it in a comment on the pull request it opens.

It is a comment because the description becomes the commit message on `main`, where a `Closes #1` in the report
would count.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-artifacts`: modifies "The act job hands back the step's patch".
- `step-result`: adds "The pull request shows the agent's report". It takes the place of "The agent's report is
  shown as text" in the change `add-agent-sandbox`.

## Impact

- `internal/act`, `internal/finalize` and `internal/result`, which has a function, used by nothing yet, that
  fences such a text and limits its size. What it says around the report is to fit a comment.
- The workflow files stay as they are, and do as follows. The act job uploads every file in `UPLOAD_DIR` as
  one artifact, which finalize downloads whole to `ARTIFACT_DIR`. Finalize then runs `cmd/finalize` twice on one
  machine. The first run has `ARTIFACT_DIR` and can decrypt; the second opens the pull request, and has GitHub's
  token but neither of those. Both have GitHub's own `RUNNER_TEMP`, a folder that is emptied when the job ends.
- The token may comment on a pull request through `POST /repos/{owner}/{repo}/issues/{number}/comments`.
- Claude Code's last line of output is a JSON object with `"type":"result"`, whose `result` is the report. When
  the agent failed there is no patch either, and nothing is handed on.
- `docs/sandbox.md` is brought up to date after the code, and so is the description's sentence that points to
  the log if it no longer holds.
