## Why

The agent that builds a change can't touch `openspec/`. So after each merge the specs don't say what the code does, until
somebody archives the change by hand in another pull request. On 2026-12-23 seven built changes waited for that at once
([loom PR 541](https://github.com/tunnel49/loom/pull/541)), and changes written meanwhile modified old text.

Task: [loom#460](https://github.com/tunnel49/loom/issues/460), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The commit that finalize pushes also archives the change that the step built, with OpenSpec's own command. No agent
  takes part in it.
- A change with a task that isn't ticked, or that OpenSpec refuses to archive, stays where it is. The pull request is
  opened all the same, and says why.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `step-result`: adds "The pull request archives the change it builds" and "A change that can't be archived stays".

## Impact

- `internal/finalize`, `docs/sandbox.md`, `docs/factory-loop.md`, and `docs/conventions.md`, which has a `docs` pull
  request archive the change.
- It is built after `tick-the-task-list`, by which the agent ticks what it did, after `find-an-archived-change`, by which a
  step that works on the pushed commit still finds the change, and after `stop-an-outdated-change`, since OpenSpec doesn't
  notice when a change's text is older than the requirement it replaces.
- It happens once the patch has been checked, in the same run of `cmd/finalize`, so before the job signs in to GitHub and
  with no change to a workflow file. Which files the patch may change stays as it is: what the archiving changes isn't
  part of the patch.
- The command is `openspec archive <change> -y`. It goes on past tasks that aren't ticked, with a warning. It needs only the
  repository's `openspec/` folder, exits with 1 and changes nothing when it refuses, and takes half a second.
- OpenSpec is code from npm, and finalize is the job that may sign in to GitHub. So it runs in a container with no
  network, none of the job's environment and only the `openspec/` folder to write to. The job's machine has Podman and
  Docker, and npm, but not the agent's image, which is private: `docker.io/library/node:24-trixie-slim`, at the digest in
  `images/agent/Containerfile`, is enough.
- `config/openspec/` holds the `package.json` and `package-lock.json` that pin OpenSpec 2.3.0, with an integrity hash for
  each package. `npm ci --ignore-scripts` installs from them, 23 MB, and no package there has an install script. The
  command is then `node_modules/.bin/openspec`. Tried on 2026-12-23 from these files with no network.
- OpenSpec sends usage statistics unless `OPENSPEC_TELEMETRY` is `0`. ci names its version of OpenSpec in
  `OPENSPEC_VERSION` in `.github/workflows/ci.yaml`.
- The sandbox has no network and no Podman, so the agent can't run OpenSpec. A test that needs it skips itself there and
  runs in ci, as the tests of the agent's image do.
- The step `propose` writes a change and builds none, so it archives nothing.
- What people push to the pull request afterwards isn't looked at: a commit that changes what the code does also edits the
  specs, which the pull request then shows.
- The workflow `factory-merge` merges nothing that the step's policy doesn't name, so it refuses a pull request that
  archives. No repository is on its list yet, and it stays as it is here.
