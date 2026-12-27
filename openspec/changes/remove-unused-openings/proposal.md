## Why

The sandbox holds code and text for three things that no step uses: a socket through which the agent asked for the tests, a
scratch volume, and proxies chosen by name. Whoever reads the code or `docs/sandbox.md`, a person or an agent, takes them for
real. A definition can even ask for the last two today: it is accepted, and the act job does nothing with it. The page
goes further, and describes in the present tense a verify job, a hook, limits and private reads that were never built. Since
2026-12-25 it says so at its top, and leaves it to the reader to tell which of its more than 1,000 lines are true.

Task: [loom#701](https://github.com/tunnel49/loom/issues/701), part of
[loom#206](https://github.com/tunnel49/loom/issues/206).

## What Changes

- A definition with `scratch` or `proxies` is refused, like one with any other setting that doesn't exist.
- `run-tests` goes, with its socket and its container. The agent runs the tests itself, in its own container.
- What the tests that went through `run-tests` show about the agent's own container is still tested, without it.
- `docs/sandbox.md` describes only what is built and used.

A step that runs today runs the same afterwards: no definition in `config/sandbox/` has either setting. The model proxy and
its socket stay as they are.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `sandbox-definition`: modifies "Complete isolation unless the definition names an opening", which gets a scenario for a
  setting that doesn't exist.
- `agent-sandbox`:
  - removes "Localhost works inside the sandbox's containers" and adds "Localhost works inside the agent's container". It says
    the same of the agent's container, and no longer speaks of the tests' container.
  - removes "Go tests run without a network", which was about asking for the tests.
  - modifies "The agent builds and tests Go itself", which takes over the scenario "A Go module that names a newer toolchain".

## Impact

**Code**

- `internal/runtests` goes as a whole. Only tests use it, its own and those in `internal/container`.
- In `internal/definition`, the check that a proxy reads nothing more private than the target repository goes with the
  proxies, and so do the visibilities it compares. Nothing else uses them.
- `container.Agent` keeps its sockets: the act job gives the agent the model proxy's through them.
- What the tests in `internal/container` show through `run-tests`, and where it stays tested:

  | What is shown | Afterwards |
  |---|---|
  | A module that names a newer toolchain is tested with the image's Go | Has no other test: it needs one in the agent's own container |
  | A module of the standard library is built and tested, with a local server | `TestAgentTestsGoModule` shows it in the agent's own container already |
  | The agent reaches a socket of the host from its container without a network | `TestRequestFromTheAgentsContainer` in `internal/modelproxy` shows it already, with the model proxy's |
  | gVisor may connect to host sockets only when the agent is given one, and each is mounted alone, never its folder | `TestSocketArgs` stays, with the model proxy's socket as its example. The scenario it names is no longer in the spec: "A request through the proxy" (spec `model-proxy`) is the one it belongs to |

- The tests of the agent's container need gVisor and Podman. They skip themselves in the factory's sandbox and run in ci.
- No file in `.github/` names `run-tests` or its package, so no workflow changes.

**`docs/sandbox.md`**

Not built or not used, so it goes, wherever the page mentions it (sections, tables, the `podman run` example, the lists of
channels and trust assumptions, the comparison with Anthropic's guidance):

- `run-tests`: its container, its socket and trigger service, the full view.
- The scratch volume. Proxies chosen by name, and what was to serve them: the relay on loopback addresses, names in a mounted
  `/etc/hosts`, the fallback to an internal Podman network, the check of which sockets are mounted.
- The verify job, every collector but `lines`, and the examples of rules over their facts.
- The hook that refuses an edit, the managed settings, and telling the agent the policy's patterns up front. No agent is
  given the patterns: finalize checks the patch against them, and that stays.
- Limits on memory, processors and processes. What does limit a run: its turns, the time the act job may take, and the sizes of
  `/tmp` and the home folder.
- Steps that read something private, and what was to follow from it for logs and target repositories.
- Plans: a model proxy in Cloud Run, the fix and chat workflows running in this sandbox, the open points of the POC.

Where a reader would otherwise count on something that isn't there, such as a limit on memory, a sentence may say that there
is none. No design for it stays. The texts are in git's history for whoever builds one of these later.

What describes how the sandbox works today stays, with the reasons for it. These headings and bold openings keep their words,
since comments in the code and in `.github/`, `docs/factory-loop.md` or decision records name them or link to them. The agent
that builds this doesn't see the decision records, and can't change them or `.github/`:

- "A step that reviews", "A step that proposes", "A step that records", "A step that fixes"
- "Three jobs, three VMs", "What crosses between jobs: a patch, not the workspace", "Finalize decides on the result, not on the
  patch text", "Every artifact is encrypted"
- "Inside the act job", "The agent's container", "Files: permissions and policy", "The model proxy"
- "Checks: what the result must show" and "Left out on purpose"

**Not in this change**

- ADR 0015 (`docs/decisions/0015-gvisor-directfs-off/adr.md`) names `internal/runtests` as an example of a container with
  DirectFS off. The decision holds, and `internal/container` and `internal/patch` still show it. A record's text stays as it was.
- `docs/factory-loop.md` describes the factory as it is planned, a verify job included. It stays as it is.
