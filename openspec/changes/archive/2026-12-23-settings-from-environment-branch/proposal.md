## Why

Loom's code holds one organization's values: the Google project and sign-in provider, a key's name and the
client IDs of two Apps. One of those also has a repository variable that is used in its place. So a value
can have two sources, a change to the variable has no review, and nobody else can use the code unchanged.

Task: [loom#393](https://github.com/tunnel49/loom/issues/393).

## What Changes

- The sandbox's three jobs and app-setup read these values from `settings.env` on the branch `environment`.
  That branch has `main`'s protection and holds no code. It is public, so it holds no secret.
- The code names only the branch and the file.
- app-setup reads and writes no repository variable. When it has set up its own App, it says which line to
  put in the file.
- A change to the settings starts no run; the next run uses it.

Secrets are not part of this, nor the client IDs that GitHub environments hold beside an App's key.

## Capabilities

### New Capabilities

- `organization-settings`: where the workflows get the values that belong to one organization.

### Modified Capabilities

None.

## Impact

- `.github/workflows/sandbox.yaml`, `finalize.yaml` and `app-setup.yaml`, `scripts/app-setup.sh`,
  `internal/envelope` and the three jobs that use its key.
- `config/sandbox/artifact-key`, `apps/app-setup.client-id` and `apps/finalize.client-id` go away.
- The settings have to be on the branch before this merges.
