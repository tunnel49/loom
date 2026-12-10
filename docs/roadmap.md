# Roadmap

## Setup
Org and repo settings, the `main` ruleset and how to create a product repo: [setup.md](setup.md).
- [ ] Operator: manual org steps in setup.md (incl. the `tunnel49-loom-repo-setup` App and `repo-setup` environment); record the org's plan
- [x] Operator: run the repo-setup workflow: "Set up a repo" with `loom`, then with `loom-e2e` (runs of 2026-12-09)
- [ ] Verify the ruleset on `loom-e2e` (issue #6)
- [x] Operator: enable Pages, create `tunnel49-loom-app-setup` then `tunnel49-loom-planning` from the bootstrap page (setup.md, ADR 0009), then run planning (ADR 0008)


## Plan before approval (ADR 0012)
- [x] Operator: create `tunnel49-loom-readonly` from the bootstrap page + app-setup (environment `readonly`, no reviewer)
- [x] Run repo-setup and planning once and check the plan on the run page

## Conventional squash merges (ADR 0011)
- [x] Run repo-setup "Set up a repo" on `loom` after this merges: main squash-only and linear history, PR title and description commit defaults, `pr-title` required
- [x] `loom-e2e`: add the `pr-title` caller (#50)
- [ ] `loom-template`: add the `pr-title` caller (see `.github/workflows/pr-title.yaml`), then Set up a repo again

## loom's own ci (#91)
- [ ] Run repo-setup "Set up a repo" on `loom` after #91 merges, so `loom-main` requires `ci`

## Role names (ADR 0010, #39)
- [x] Operator: create `tunnel49-loom-repo-setup` from the bootstrap page + app-setup (setup.md)
- [ ] Operator: delete the `tunnel49-loom-warp` App and the `warp` environment
- [x] Run repo-setup "Set up a repo" on `loom` and `loom-e2e` (renames `weft:*` labels to `loom:*`)
- [x] `loom-e2e`: callers to `implement.yaml`, `fix.yaml`, `chat.yaml`, `merge.yaml`; `reed.yml` → `ci.yaml` (job `ci`), `workflows: [ci]` in fix/merge callers (#50)
- [ ] Set up a repo again on `loom-e2e` (requires `ci` and `pr-title` instead of `reed`)
- [x] Remove the transition callers `shuttle.yml`, `darner.yml`, `needle.yml`, `batten.yml` (#50)

## Governance audit (Proposal #110)
- [ ] Operator: create `tunnel49/temple` (public, from `loom-template`: Setup · Create a repo) and merge its audit caller and `ci.yml`
- [ ] Operator: add temple to `tunnel49-loom-app-setup`'s installation; create `tunnel49-loom-audit-dispatch` (install on temple only) and `tunnel49-temple-audit` (install on all repositories) from the bootstrap page + app-setup
- [ ] Prove it on `loom-e2e`: a PR passes `audit`; a PR with `audit-stub: fail` is blocked
- [ ] Run Setup · Repo settings on `loom`, `loom-e2e` and `temple`, so `loom-main` requires `audit`
- [ ] Replace the stub with the Foundation and Vision passes

## Build
- [x] Finish `implement.yaml` — inputs verified against `claude-code-action@v1` (2026-12-09); e2e passed on `tunnel49/loom-e2e` (issue #1 → PR #2, ci green)
- [x] Finish `fix.yaml` — attempt counting (max 3) and `loom:stuck` escalation; e2e passed on `tunnel49/loom-e2e` (PR #4: broken commit → fix agent's commit pushed by claude[bot] → ci green)
- [x] `merge.yaml` — merge approved implement PRs once ci is green, close the issue and clear `loom:*` labels (ADR 0005); e2e passed on `tunnel49/loom-e2e` (no approval → not merged, PR #8; hand merge → labels cleared, #7; approval → merged, issue closed, branch deleted, #11 → PR #12)
- [x] Point loom-e2e's merge caller at `@main`
- [x] Finish `chat.yaml` — inputs verified against `claude-code-action@v1` (2026-12-09); e2e passed on `tunnel49/loom-e2e` (`@claude` on PR #13 → test pushed by claude[bot] → ci green; `@claude` on issue #14 → `chat/issue-14-*` branch + create-PR link; claude[bot]'s own comments skipped)
- [x] Point loom-e2e's chat caller at `@main`
- [x] Finish `scripts/repo-setup.sh` — collaborator-only PRs via `pull_request_creation_policy` and issues via GraphQL `issueCreationPolicy` (setup.md); idempotent ruleset; `--org`, `--control` and `--new` modes; runs as the `repo-setup` workflow
- [ ] Create `tunnel49/loom-template` template repo: callers + `ci.yaml` CI for the chosen stack

## Later
- [x] Operator role (ADR 0007): Admin/Maintain checked in each agent job, RepositoryRole bypass in repo-setup (#19)
- [ ] Pin callers to `@v1`
- [ ] Per-run cost/turn reporting as a PR comment
- [ ] jacquard (see ADR 0001 for triggers)
