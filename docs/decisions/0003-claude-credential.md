# 0003 — Claude credential: Max OAuth token, one swappable secret

Date: 2026-12-09 · Status: accepted

## Context
Loom is a personal project with one user. Claude Code GitHub Actions supports
`CLAUDE_CODE_OAUTH_TOKEN` (from `claude setup-token`) on Max. Anthropic's policy for automated
use changed several times in 2026, and Max plans now also include monthly API credits usable
with a Console API key.

## Decision
- Store `CLAUDE_CODE_OAUTH_TOKEN` as a single **org secret**.
- Every workflow reads it from that one secret, passed via the reusable workflows in Loom,
  so switching to `ANTHROPIC_API_KEY` (or Workload Identity Federation) is a one-place change.

## Consequences
- Factory runs and interactive Claude use share the same Max limits. Cap concurrency, and
  pause the factory during heavy interactive sessions if needed.
- Alert on auth failures (401) rather than letting runs fail silently; regenerate the token
  when it expires.
