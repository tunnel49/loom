# Roadmap

## Setup
Org and repo settings, the `main` ruleset and how to create a product repo: [setup.md](setup.md).
- [ ] Operator: manual org steps in setup.md (incl. the `tunnel49-loom-warp` App and `warp` environment); record the org's plan
- [ ] Operator: run the warp workflow: "Set up a repo" with `loom`, then with `loom-e2e`
- [ ] Verify the ruleset on `loom-e2e` (issue #6)
- [ ] Operator: add org permissions Issue types + Projects to `tunnel49-loom-warp` (setup.md), then run warp "Apply planning" (ADR 0008)
- [ ] App manifests in loom, manifest + device-flow bootstrap, scheduled App permission drift check

## Build
- [x] Finish `shuttle.yml` — inputs verified against `claude-code-action@v1` (2026-12-09); e2e passed on `tunnel49/loom-e2e` (issue #1 → PR #2, reed green)
- [x] Finish `darner.yml` — attempt counting (max 3) and `weft:snagged` escalation; e2e passed on `tunnel49/loom-e2e` (PR #4: broken commit → darner fix pushed by claude[bot] → reed green)
- [x] `batten.yml` — merge approved shuttle PRs once reed is green, close the issue and clear `weft:*` labels (ADR 0005); e2e passed on `tunnel49/loom-e2e` (no approval → not merged, PR #8; hand merge → labels cleared, #7; approval → merged, issue closed, branch deleted, #11 → PR #12)
- [x] Point loom-e2e's batten caller at `@main`
- [x] Finish `needle.yml` — inputs verified against `claude-code-action@v1` (2026-12-09); e2e passed on `tunnel49/loom-e2e` (`@claude` on PR #13 → test pushed by claude[bot] → reed green; `@claude` on issue #14 → `needle/issue-14-*` branch + create-PR link; claude[bot]'s own comments skipped)
- [x] Point loom-e2e's needle caller at `@main`
- [x] Finish `scripts/warp.sh` — collaborator-only PRs via `pull_request_creation_policy`; issues have no such setting (setup.md); idempotent ruleset; `--org`, `--control` and `--new` modes; runs as the `warp` workflow
- [ ] Create `tunnel49/draft` template repo: callers + `reed.yml` CI for the chosen stack

## Later
- [ ] Operator role (ADR 0007): Admin/Maintain checked in each agent job, RepositoryRole bypass in warp; implement after PR 18 merges
- [ ] Pin callers to `@v1`
- [ ] Per-run cost/turn reporting as a PR comment
- [ ] jacquard (see ADR 0001 for triggers)
