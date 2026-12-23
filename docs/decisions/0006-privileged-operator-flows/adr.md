# A flow with a strong credential is started by hand and approved per run

**Decided:** a workflow that needs more than `GITHUB_TOKEN` runs from loom's `main`, started by an operator
and approved each time, with a GitHub App of its own.

**For your change**
- One App per flow, with only the permissions that flow needs. Its key is in the flow's own environment,
  which opens only to `main` and asks the operator to approve.
- Call `ops.yaml`, which holds the check, the token and the run, instead of writing them again. It shows a
  plan first ([0012](../0012-plan-before-approval/adr.md)).
- No organization permissions, unless the flow is about them, as planning is.
- It has to work from a phone.
- A new setting, label or ruleset belongs in Tackler, not in a new flow here.

**Turned down**
- A personal access token: acts as the operator, and is renewed by hand.
- One App for all flows, narrowed per run: one leaked key would reach everything.

**Look again when** Tackler has taken over the last of these flows
([tackler#221](https://github.com/tunnel49/tackler/issues/221)).

**Evidence:** 2026-12-09, [the options and the full pattern](evidence.md).
