Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0005 — The merge agent merges approved implement PRs; no native auto-merge

Date: 2026-12-09 · Status: accepted

## Context
The flow ends with "on approval, auto-merge lands it", but nothing enabled auto-merge, and
issues kept `loom:working` after their PR merged (loom-e2e #1, #3). GitHub's native auto-merge
has two problems here:
- A workflow can only enable it with GITHUB_TOKEN. The merge is then made by
  github-actions[bot], and events caused by GITHUB_TOKEN start no workflows, so no
  `pull_request: closed` run could clear the labels afterwards.
- On a repo without branch rules (repo-setup not run, or a rule removed), enabling auto-merge on a
  PR with no pending requirements merges it at once, without review.

## Decision
A reusable workflow, **merge**, merges a `implement/*` PR itself when, for its current head
commit, the operator's latest review is an approval of that commit and the latest `ci`
check run succeeded. It runs on both events that can complete that pair: the operator's
approval (`pull_request_review`) and ci finishing (`workflow_run`). In the same job it
closes the issue (closing keywords don't fire for a GITHUB_TOKEN merge, seen on loom-e2e #9),
clears `loom:*` from it and deletes the branch. A second job clears the labels when the
operator merges an implement PR by hand (`pull_request: closed`, actor = operator).

## Consequences
- The repo setting "Allow auto-merge" is not needed; branch rules still apply to merge's merge.
- Safe without branch rules: merge checks approval and ci itself.
- Any push after approval (e.g. fix) needs a new approval before the merge agent merges.
- The merge commit is pushed by github-actions[bot], so `push` workflows on the default
  branch do not run for it. If a product needs deploy-on-merge, merge with an App token instead.
