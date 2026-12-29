## Why

An agent that works on loom's setup scripts learns nothing from their tests. `tests/run.sh` needs `jq`, and the agent's image
has none. Run in the agent's container on 2026-12-29, with the whole repository there, 42 of its 44 tests failed, whether the
scripts were right or wrong. In ci they pass, because GitHub's machine comes with a `jq`.

Task: [loom#997](https://github.com/tunnel49/loom/issues/997), part of
[loom#975](https://github.com/tunnel49/loom/issues/975).

## What Changes

- The agent's image has `jq`, pinned by its SHA-256.
- A test in ci runs `tests/run.sh` in the agent's container under gVisor.

## Limits to hold to

- `jq` is version 1.8.2, the file `jq-linux-amd64` of the release `jq-1.8.2` on https://github.com/jqlang/jq/releases. Its SHA-256 is
  `b1c22172dd303f3be49e935aa56aa48a8b7a46e0bc838b4997d3bb451495870f`. Neither npm nor npx is used to get it.
- It is in the image that `images/agent/` defines, which all Steps share, and isn't added when a Step starts. Whatever is built
  on that image then has it too.
- It is pinned for x86_64 alone, the machine that the factory and ci run on. On any other machine the image's build stops, so
  that no image gets a `jq` that can't run there.
- Nothing is taken out of the image.
- Nothing in `.github/` changes. ci's job for the Go tests already sets up gVisor and builds the image for the tests that need it.
- `config/sandbox/agent-image` stays as it is. The new image has a digest only once `main` has built it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `agent-sandbox`

## Impact

- `images/agent/`, a test that runs the agent's container, and `docs/sandbox.md`.
- The sandbox of the agent that builds this has no network, Podman or gVisor, and doesn't show it `scripts/`. So it can't build the
  image, and both tests skip themselves there, as the others that need the agent's container do. A task for a test is done when the
  test is written and compiles, and the agent's report says that it hasn't run. ci runs it.
- The test takes the repository from the checkout that it runs in. `tests/run.sh`, `tests/fake-gh/gh` and the scripts have to stay
  executable in the test's workspace.
- Every other program that `tests/run.sh` and the scripts it tests call is in the agent's container already. The tests haven't been
  tried with `jq` 1.8.2, which may not be the version on GitHub's machine. If one fails in ci for that reason, no test is left out
  or loosened for it: a person decides, since the agent can't change `scripts/`.
- Agents get `jq` once a later pull request names the new image in `config/sandbox/agent-image`.
- The Steps `implement` and `fix` don't open `scripts/`, so `tests/run.sh` still can't pass for their agents. The Steps that see the
  whole repository can run it.
