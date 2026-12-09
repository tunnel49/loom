# Loom

Loom is a personal, cloud-only "AI factory": GitHub issues go in, reviewed pull requests come out.
Claude (via Claude Code / `claude-code-action`) does the work; GitHub is the orchestrator, the
artifact store and the ticket system. There are no external users. Owner: `tunnel49`.

This repo is the **control repo**. It holds the reusable workflows, setup tooling and the
decision records. Product repos call Loom's workflows instead of copying them.

Read `docs/decisions/` before changing architecture. Open items live in `docs/roadmap.md`.
Org and repo settings, rulesets and new-repo steps: `docs/setup.md`.
How it fits together: `docs/design.md`; per-agent reference: `docs/agents.md`. Update them
when you change an agent's trigger, permissions, labels or limits.

## Vocabulary (weaving theme)

| Name | What it is |
|---|---|
| **loom** | This control repo |
| **draft** | The template repo new product repos are created from (`tunnel49/draft`) |
| **shuttle** | Implement agent: issue labelled `weft:queued` → branch → PR |
| **darner** | Fix agent: CI failed on a shuttle branch → reads logs → pushes a fix (max 3 attempts) |
| **needle** | Chat agent: responds to `@claude` comments from the operator |
| **batten** | Lands a shuttle PR once the operator approved its head commit and reed passed; clears `weft:*` labels after a merge (ADR 0005) |
| **reed** | The CI gate in each product repo (build + tests). Must pass before merge |
| **warp** | `scripts/warp.sh`, run by the `warp` workflow — applies org settings, and repo settings, labels and rulesets to a repo |
| **planning** | `scripts/planning.sh`, run by the `planning` workflow — applies org issue types and the Loom Project from `config/planning.json` (ADR 0008) |
| **app-setup** | `scripts/app-setup.sh`, run by the `app-setup` workflow — finishes creating a flow App from `apps/<flow>.json` and stores its key (ADR 0009) |
| **app-drift** | Weekly check that each App matches its manifest in `apps/` (ADR 0009) |
| **jacquard** | Future durable orchestrator (Temporal Cloud + worker). Not built yet — see ADR 0001 |
| **weft:\*** | Issue state labels: `weft:queued`, `weft:weaving`, `weft:snagged` |

Spare names for new components: bobbin, spindle, treadle, skein, selvedge,
twill, tabby, pirn, beam, shed.

## Flow

1. Operator writes an issue and adds `weft:queued`.
2. **shuttle** sets `weft:weaving`, implements on branch `shuttle/<issue>-<slug>`, opens a PR
   (`Closes #<issue>`).
3. **reed** (CI) runs on the PR. On failure, **darner** fixes it; after 3 failed attempts the
   issue gets `weft:snagged` and waits for the operator. shuttle also snags an issue when it
   opens no PR. How to recover: `docs/usage.md`.
4. Operator reviews and approves; **batten** merges once reed is green on the approved commit,
   then closes the issue and clears its `weft:*` labels.

## Guardrails (every agent workflow, no exceptions)

- Only an operator triggers agents. Operator = Admin or Maintain role on the repo (ADR 0007),
  checked by the first step of the agent job with `tunnel49/loom/.github/actions/operator`
  (the job `if:` only filters the event; a label alone is not authority). Two exceptions run on
  `workflow_run`, where the actor is claude[bot]: darner is tied to an operator through the
  `weft:weaving` label (added by shuttle), and batten through an operator's approval of the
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

- Workflows: `.github/workflows/<name>.yml`, reusable ones use `on: workflow_call`.
- Decision records: `docs/decisions/NNNN-short-title.md` (Context / Decision / Consequences).
- Keep this file short and current; it is the first thing every agent reads.
