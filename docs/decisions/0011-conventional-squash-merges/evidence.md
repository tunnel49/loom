Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0011 — Squash merges with Conventional Commit titles

Date: 2026-12-09 · Status: accepted (approved 2026-12-09); amended 2026-12-09: the
commit message is a full Conventional Commit, its body and footers taken from the PR description,
so a merge in the GitHub UI is filled in too

## Context
On its first day loom collected 80 commits on main for 25 PRs: merge commits titled
"Merge pull request #N from tunnel49/claude/project-thread-…", plus every work-in-progress
commit. Branch names said nothing, PRs were stacked or split, and titles used internal step
names. The same will happen in product repos, where Loom's agents open the PRs. The operator
knows Conventional Commits with Jira links from work.

## Decision
- **Squash merges into main.** The `loom-main` ruleset allows only the squash method on the
  default branch and requires linear history. The repo itself keeps all merge methods, since
  branches inside a flow may be merged into each other. Squash and merge commits both default
  to "Pull request title and description"; head branches are deleted on merge.
- **The PR title is a Conventional Commit header**, `type(scope): outcome`. In loom the scope
  is Loom's role name (ADR 0010). The merge appends ` (#PR)`.
- **Issues are linked, and the commit message is set automatically.** Every PR except `chore`
  and `docs` is linked to an issue (`Closes #N` in the description, or under Development). The
  commit message is the PR description, however the PR is merged: GitHub's squash default fills
  it in the UI, and the merge agent uses the same text and adds a `Closes #N` line for each
  linked issue the description doesn't name. GitHub issues play the part of Jira links.
- **The commit is a full Conventional Commit.** Header = PR title + ` (#PR)`; body and footers =
  the PR description under the headings `## What`, `## Why`, `## How`, `## Testing` and an
  optional `## Risks / follow-ups` (amended 2026-12: the content was right but hard to scan without them), then a last paragraph of footers (`Closes #N`,
  `Refs #N`, `BREAKING CHANGE: …`). `pr-title` checks the footer paragraph and that it names the
  issue. Conversation with the reviewer or the agents goes in comments, not in the description. (Before the amendment the body was left blank in the UI; the operator expected
  it to be filled automatically.)
- **One source.** `docs/conventions.md` holds the rules. Claude sessions reach it via
  `CLAUDE.md`; implement, fix and chat get it through the `conventions` action, so they follow
  the same rules in every repo.
- **Enforced by a check.** The reusable `pr-title` workflow checks the title, the description's
  headings and footers and that the PR is linked to an issue (read-only token). repo-setup makes it a required check once a repo has
  it.

## Consequences
- main reads as one line per PR, and `git log --oneline` groups by type and role.
- Local branches don't show as merged after a squash. Delete them after the merge.
- Each product repo needs a `pr-title` caller (in `loom-template` for new repos). repo-setup
  warns and doesn't require the check until the caller is there, so merges aren't blocked.
- A merge in the GitHub UI gets the title and the description, with no typing in the merge
  box. Edit the description before merging if it no longer matches the change.
- Linking an issue under Development fires no PR event; re-run `pr-title` after doing that.
- Work without an issue must be `chore` or `docs`, or get an issue first. That's intended:
  features and fixes are tracked work.
- loom's existing history is rebuilt in this format once, on a new main (backup kept).
