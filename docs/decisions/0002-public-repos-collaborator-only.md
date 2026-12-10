# 0002 — Public repos, collaborator-only contributions

Date: 2026-12-09 · Status: accepted; the operator check is amended by ADR 0007 (Admin or
Maintain role instead of `LOOM_OPERATOR`)

## Context
Public repos get free Actions minutes. But in a public repo, strangers can open issues,
comment and send fork PRs — text that could reach an agent holding secrets (prompt injection).

## Decision
Factory repos are public, locked down:
- Repo settings: pull requests → **Collaborators only** (set by repo-setup). Issues have no such
  setting (checked 2026-12-09); strangers' issues reach no agent unless the operator queues
  them, see `docs/setup.md`.
- Org: fork PR workflows require approval for all outside collaborators.
- Every agent workflow checks `github.actor == vars.LOOM_OPERATOR`, except where the actor
  is claude[bot] on `workflow_run`: fix requires the operator-started `loom:working` label,
  merge the operator's approval of the head commit (updated 2026-12-09, see `docs/agents.md`).
- No `pull_request_target`; no agent runs on fork PRs.

## Consequences
- Only the operator can feed agents. Strangers can read, not write or trigger.
- Everything is public, including Actions logs: no secrets, `.env`, customer data or private
  keys in factory repos. Private work goes in a private repo (limited minutes) or waits for
  jacquard.
