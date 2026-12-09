# Setup: the tunnel49 org and Loom repos

How the `tunnel49` org and every Loom repo are configured, so a new product repo (or a rebuilt
org) can be set up from this page alone, and agents know what to expect.

Most of it is applied by `scripts/warp.sh`, which is safe to re-run:

```sh
scripts/warp.sh --org tunnel49              # org-level Actions and member settings
scripts/warp.sh --control tunnel49/loom     # this repo
scripts/warp.sh tunnel49/<product>          # each product repo
```

warp needs `gh` signed in as an org owner, and `jq`. It reads the operator from the org variable
`LOOM_OPERATOR`; set `LOOM_OPERATOR` (and optionally `LOOM_OPERATOR_ID`) in the environment to
override.

## Plan

Free vs Team decides one thing: org-level rulesets are a Team/Enterprise feature
([About rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets)).
Repo rulesets work on public repos on GitHub Free. Loom therefore uses **repo rulesets applied by
warp**, which works on either plan. Moving them to one org ruleset is only worth it on Team.

Current plan: **TODO, check** Org → Settings → Billing and licensing.

## Inventory

| Setting | Level | Applied by | Plan |
|---|---|---|---|
| Default `GITHUB_TOKEN` permissions = read | org | `warp --org` | any |
| Actions may create or approve PRs = **off** | org | `warp --org` | any |
| Fork PR workflows: approval for all outside contributors | org | `warp --org` | any |
| Allowed actions: GitHub-owned, `anthropics/*`, `tunnel49/*`, `oven-sh/setup-bun@*` | org | `warp --org` | any |
| Base member permission = read; members can't create repos | org | `warp --org` | any |
| Secret `CLAUDE_CODE_OAUTH_TOKEN` (ADR 0003) | org | manual | any |
| Variable `LOOM_OPERATOR` | org | manual | any |
| Claude GitHub App installed on all repos | org | manual | any |
| Require 2FA | org | manual | any |
| Public repo, from the `draft` template | repo | `gh repo create` | any |
| Caller workflows, `reed`, `CLAUDE.md` stub | template | `tunnel49/draft` | any |
| PRs: collaborators only (ADR 0002) | repo | `warp` | any |
| Issues: collaborators only (ADR 0002) | — | not available, see below | — |
| Delete branch on merge; wiki off | repo | `warp` | any |
| Merge: squash only, PR title/body; auto-merge off (ADR 0005) | repo (product) | `warp` | any |
| Labels `weft:queued`, `weft:weaving`, `weft:snagged` | repo | `warp` | any |
| Ruleset `loom-main` on the default branch | repo | `warp` | Free: public repos only |
| Org-level ruleset instead of per-repo | org | not used | Team+ |
| Required workflows | org | not used | Team+ (via rulesets) |

Nothing here has an org-level default that new repos inherit, apart from the org settings
themselves: repo settings, labels and rulesets must be applied per repo, which is why warp runs
after every `gh repo create`.

### Org settings, by hand

The parts warp does not set. Each is a one-time step.

1. **Plan**: Org → Settings → Billing and licensing. Record it under [Plan](#plan).
2. **Claude token**: run `claude setup-token`, then
   `gh secret set CLAUDE_CODE_OAUTH_TOKEN --org tunnel49 --visibility all`
   (or Org → Settings → Secrets and variables → Actions → New organization secret,
   repository access: all repositories). Regenerate it when runs fail with 401.
3. **Operator**: `gh variable set LOOM_OPERATOR --org tunnel49 --visibility all --body <login>`
   (Org → Settings → Secrets and variables → Actions → Variables).
4. **Claude GitHub App**: https://github.com/apps/claude → Configure → `tunnel49` →
   All repositories.
5. **2FA**: Org → Settings → Authentication security → Require two-factor authentication.

To check warp's org settings in the UI: Org → Settings → Actions → General (allowed actions,
fork PR approval, workflow permissions) and Org → Settings → Member privileges.

Why **Actions may create or approve PRs is off**: Loom never needs it. shuttle opens PRs with
the Claude App token and batten only merges. With it on, any workflow could approve a PR with
`GITHUB_TOKEN` and meet the ruleset's review requirement.

Why **oven-sh/setup-bun** is allowed: `anthropics/claude-code-action` is a composite action that
calls it, and nested actions are checked against the allow list too. If an agent run fails with
"action is not allowed", add the named action to the list in warp and re-run `warp --org`.

