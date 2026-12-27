# A privileged run shows its plan before it is approved

**Decided:** every flow of [0006](../0006-privileged-operator-flows/adr.md) runs as Plan, then Apply. Plan
only reads and needs no approval. Apply waits for approval with the plan on the page.

**For your Change**
- Put every write behind `change "<what>" <command>` in `scripts/lib/plan.sh`, and read the current state
  first. Plan and Apply then share one path.
- Apply plans again and stops if the result differs from what was approved.
- The read-only App must be able to read everything the flow reads. What it can't see is named in the plan,
  and never shown as "No changes".
- A plan that fails doesn't fail the job: it says what is missing.

**Turned down**
- Approval alone: GitHub's dialogue names the environment and can't show what will change.

**Look again when** Tackler has taken over these flows
([tackler#221](https://github.com/tunnel49/tackler/issues/221)). It has a Plan and Apply of its own.

**Evidence:** 2026-12-09, [every case of a failing plan](evidence.md).
