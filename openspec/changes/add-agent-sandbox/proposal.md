# Proposal

## Why

The factory POC ([#206](https://github.com/tunnel49/loom/issues/206), theme
[#204](https://github.com/tunnel49/loom/issues/204)) runs an agent step unattended, so its limits
must be enforced, not asked for. [`docs/sandbox.md`](../../../docs/sandbox.md) designs that
sandbox and has been through six security reviews; this change states what it must do as
testable outcomes, so it can be built test first.

## What Changes

- A **sandbox definition** per step, read only from loom's `main`: permissions (which files the
  agent can read and write), policy (which changes it may make), checks (what the result must
  show), named proxies and limits. A malformed definition is rejected before any job runs.
- **An isolated agent step**: the agent sees only the files its definition makes readable or
  writable, has no network but the proxies its definition names, holds no credential, can run
  the repository's tests and see their output, and hands back nothing but a patch.
- **The step's result is validated before the push**: a patch that changes anything the policy
  doesn't allow, or anything a reviewer couldn't see on GitHub, is rejected whole. A valid one is
  pushed only to the step's own branch and opened as a pull request from fixed templates.
- **A model proxy** is the agent's only route to the model: it holds the credential and lets
  through only checked model requests, nothing that makes Anthropic reach out on the agent's
  behalf.
- **Checks**: rules over facts gathered about the tree before and after the step, so a step such
  as a test refactor must show that its tests still check the same behaviour. Checks fail
  closed.
- **Run artifacts** (workspace, patch, facts, transcript, request log) are encrypted, bound to
  their run, and nothing the agent produced reaches the public job log.

Out of scope here: the Temporal Workflow and Activity that schedule a step, and the jobs' callers
on loom-e2e (#206's other tasks); keeping the model token off the VM (a later change); hardening
the rest of the factory after the push (fix, chat, merge running through the sandbox), listed in
`docs/sandbox.md` as follow-up.

## Capabilities

### New Capabilities

- `sandbox-definition`: what a step's definition holds, where it comes from, and which
  definitions are rejected before any job runs (patterns, protected names, non-public reads).
- `agent-sandbox`: what the agent can see, change and reach while it works, and what leaves the
  sandbox (only a patch).
- `step-result`: how the returned patch is judged against the definition, and how a valid one is
  pushed and opened as a pull request.
- `model-proxy`: which model requests reach Anthropic, with the credential added outside the
  sandbox.
- `step-checks`: rules over facts about the tree before and after a step, where those facts come
  from, and how checks fail.
- `step-artifacts`: how a run's artifacts and logs are protected from third parties and from
  being swapped between runs.

### Modified Capabilities

None: loom has no specs yet; this change also sets up OpenSpec in loom.

## Impact

- New: `openspec/` (config, this change), the OpenSpec skills in `.agents/skills/` (linked from
  `.claude/skills/`), and an OpenSpec validation step in ci.
- To build: reusable workflows for the prepare, sandbox, referee and finalize jobs; the agent
  image and its build workflow; the model proxy (Envoy plus a request check service); the
  `run-tests` trigger; the patch, policy and check evaluation code in Go; a Cloud KMS key and
  Workload Identity binding declared in Tackler.
- Depends on: [#208](https://github.com/tunnel49/loom/issues/208) (the agent's starting context),
  [#210](https://github.com/tunnel49/loom/issues/210) (where the model token lives), Tackler for
  the KMS key.
