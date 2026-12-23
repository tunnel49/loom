## Why

The check of an agent's patch is built, but no job runs it, so nothing uses the patch the act job
hands back.

Task: [loom#357](https://github.com/tunnel49/loom/issues/357), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- Adds the third job of a sandboxed step, finalize: it checks the act job's patch on a fresh checkout
  of the step's commit and lists the files it changes on the run page.
- A patch that changes nothing is rejected.
- The step `trial` gets a policy, which it needs to pass.

## Capabilities

### New Capabilities

- `step-result`: how a step's patch is checked. Adds "The finalize job checks the step's patch". The
  requirements on the check itself, "Checked on the applied result, against the step's commit",
  "Nothing from the patch is run", "Changes outside the policy are rejected whole" and "Unsafe entries
  are rejected", move here from the change `add-agent-sandbox`.

### Modified Capabilities

None.

## Impact

- `.github/workflows/sandbox.yaml`, a new command `finalize`, `internal/result`,
  `config/sandbox/trial.yaml`, docs.
- Not here: pushing the result and opening the pull request
  ([loom#358](https://github.com/tunnel49/loom/issues/358)).
