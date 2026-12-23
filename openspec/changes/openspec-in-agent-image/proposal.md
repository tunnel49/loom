## Why

The agent's image has no OpenSpec. So a step that writes a change can't check what it wrote, and the factory can't archive
the change that it built.

Task: [loom#500](https://github.com/tunnel49/loom/issues/500), part of
[loom#453](https://github.com/tunnel49/loom/issues/453).

## What Changes

- The agent's image holds the command `openspec` and the Node.js that it runs on, at the version of OpenSpec that ci
  validates with.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`: adds "The agent can run OpenSpec".

## Impact

- `images/agent/Containerfile`, tests beside those of the image in `internal/container`, and `docs/sandbox.md`.
- `images/agent/openspec/package.json` and its `package-lock.json` pin OpenSpec 2.3.0 with an integrity hash for each
  package. The sandbox has no network, so the agent can't make them: they are put on `main` by hand before this is built.
  `npm ci --ignore-scripts` installs from them, and no package in them has an install script. Installed, they are 23 MB,
  and the command is `node_modules/.bin/openspec`, a link into the package beside it.
- They stay apart from the `package.json` of Claude Code, of which the image keeps only the binary.
- OpenSpec 2.3.0 needs Node.js 22.20 or later. The image that Claude Code is installed in, `node:24-trixie-slim`, has it at
  `/usr/local/bin/node`. The agent's own image has no Node.js, and is also Debian trixie.
- ci names its version of OpenSpec in `OPENSPEC_VERSION` in `.github/workflows/ci.yaml`.
- OpenSpec sends usage statistics unless `OPENSPEC_TELEMETRY` is `0`, and says so on each run. In the image it is `0`.
- Tried 2026-12-23 on loom's `openspec/` folder, as uid 64000, with no network and a home folder that isn't there:
  validating everything and archiving a change both work. Not tried in the image itself.
- The agent runs as uid 64000 with a read-only image, so all of it has to be readable to everyone.
- The sandbox has neither Podman nor a network, so the agent can't build the image. The tests that need it skip themselves
  there, as the image's other tests do, and ci runs them.
- No step's instructions or files change. The step `implement` still has none of `openspec/changes/`.
- Merging this publishes the new image. The steps use it once a second pull request, by hand, changes the pin in
  `config/sandbox/agent-image`.
