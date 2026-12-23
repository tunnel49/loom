# Loom

Loom is a personal, cloud-only "AI factory": GitHub issues go in, reviewed pull requests come out.
Claude (via Claude Code / `claude-code-action`) does the work; GitHub is the orchestrator, the
artifact store and the ticket system. There are no external users. Owner: `tunnel49`.

This repo is the **control repo**. It holds the reusable workflows, setup tooling and the
decision records. Product repos call Loom's workflows instead of copying them.

Read `docs/decisions/` before changing architecture. Open items live in `docs/roadmap.md`.
Org and repo settings, rulesets and new-repo steps: `docs/setup.md`.
Terms (Temporal's and Loom's): `docs/glossary.md`.
The loop being built on Temporal: `docs/factory-loop.md`.
How it fits together: `docs/design.md`; per-agent reference: `docs/agents.md`. Update them
when you change an agent's trigger, permissions, labels or limits.

## Names (ADR 0010)

**Loom** is the product; everything inside it is named by its role, the way `docker run` is.
One role name per thing, used everywhere: workflow `<role>.yaml`, script `scripts/<role>.sh`,
environment `<role>`, App `tunnel49-loom-<role>`, branch prefix `<role>/`. A separate future
component gets its own product name.

| Name | What it is |
|---|---|
| **loom** | This control repo |
| **loom-template** | The template repo new product repos are created from (`tunnel49/loom-template`) |
| **implement** | Implement agent: issue labelled `loom:queued` → branch → PR |
| **fix** | Fix agent: CI failed on an implement branch → reads logs → pushes a fix (max 3 attempts) |
| **chat** | Chat agent: responds to `@claude` comments from the operator |
| **merge** | Lands an implement PR once the operator approved its head commit and ci passed; clears `loom:*` labels after a merge (ADR 0005) |
| **ci** | The CI gate in each repo (build + tests): workflow and job `ci`, the ruleset's required check. Must pass before merge. loom's own ci (workflow "Check · Lint and test", job `ci`) runs actionlint, shellcheck, `tests/run.sh`, `go test ./...` (in `build/` too) and `openspec validate --all --strict` |
| **repo-setup** | `scripts/repo-setup.sh`, run by the `repo-setup` workflow — applies repo settings, labels, rulesets and the `loom` topic (how Loom finds its repos) to a repo; creates repos from `loom-template` |
| **repo-create** | `.github/workflows/repo-create.yaml` — creates a repo (from a template, or empty) and sets it up; runs `scripts/repo-setup.sh --new` with repo-setup's App and environment |
| **planning** | `scripts/planning.sh`, run by the `planning` workflow — applies org issue types and fields from `config/planning.json` and puts open issues on the Weave Project, whose settings and views are Tackler's (ADR 0008) |
| **app-setup** | `scripts/app-setup.sh`, run by the `app-setup` workflow — finishes creating a flow App from `apps/<flow>.json` and stores its key (ADR 0009) |
| **ops** | `.github/workflows/ops.yaml`, the shared Plan / Apply gate every privileged flow calls (ADR 0006, 0012) |
| **readonly** | Read-only App `tunnel49-loom-readonly` (environment `readonly`, no reviewer) that the Plan job of every privileged flow uses to show what the run will change before approval (ADR 0012) |
| **intake** | `scripts/intake.sh`, run by the `intake` workflow — puts each new issue of Loom's repos on the Weave Project, on open and in a 15-minute sweep, and gives open issues there without a Status Backlog; App `tunnel49-loom-intake`, environment `intake`, no reviewer (ADR 0013) |
| **pr-title** | Check that a PR's title and linked issue follow `docs/conventions.md` (ADR 0011); required by the `loom-main` ruleset |
| **audit-dispatch** | `.github/workflows/audit-dispatch.yaml` + `scripts/audit-dispatch.sh`: every 5 minutes, starts Temple's audit for each open PR to main without one; App `tunnel49-loom-audit-dispatch` (Actions write on temple only), environment `audit-dispatch`, no reviewer (Proposal #110) |
| **audit** | `.github/workflows/audit.yaml`, reusable, run in `tunnel49/temple`: posts the `audit` check as App `tunnel49-temple-audit`, which the ruleset requires on every PR to main. v0 is a stub (Proposal #110) |
| **temple** | Governance, a separate component (`tunnel49/temple`, Proposal #110). Agents are kept from reading it |
| **app-drift** | `scripts/app-drift.sh --self`: each privileged run checks its own App against its manifest in `apps/` (ADR 0009). The weekly sweep of every App was retired (#102); a weekly check moves to Tackler (tunnel49/tackler#156) |
| **agent-image** | `.github/workflows/agent-image.yaml`: on `main` only, builds `images/agent/` (the sandbox agent's image) with Podman, pushes it to `ghcr.io/tunnel49/loom/agent` by digest and attests its build provenance; `GITHUB_TOKEN`, no App (loom#206) |
| **sandbox** | `.github/workflows/sandbox.yaml`: runs one step in the sandbox, on `main` only, with a job per role: `prepare`, `act`, then `finalize` (loom#328). Steps: `trial`, and `implement`, which builds the one scenario an issue holds (loom#356). All three sign in to Google Cloud through the environment named after the job, no secret |
| **prepare** | The sandbox's first job: packs a step's commit, in any public repo of the org, its definition and its issue, which someone with Write in loom must have written last, encrypts them with the Cloud KMS key in `config/sandbox/artifact-key` and uploads them (`cmd/prepare`, `internal/prepare`; loom#326, loom#355, loom#365) |
| **act** | The sandbox's second job: sets up gVisor on its machine (`.github/actions/sandbox-setup`, which ci uses too), stops Docker and removes its own sudo, decrypts and unpacks the commit prepare packed, builds the workspace its definition opens, checks and pulls the agent's image pinned in `config/sandbox/agent-image` (logged in to GHCR with the org secret `PACKAGES_READ_TOKEN`), runs Claude Code, with loom's own prompt (`config/sandbox/prompt.md`), on the instructions in the step's definition in the agent's container, with the model proxy beside it, makes the patch of its changes in a container of its own (`internal/patch`) and uploads it encrypted (`cmd/act`, `internal/act`) (loom#324, loom#328, loom#334, loom#337, loom#339, loom#343, loom#351, loom#353, loom#369) |
| **finalize** | The sandbox's last job: decrypts the act job's patch, checks it against the step's definition on its own checkout of the commit prepare packed (`internal/result`) and lists the files it changes on the run page; it can't write to a repo and pushes nothing yet (`cmd/finalize`, `internal/finalize`; loom#357) |
| **model proxy** | `internal/modelproxy`: Envoy, outside the agent's container, on a socket the agent will reach the model through; adds the model credential and forwards only requests to the messages endpoints that don't make Anthropic reach out (loom#347, loom#349). act starts it while the step's command runs (loom#351) |
| **build** | `build/`, a Go module of its own: the Temporal workflow that builds one change by running the step `implement` on its issue (loom#206). `.github/workflows/build.yaml`, a form with repo and issue, starts it and runs its Worker in one job, one at a time per repo; environment `build` holds the Temporal key |
| **pages** | Publishes `site/` (the App bootstrap page) to GitHub Pages (ADR 0009) |
| **jacquard** | Placeholder for the future durable orchestrator (Temporal Cloud + worker), a separate component with its own product name. Not built yet — see ADR 0001 |
| **loom:\*** | Issue state labels: `loom:queued`, `loom:working`, `loom:stuck` |

## Flow

1. Operator writes an issue and adds `loom:queued`.
2. **implement** sets `loom:working`, implements on branch `implement/<issue>-<slug>`, opens a PR
   (`Closes #<issue>`).
3. **ci** runs on the PR. On failure, the **fix** agent pushes a fix; after 3 failed attempts the
   issue gets `loom:stuck` and waits for the operator. implement also marks an issue stuck when it
   opens no PR. How to recover: `docs/usage.md`.
4. Operator reviews and approves; the **merge** agent merges once `ci` is green on the approved commit,
   then closes the issue and clears its `loom:*` labels.

## Guardrails (every agent workflow, no exceptions)

- Only an operator triggers agents. Operator = Admin or Maintain role on the repo (ADR 0007),
  checked by the first step of the agent job with `tunnel49/loom/.github/actions/operator`
  (the job `if:` only filters the event; a label alone is not authority). Two exceptions run on
  `workflow_run`, where the actor is claude[bot]: fix is tied to an operator through the
  `loom:working` label (added by implement), and merge through an operator's approval of the
  exact head commit (see each workflow's header).
  Never weaken `claude-code-action`'s default write-access check.
- Never trigger on `pull_request_target` or on PRs from forks.
- `concurrency:` group per issue/PR — one agent per ticket.
- `timeout-minutes:` on every job and `--max-turns` in `claude_args`.
- Explicit, minimal `permissions:` per workflow.
- PRs are opened with an **app token** (Claude GitHub App), not `GITHUB_TOKEN`, so CI triggers.
- Everything in public repos is public, including Actions logs. No secrets, `.env` files or
  private data in factory repos.

## Credentials

- `CLAUDE_CODE_OAUTH_TOKEN` — org secret, generated with `claude setup-token` on the operator's
  Max plan. Kept in one place so it can be swapped for a Console API key (ADR 0003).

## Conventions

- PRs, branches and merges: `docs/conventions.md` (one PR per change, Conventional Commit
  titles `type(scope): outcome`, PRs linked to an issue, squash merges; ADR 0011). Loom's agents read the same file through `.github/actions/conventions`.
- YAML files end in `.yaml`, not `.yml` (ci checks it; exceptions in `docs/conventions.md`).
- Workflows: `.github/workflows/<role>.yaml`, reusable ones use `on: workflow_call`. Display
  `name:` is `Group · What it does` (groups: Agent, Setup, Check, Site), with ` (reusable)` on
  workflows that only other repos call; product repos' callers use the same name without it.
- Setup scripts (`scripts/`): `tests/run.sh` tests them against a fake GitHub, no token
  needed (docs/usage.md). Add a test for each bug you fix there; it should fail without the fix.
- Spec-first with OpenSpec (`openspec/`, skills in `.claude/skills/`): behaviour is defined in
  `openspec/specs/` through changes in `openspec/changes/`, built test first; CLI
  `npx -y @fission-ai/openspec@2.3.0` (Node 22.20+, `OPENSPEC_TELEMETRY=0` outside CI), and ci runs
  `openspec validate --all --strict`.
  Scenarios can run as tests: `internal/specrun` reads a `spec.md` and runs each scenario's
  GIVEN/WHEN/THEN/AND steps through step definitions (matched by text, values in backticks as
  `{}`, a fenced block under a step passed to it); its own spec `spec-runner` runs that way.
- Decision records: `docs/decisions/NNNN-short-title.md` (Context / Decision / Consequences).
  An outside source a decision leans on goes in `docs/sources.md`: what we took, where we differ,
  how far it was read.
- Keep this file short and current; it is the first thing every agent reads.
