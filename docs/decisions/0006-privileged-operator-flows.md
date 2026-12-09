# 0006 — Privileged operator flows: dispatch in loom, approved per run, short-lived App tokens

Date: 2026-12-09 · Status: proposed

## Context
Some jobs need more than `GITHUB_TOKEN` can do: warp changes repo settings and rulesets and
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
Every privileged flow follows one pattern:

1. **Trigger**: a `workflow_dispatch` workflow in `tunnel49/loom` (run from Actions → Run
   workflow, or the GitHub mobile app), with `if: github.actor == vars.LOOM_OPERATOR`. The logic
   lives in `scripts/<flow>.sh`, which can also be run locally with the operator's own `gh` login.
2. **Gate**: the job uses the GitHub environment **`ops`**, which has
   - deployment branches: `main` only, so a branch or PR can't reach the credential;
   - required reviewer: the operator. Every run pauses until the operator taps Approve. Nothing
     uses the credential without that tap, not even a workflow merged by mistake.
3. **Credential**: one GitHub App, **`loom-ops`**, owned by and installed on `tunnel49`. Its
   private key is a secret of the `ops` environment only. Each job mints its own token with
   `actions/create-github-app-token@v3`, narrowed to the repos and permissions that flow needs.
   The token expires after an hour and is revoked when the job ends.
4. **Permissions**: the App holds the union of what the flows need, at repository level only.
   **No organization permissions**: org settings change rarely and stay manual (click paths in
   `docs/setup.md`). A flow that needs a much more dangerous permission than the others (e.g.
   org administration, or deleting repos) gets its own App and environment instead.
5. **Shared steps**: gating and token minting live in one reusable workflow in loom
   (`ops.yml`, `on: workflow_call`, inputs: script, args, repositories, permissions), so each
   flow is a short caller and the gate can't be forgotten.
6. **Docs**: each flow is listed in `docs/setup.md` with its permissions and what it changes.

warp is the first flow: `loom-ops` gets Administration, Contents and Issues (read and write)
on repositories; warp's `org` action is removed.

## Consequences
- Running a flow from a phone is: Actions → flow → Run workflow → Approve. Two taps more than an
  unguarded workflow.
- Nothing long-lived acts as the operator; tokens last an hour and say "loom-ops[bot]" in the
  audit log. The App key does not expire; rotate it in the App's settings if it may have leaked.
- The key in `ops` can mint the App's full permissions, so the narrowing in step 3 limits
  mistakes, not an attacker who controls a workflow on `main` and gets a run approved.
  The required reviewer and `main`-only branches are the real boundary: approve only runs you
  started.
- Adding a permission to `loom-ops` widens every flow's worst case; that is the point at which to
  consider a second App (step 4).
- One-time setup: create the App (no webhook, permissions as above, installed on all repos),
  store its client id as variable and key as secret in `ops`, add the required reviewer.
  Steps go in `docs/setup.md` when this is accepted.
