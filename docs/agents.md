# The agents without Temporal

One section for each agent that GitHub events start directly: implement, fix, chat and merge.
The header comment of each workflow file has the full detail, including which `claude-code-action@v1` inputs were checked and why. Caller workflows are in
[usage.md](usage.md#caller-workflows). The factory's Flows and Steps are in
[design.md](design.md).

All agents: never run on forks or `pull_request_target`, one job per ticket (`concurrency:`),
`timeout-minutes` on every job, and Claude's output kept out of the public logs (only its final
error is printed). implement, fix and chat get [conventions.md](conventions.md) through the
`conventions` action (ADR 0011), so their branches, PR titles and descriptions follow the same
rules as everyone else's.

## implement: turn a queued issue into a PR

[`.github/workflows/implement.yaml`](../.github/workflows/implement.yaml)

| | |
|---|---|
| Does | Implements an issue on `implement/<issue>-<slug>`, runs the tests, opens a PR with `Closes #<issue>` |
| Trigger | `issues: labeled` with `loom:queued`; in loom itself directly, with no caller (#93) |
| Operator check | First step: whoever added the label has the Admin or Maintain role (operator action, ADR 0007); the job `if:` only filters on the label and skips bots |
| Caller permissions | `contents`, `issues`, `pull-requests`: write; `id-token: write` |
| Secrets | `CLAUDE_CODE_OAUTH_TOKEN` or `ANTHROPIC_API_KEY` (one of them, ADR 0003) |
| Inputs | none |
| Limits | 60 min, `--max-turns 60` |
| Labels | `loom:queued` → `loom:working` |
| Issue comments | Adds "implement started" with the run link, then the outcome, to the issue's "Loom runs" comment (created on first use) |
| Fails to | `loom:stuck` with a comment, when no PR is open at the end (Claude failed, or stopped to ask questions) |

## fix: fix CI

[`.github/workflows/fix.yaml`](../.github/workflows/fix.yaml)

| | |
|---|---|
| Does | Reads ci's failed logs, pushes a fix to the implement PR's branch |
| Trigger | `workflow_run` of `ci`, conclusion `failure`, on a `pull_request` from an `implement/*` branch |
| Operator check | **Exception:** the actor is claude[bot]. Instead the gate step requires the PR to be opened by claude[bot], the issue to be `loom:working`, last added by implement (github-actions[bot]) or an operator; the ci run started by claude[bot] or an operator; and the failed commit still the branch tip. Uses `allowed_bots: claude[bot]` |
| Caller permissions | `contents`, `issues`, `pull-requests`: write; `actions: read`; `id-token: write` |
| Secrets | as implement |
| Inputs | `max_attempts` (default 3) |
| Limits | 45 min, `--max-turns 40`; may not touch `.github/workflows` or weaken tests |
| Labels | `loom:working` → `loom:stuck` on give-up |
| Issue comments | Adds each attempt with its run link, then the outcome, to the issue's "Loom runs" comment; the attempt-count comment goes on the PR |
| Fails to | `loom:stuck` when attempts are used up or a run pushes nothing (comment on PR and issue) |

## chat: answer `@claude`

[`.github/workflows/chat.yaml`](../.github/workflows/chat.yaml)

| | |
|---|---|
| Does | Answers `@claude` in a tracking comment; on request commits to the PR branch, or to a new `chat/issue-<n>-*` branch with a "create PR" link |
| Trigger | `issue_comment`, `pull_request_review_comment` (created), `pull_request_review` (submitted) containing `@claude` |
| Operator check | First step: the commenter has the Admin or Maintain role (operator action, ADR 0007), else the run fails; `if:` skips bots, and no `allowed_bots`, so claude[bot] can't trigger it; only comments by the asking operator and Loom's bots reach Claude's context |
| Caller permissions | `contents`, `issues`, `pull-requests`: write; `actions: read`; `id-token: write` |
| Secrets | as implement |
| Inputs | none |
| Limits | 45 min, `--max-turns 40`. On implement PRs (bot-authored) Claude can edit and push but not run tests or package managers; ci tests the push. Never opens PRs |
| Labels | none |
| Fails to | the tracking comment shows the error; no label change |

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
