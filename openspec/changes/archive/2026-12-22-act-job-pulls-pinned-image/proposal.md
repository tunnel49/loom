## Why

The sandbox can check and pull the agent's image, but nothing says which image to run, and the
package is private, so no job can pull it yet.

Task: [loom#324](https://github.com/tunnel49/loom/issues/324), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- The act job exists, with its first step: it pulls the agent's image that a file on loom's
  `main` pins by digest, logged in to the registry only for that.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds the requirement "The act job gets the image pinned on loom's main".

## Impact

- A workflow for the act job, the pin under `config/sandbox/`, and the code the job runs.
- The org secret `PACKAGES_READ_TOKEN` (read packages only) gets its first user.
- Not here: the workspace, the agent's start, the patch, the proxies. Nothing starts an agent yet.