### Issues from strangers

GitHub has a collaborators-only setting for pull requests (`pull_request_creation_policy`), but
not for issues (checked 2026-12-09 against the
[repos REST API](https://docs.github.com/en/rest/repos/repos#update-a-repository)). Strangers can
open issues and comment on public repos. That is acceptable because no agent acts on them:
shuttle only starts on a `weft:queued` label (writers only), needle and the other agents check
`github.actor == vars.LOOM_OPERATOR`. Issue text still reaches an agent if the operator queues an
issue a stranger wrote, so only queue issues you wrote or have read.

To shut strangers out for a while (e.g. if a repo gets spam), use an interaction limit, which
expires after at most six months:
`gh api -X PUT orgs/tunnel49/interaction-limits -f limit=collaborators_only -f expiry=six_months`.

## Branch rules: the `loom-main` ruleset

warp creates or updates (by name) one repo ruleset, `loom-main`, targeting `~DEFAULT_BRANCH`.
Branches such as `shuttle/*` and `needle/*` are not covered, so agents push there freely.

| Rule | Product repo | `loom` (`--control`) |
|---|---|---|
| Block deletion | yes | yes |
| Block force pushes | yes | yes |
| Require a pull request | yes | yes |
| Required approvals | 1, stale approvals dismissed on push | 0 |
| Required check | `reed`, from GitHub Actions (app id 15368) | none (`loom` has no reed) |

Bypass list (decided by the operator, 2026-12-09, issue #6). Both entries use bypass mode
`pull_request`: they may merge a PR that doesn't meet the rules, but **never push to `main`
directly**.

| Actor | Why |
|---|---|
| The operator (`User`, id from `LOOM_OPERATOR`) | The operator can't approve their own PRs; this lets them land PRs they authored. |
| GitHub Actions (`Integration` 15368) | batten merges with `GITHUB_TOKEN`; the bypass keeps a rule batten can't meet from blocking it. |

Notes:
- batten does not rely on the bypass. It merges only when the operator's latest review approves
  the head commit and the latest `reed` on it passed (ADR 0005), which already meets the rules.
- The Actions bypass applies to every workflow's `GITHUB_TOKEN`, not just batten's. With
  `pull_request` mode that token can merge a PR early but can't push to `main`. Claude pushes
  and runs `gh` with the Claude App token, and its allowed tools can't call the merge API.
  Keep it that way, and drop the Actions bypass if an agent step ever gets `GITHUB_TOKEN`.
  (shuttle's checkout still persists `GITHUB_TOKEN` in `.git/config`; `persist-credentials: false`
  there, as in darner and needle, would close that off.)
- Pinning `reed` to app id 15368 means only a check from GitHub Actions counts; a commit status
  named `reed` posted by another app or token does not.
- The check name must match the `reed` job's name in `draft`'s `reed.yml`.
- 15368 is the GitHub Actions app on github.com, confirmed from `reed` check runs on
  `tunnel49/loom-e2e` (2026-12-09).

To check it: Repo → Settings → Rules → Rulesets → `loom-main`, or
`gh api repos/tunnel49/<repo>/rules/branches/main`.

## Creating a product repo

1. Create it from the template, public:
   `gh repo create tunnel49/<name> --template tunnel49/draft --public --clone`
2. From a checkout of `tunnel49/loom`: `scripts/warp.sh tunnel49/<name>`.
3. Edit `CLAUDE.md` (what the product is, stack, layout) and the README. Commit them through a PR.
4. Write the first issue and add `weft:queued`.

A template copies files only. Settings, labels, rulesets, secrets and the collaborator-only PR
setting are not copied, which is why step 2 is required. Org secrets and variables apply to the
new repo automatically.

### The `draft` template

`tunnel49/draft` (public, Settings → General → Template repository) contains:

- Caller workflows `shuttle.yml`, `darner.yml`, `needle.yml`, `batten.yml` (ADR 0004), each
  calling `tunnel49/loom/.github/workflows/<name>.yml@main` with the `permissions:` block from
  that workflow's header. Callers pin `@main` until the roadmap's `@v1` item is done.
- `reed.yml`: Python 3.12 + `pytest -q`, job name `reed` (the ruleset's required check).
- A smoke test (pytest fails when it collects no tests), `CLAUDE.md` stub, `.gitignore`, README.

For a different stack, change `reed.yml` in the new repo and keep the job named `reed`.
