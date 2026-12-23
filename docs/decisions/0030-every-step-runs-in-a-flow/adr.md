# Every step of the factory runs in a Temporal flow

**Decided:** Temporal is the factory's workflow engine, and no step does the factory's work outside it. A step
isn't used until a flow runs it. This replaces the first point of [0022](../0022-temporal-runs-the-factory/adr.md),
which let a step work without Temporal first.

**For your change**
- A change that adds a step says which flow runs it. When that flow is a Task of its own, whatever uses the step
  waits for it.
- A form, a label or a comment starts a flow, never a step.
- Order, waiting, trying again and stopping belong in the flow's code, in `build/`.
- Don't write "start `sandbox.yaml` by hand" into a plan, not even to try a step or repair a run.
- The step `trial` is outside this: it tests the sandbox itself when the sandbox's code changes.

**Turned down**
- Using a step alone until its flow is written: that is a second way to run the factory, in which nothing keeps
  track of the change or notices a run that died.

**Look again when** Temporal itself is reconsidered ([0022](../0022-temporal-runs-the-factory/adr.md)).

**Evidence:** 2026-12-23, a choice of principle. Nothing was compared. Builds already work this way
([spec](../../../openspec/specs/change-build/spec.md)). A start by hand is to be
refused too ([tackler#388](https://github.com/tunnel49/tackler/issues/388)).
