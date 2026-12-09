# Roadmap

## Bootstrap (operator, one-time)
- [x] Create org `tunnel49`
- [ ] Org → Actions: allow GitHub Actions to create and approve pull requests
- [ ] Org → Actions: require approval for fork PR workflows from all outside collaborators
- [ ] Org → Actions: default workflow permissions = read
- [x] `claude setup-token` → org secret `CLAUDE_CODE_OAUTH_TOKEN` (available to public repos)
- [x] Org variable `LOOM_OPERATOR` = your GitHub username
- [ ] Install the Claude GitHub App on the org (https://github.com/apps/claude)

## Build
- [x] Finish `shuttle.yml` — inputs verified against `claude-code-action@v1` (2026-12-09); e2e passed on `tunnel49/loom-e2e` (issue #1 → PR #2, reed green)
- [x] Finish `darner.yml` — attempt counting (max 3) and `weft:snagged` escalation; e2e passed on `tunnel49/loom-e2e` (PR #4: broken commit → darner fix pushed by claude[bot] → reed green)
- [x] `batten.yml` — merge approved shuttle PRs once reed is green, close the issue and clear `weft:*` labels (ADR 0005); e2e passed on `tunnel49/loom-e2e` (no approval → not merged, PR #8; hand merge → labels cleared, #7; approval → merged, issue closed, branch deleted, #11 → PR #12)
- [ ] Point loom-e2e's batten caller at `@main` (it targets the PR branch for testing)
- [ ] Finish `needle.yml`
- [ ] Finish `scripts/warp.sh` — verify the API fields for collaborator-only PRs/issues
- [ ] Create `tunnel49/draft` template repo: callers + `reed.yml` CI for the chosen stack
- [ ] End-to-end test on a throwaway repo: "add a /health endpoint with a test"

## Later
- [ ] Pin callers to `@v1`
- [ ] Per-run cost/turn reporting as a PR comment
- [ ] jacquard (see ADR 0001 for triggers)
