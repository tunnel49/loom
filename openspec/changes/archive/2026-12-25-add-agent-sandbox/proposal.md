# Proposal

## Why

The factory POC ([#206](https://github.com/tunnel49/loom/issues/206), theme
[#204](https://github.com/tunnel49/loom/issues/204)) runs an agent step unattended, so its limits
must be enforced, not asked for. [`docs/sandbox.md`](../../../docs/sandbox.md) designs that
sandbox and has been through six security reviews; this change states what it must do as
testable outcomes, so it can be built test first.

## What Changes

The change was written for the whole sandbox, before any of it was built. On 2026-12-25 it was cut down to what is built
and in use, so that it can be archived. What other changes have taken over is in the specs already.

- A **sandbox definition** per step, read only from loom's `main`: which files the agent can read and write, and which
  changes it may make. A malformed definition is rejected before any job runs.
- **The agent's workspace** holds only the files that its definition makes readable or writable, and nothing leaves it
  but a patch.
- **The agent's image** is built from loom's `main` only, with provenance.

Left out, with the reason:

- `run-tests`, through which the agent asked for the tests: it runs them itself now.
- The scratch volume and proxies chosen by name: no step uses them, and the act job never read them.
  [#701](https://github.com/tunnel49/loom/issues/701) takes these and `run-tests` out of the code.
- Refusing edits while the agent works, and ignoring settings that it writes: the file permissions and the check of the
  patch hold already, and a hook that it adds runs only in its own sandbox.
- Rules for steps that read something private: no step does.
- Limits on memory, processors and processes: they would guard only the agent's own run, which has a time limit.
- Checks of what the tests show: [#492](https://github.com/tunnel49/loom/issues/492),
  [#502](https://github.com/tunnel49/loom/issues/502) and [#504](https://github.com/tunnel49/loom/issues/504).
- That only jobs on `main` can decrypt: Google Cloud decides that, so it belongs in Tackler's specs.
- That the agent finds no credential: still wanted, with a test inside the container ([#702](https://github.com/tunnel49/loom/issues/702)).

## Capabilities

### New Capabilities

- `sandbox-definition`: where a step's definition comes from, and which definitions are rejected before any job runs.

### Modified Capabilities

- `agent-sandbox`: adds what is in the workspace, what the agent can change there, what leaves it, and where the image
  comes from.

## Impact

- Text only. The code is on `main`.
- `docs/sandbox.md` still describes the parts that are left out, and says at its top that they aren't built or used.
