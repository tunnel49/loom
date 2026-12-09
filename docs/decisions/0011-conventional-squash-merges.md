# 0011 — Squash merges with Conventional Commit titles

Date: 2026-12-09 · Status: accepted (Pontus approved, 2026-12-09)

## Context
On its first day loom collected 80 commits on main for 25 PRs: merge commits titled
"Merge pull request #N from tunnel49/claude/project-thread-…", plus every work-in-progress
commit. Branch names said nothing, PRs were stacked or split, and titles used internal step
names. The same will happen in product repos, where Loom's agents open the PRs. The operator
knows Conventional Commits with Jira links from work.

## Decision
- **Squash merges only.** Repo settings allow only squash, with the PR title as the commit
  title and the PR description as the message; head branches are deleted on merge. The
  `loom-main` ruleset allows only the squash method and requires linear history.
- **The PR title is a Conventional Commit header**, `type(scope): outcome`. In loom the scope
  is Loom's role name (ADR 0010). The merge appends ` (#PR)`.
- **Issues only in trailers**: `Closes #N` / `Refs #N`, one per line, as many as needed;
  optional for `chore` and `docs`, required otherwise. GitHub issues play the part of Jira
  links. Descriptions stay short.
- **One source.** `docs/conventions.md` holds the rules. Claude sessions reach it via
  `CLAUDE.md`; implement, fix and chat get it through the `conventions` action, so they follow
  the same rules in every repo.
- **Enforced by a check.** The reusable `pr-title` workflow checks the title and trailers from
  the event payload (no token). repo-setup makes it a required check once a repo has it.

## Consequences
- main reads as one line per PR, and `git log --oneline` groups by type and role.
- Local branches don't show as merged after a squash. Delete them after the merge.
- Each product repo needs a `pr-title` caller (in `loom-template` for new repos). repo-setup
  warns and doesn't require the check until the caller is there, so merges aren't blocked.
- Work without an issue must be `chore` or `docs`, or get an issue first. That's intended:
  features and fixes are tracked work.
- loom's existing history is rebuilt in this format once, on a new main (backup kept).
