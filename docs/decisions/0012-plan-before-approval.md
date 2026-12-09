# 0012 — Show the plan before approval

Date: 2026-12-09 · Status: proposed

## Context
Privileged flows (repo-setup, planning; ADR 0006) wait for the owner's approval of their
environment. GitHub's approval dialog only names the environment and can't be customised, so
the owner approved without seeing what the run would change.

## Decision
- Every privileged flow runs as **Plan**, then **Apply** (`ops.yml`).
- **Plan** has no approval. It runs `scripts/<flow>.sh --plan` with a read-only installation
  token and writes exactly what would change to the run page: one line per change, then what
  it can't change (drift the API can't fix, values it can't read back). With no changes it
  says "No changes" and Apply is skipped, so there is nothing to approve.
- **Apply** runs in the flow's environment, so it waits for approval while the plan is on the
  page. It plans again with the flow's own token first and stops without changing anything if
  the result differs from what was shown (`EXPECT_PLAN_SHA`).
- The scripts put every write behind `change "<what>" <command>` (`scripts/lib/plan.sh`) and
  read the current state first, so plan and apply share one code path and only differences
  are written.
- The read-only token comes from one more App, `tunnel49-loom-readonly` (`apps/readonly.json`):
  read access to administration, contents, issues, issue types and org projects. Its key is in
  environment `readonly`, which is limited to `main` and has no reviewer. A leaked readonly key shows
  only settings the owner can already see; it can't change anything.

## Consequences
- Until the readonly App exists, Plan says it can't show a plan and Apply runs as before.
- The readonly App's permissions must cover every read the flows do, or plan and apply would see
  different states and Apply would refuse. app-drift checks the App against its manifest.
- `--org` (local only) has no plan mode.
- A plan never fails its job. If a read is refused (GitHub hides some things from read-only
  tokens, such as a project's built-in workflows), the plan is marked **incomplete**: it names
  the section it stopped in and GitHub's answer, lists what it found before that, and Apply is
  still offered behind approval, without the plan check. Sections share lookups (the project id,
  the repo's state), so the plan stops at the first refusal instead of guessing past it; a read
  that is known to be refused, like the workflows, is skipped with a note instead.
