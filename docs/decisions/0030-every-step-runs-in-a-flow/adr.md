# Every Step of the factory runs in a Temporal Flow

**Decided:** Temporal is the factory's workflow engine, and no Step does the factory's work outside it. A Step
isn't used until a Flow runs it. This replaces the first point of [0022](../0022-temporal-runs-the-factory/adr.md),
which let a Step work without Temporal first.

**For your Change**
- A Change that adds a Step says which Flow runs it. When that Flow is a Task of its own, whatever uses the Step
  waits for it.
- A form, a label or a comment starts a Flow, never a Step.
- Order, waiting, trying again and stopping belong in the Flow's code, in `build/`.
- Don't write "start `sandbox.yaml` by hand" into a plan, not even to try a Step or repair a run.
- The Step `trial` is outside this: it tests the sandbox itself when the sandbox's code changes.

**Turned down**
- Using a Step alone until its Flow is written: that is a second way to run the factory, in which nothing keeps
  track of the Change or notices a run that died.

**Look again when** Temporal itself is reconsidered ([0022](../0022-temporal-runs-the-factory/adr.md)).

**Evidence:** 2026-12-23, a choice of principle. Nothing was compared. Builds already work this way
([spec](../../../openspec/specs/change-build/spec.md)). A start by hand is to be
refused too ([tackler#388](https://github.com/tunnel49/tackler/issues/388)).
