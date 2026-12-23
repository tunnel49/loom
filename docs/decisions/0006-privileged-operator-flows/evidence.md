Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0006 — Privileged operator flows: dispatch in loom, approved per run, one App per flow

Date: 2026-12-09 · Status: accepted (operator chose one App per flow, 2026-12-09); amended:
the operator check is the Admin or Maintain role (ADR 0007), not `LOOM_OPERATOR`; ops.yaml
runs a Plan job before Apply (ADR 0012); repo-setup's App also has organization Projects to
link repos to the Loom Project (#63), and planning's has org Issue types and Projects (ADR 0008)

## Context
Some jobs need more than `GITHUB_TOKEN` can do: repo-setup changes repo settings and rulesets and
creates repos, and more flows like it will follow (e.g. archiving a product repo, rotating
labels across repos, bootstrapping jacquard). They must run from a phone (no local checkout),
but a long-lived admin token sitting in a pipeline is a large target: whoever can make a
workflow use it controls every repo.

`GITHUB_TOKEN` is scoped to one repo and can't change settings, so these flows need a separate
credential. Options:

- **Fine-grained PAT** per flow: acts as the operator, expires (max a year), renewed by hand.
- **One GitHub App per flow**: each its own key and permissions. Strongest isolation, but each
  new flow means creating, installing and storing another App.
- **One shared App, tokens narrowed per run**: `actions/create-github-app-token` mints an
  installation token that lasts one hour and can be limited to some repositories
  (`repositories:`) and a subset of the App's permissions (`permission-<name>:`).

## Decision
Every privileged flow `<flow>` follows one pattern:

1. **Trigger**: a `workflow_dispatch` workflow `<flow>.yaml` in `tunnel49/loom` (Actions →
   `<flow>` → Run workflow, also from the GitHub mobile app). The logic lives in
   `scripts/<flow>.sh`, which can also be run locally with the operator's own `gh` login.
2. **Gate**: the job runs in the GitHub environment **`<flow>`**, which has
   - deployment branches: `main` only, so a branch or PR can't reach the credential;
   - required reviewer: the operator. Every run pauses until the operator taps Approve. Nothing
     uses the credential without that tap, not even a workflow merged by mistake.
   The job also checks `github.actor == vars.LOOM_OPERATOR`.
3. **Credential**: its own GitHub App, **`tunnel49-loom-<flow>`**, owned by and installed on `tunnel49`,
   with only the permissions that flow needs. App names are global on GitHub, so they follow
   the rule `tunnel49-loom-<flow>`: lowercase, hyphens only (no dots), at most 34 characters,
   which keeps the name and its `[bot]` slug identical. Its client id (variable `APP_CLIENT_ID`) and
   private key (secret `APP_PRIVATE_KEY`) live in the `<flow>` environment only. Each run mints
   an installation token with `actions/create-github-app-token@v3`, narrowed to the target
   repositories when the flow knows them. The token expires after an hour and is revoked when
   the job ends.
4. **No organization permissions** by default: org settings change rarely and stay manual
   (click paths in `docs/setup.md`, or `scripts/repo-setup.sh --org` run locally).
5. **Shared steps**: the gate, token minting and script run live in one reusable workflow,
   `.github/workflows/ops.yaml` (`on: workflow_call`), so each flow is a short caller and can't
   forget the gate. Because the variable and secret have the same names in every environment,
   `ops.yaml` only needs the environment name.
6. **Docs**: each flow is listed in `docs/setup.md` with its App's permissions and what it changes.

repo-setup is the first flow: App `tunnel49-loom-repo-setup` with repository permissions Administration, Contents
and Issues (read and write), environment `repo-setup`. Its `org` action is dropped from the workflow.

## Consequences
- Running a flow from a phone: Actions → flow → Run workflow → Approve.
- Flows are isolated: a leaked key or a bug in one flow is limited to that App's permissions.
  Each new flow costs one App and one environment to set up (about ten minutes, phone-friendly).
- Nothing long-lived acts as the operator; tokens last an hour and show as `tunnel49-loom-<flow>[bot]`
  in the audit log. App keys don't expire; rotate one in the App's settings if it may have leaked.
- The required reviewer and `main`-only branches are the real boundary: a workflow on `main`
  that names the environment can use the key once a run is approved. Approve only runs you
  started.
