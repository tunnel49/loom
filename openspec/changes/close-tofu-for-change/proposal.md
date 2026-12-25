## Why

For now the factory leaves the OpenTofu code in tackler alone. Its Go code is open to the factory. But the step `implement`
can change `tofu/` in every repository today, and tackler is the only one that has that folder. So nothing but the wording
of a Task keeps an agent from changing it. Tackler's Go tests read the files there, so the agent still has to find them.

Task: [loom#531](https://github.com/tunnel49/loom/issues/531), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The step `implement` opens `tofu/` for reading only, and its policy allows no change there.
- The same holds for the step `fix`, which has to open and allow the same as `implement`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `implement-step`: modifies "The implement step opens the code, its configuration and its documentation" and "The
  implement step's agent finds no more than its work takes".

`fix-step` stays as it is: its requirement "The fix step can change what the implement step can" already covers `fix`.

## Impact

- `config/sandbox/implement.yaml`, `config/sandbox/fix.yaml`, `docs/sandbox.md`, and the tests that expect `tofu/` to be
  open for change. No other code changes.
- `tofu/` has to leave both lists that open it for change, what the agent can write and what the policy allows, and join
  what the agent can read. Leaving it out of the first two alone would hide the folder, and tackler's tests would fail.
- Every repository gets the same definition. A pattern that matches nothing there opens nothing.
- `config/` stays open, since loom's own is changed there. In tackler it holds the data that the OpenTofu code applies. That
  a Task leaves it alone is up to whoever picks the Task, for now.
- The tests that start the agent's container need Podman and gVisor. They skip themselves in the agent's sandbox and run in
  ci.
- The older agents that run in GitHub Actions without the sandbox (`.github/workflows/implement.yaml` and `fix.yaml`) don't read
  these definitions, and stay as they are.
- The definitions count from the first run after the merge.
