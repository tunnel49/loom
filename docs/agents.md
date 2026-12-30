# The merge workflow without Temporal

`merge.yaml` merges an approved pull request without a Flow: GitHub's events start it, in the repositories that call it. It
runs no model. The header comment of the file has the full detail, and the caller is in
[usage.md](usage.md#caller-workflows). The factory's Flows and Steps are in [design.md](design.md).

It never runs for a fork, handles one branch at a time (`concurrency:`), and has a limit on its time (`timeout-minutes`).

## merge: land and tidy

[`.github/workflows/merge.yaml`](../.github/workflows/merge.yaml) · ADR 0005

| | |
|---|---|
| Does | Merges an `implement/*` PR when an operator's latest review approves the head commit (and no operator requested changes) and ci passed on it, as a squash commit: title = PR title + ` (#PR)`, message = the PR description (a signature after a last `---` line dropped), plus a `Closes #N` footer for each linked issue the description doesn't name (ADR 0011); then closes the issue with a "Done in #PR" comment, clears `loom:*`, deletes the branch. `tidy` job clears labels after a manual merge |
| Trigger | `pull_request_review` (submitted), `workflow_run` of `ci` (completed), `pull_request` (closed) |
| Operator check | Roles checked in the job's steps (ADR 0007). Review: the reviewer is an operator. **Exception** on `workflow_run`: actor is claude[bot] (or an operator), so authority comes from an operator's approval of the exact head commit. Manual merge: the merger is an operator |
| Caller permissions | `contents`, `pull-requests`, `issues`: write; `checks: read` |
| Secrets | none (runs no model) |
| Inputs | `merge_method` (default `squash`), `ci_check` (default `ci`) |
| Limits | 10 min. Merge is by github-actions[bot]: no `push` workflows run for it and `Closes #` doesn't fire (merge closes the issue itself). Skips drafts and non-`implement/*` branches |
| Labels | removes `loom:queued`, `loom:working`, `loom:stuck` |
| Fails to | nothing: every unmet condition is a skip, with the reason in the run summary |
