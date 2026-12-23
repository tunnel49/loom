Replaced by [0022](../0022-temporal-runs-the-factory/adr.md), 2026-12-23. The agents that run today still work as
described here.

# 0001 — GitHub is the orchestrator (for now); Temporal later

Date: 2026-12-09 · Status: accepted

## Context
Loom chains agent steps: implement → CI → fix → review → merge. Options considered:
Temporal Cloud + an always-on worker host (Fly.io) + sandboxes (E2B/Modal/Daytona), or
GitHub Actions alone.

## Decision
Use GitHub alone. Events (labels, CI results, reviews, comments) trigger workflows; the
issue/PR is the state. Agents run on GitHub-hosted runners, which are ephemeral VMs and
serve as the sandbox. Public repos make Actions minutes free.

## Consequences
- Zero extra products or cost beyond the Max plan.
- Jobs are capped (~6 h); coordination is via labels and `concurrency:` groups.
- Waiting for review costs nothing (no process is alive).

## When to add "jacquard" (Temporal Cloud + one worker host)
Revisit when any of these hurts:
- Multi-step pipelines where label bookkeeping gets fragile.
- Cross-repo work ("change A, then update B and C after A releases").
- A global cap on concurrent agents to protect Max limits.
- Stuck tickets from dropped webhooks/cancelled runs needing sweeper jobs.

Notes for then: LLM calls go in Activities only (workflow code must be deterministic);
heartbeat long Activities; pass references, not transcripts, to stay under history limits;
make side effects (branch push, PR open) idempotent. Workers run on a small always-on host
(Fly.io); agent work runs in a sandbox driven from that worker. Temporal Cloud pay-as-you-go
is ~$50 per million Actions, no base fee — roughly a cent or less per ticket.
