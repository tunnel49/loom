Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0012 — Show the plan before approval

Date: 2026-12-09 · Status: accepted (shipped in #55 and #57; accepted 2026-12-10)

## Context
Privileged flows (repo-setup, planning; ADR 0006) wait for the owner's approval of their
environment. GitHub's approval dialog only names the environment and can't be customised, so
the owner approved without seeing what the run would change.

## Decision
- Every privileged flow runs as **Plan**, then **Apply** (`ops.yaml`).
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
  different states and Apply would refuse. (app-drift's weekly sweep checked the App against its
  manifest until it was retired, #102.)
- `--org` (local only) has no plan mode.
- A plan never fails its job, and Apply is always still offered behind approval:
  - **Plan not available**: the readonly App isn't set up, or its token couldn't be made (not
    installed, bad key). The summary says which and what to do.
  - **Plan incomplete**: an expected refusal (permission refused, not found, rate limit, bad
    token) is explained with what to do. Independent sections (`plan_section`) are marked "not
    compared" and the rest is still planned; a refusal in a shared lookup that later sections
    need stops the plan there. A refusal known in advance, like a project's built-in workflows
    (only shown to a token that can edit the project), is skipped with a note.
  - **⚠ Unexpected error during planning: proceed only if you know what you are doing**:
    anything else, with the error and a link to the step.
  Only a complete plan has a hash, so only then does Apply check that nothing changed since.
- Values the read-only token can't see (a repo's merge settings, a ruleset's bypass list) are
  left out of the plan's comparison and named in `PLAN_SHA`, so Apply's check leaves them out
  too. They may still differ, so a plan with any of them never says "No changes": Apply is
  still offered, and its job summary names each change it made that the approved plan didn't
  show (#85).
