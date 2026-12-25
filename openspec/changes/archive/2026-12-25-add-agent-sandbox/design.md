# Design

Written for the whole sandbox, before it was built. Some of it wasn't built, or is no longer used: see proposal.md.

## Context

See proposal.md for why. The full design, with its six security reviews folded in, is
[`docs/sandbox.md`](../../../docs/sandbox.md); this file records the choices the specs leave open
and why, and points there for the detail. Steps run as GitHub Actions jobs on GitHub-hosted VMs,
called from product repositories; the subscription's OAuth token (ADR 0003) is the model
credential; Tackler declares cloud resources.

## Goals / Non-Goals

**Goals:**
- Every way in and out of the agent's boundary is one we built and test, within the trust
  assumptions in `docs/sandbox.md` ("Why the isolation can be complete").
- Each rejected form (pattern, patch entry, model request, check failure) has its own test.
- Guards only where one failure is enough to do harm. The per-step allow-list, the sandbox and
  review of the pull request are the gate; a threat that needs a faulty pipeline, a faulty
  definition, a malicious agent and a reviewer who misses it, all at once, gets no code, and
  nothing is guarded by a block list (owner, 2026-12-17; the audit on #206).

**Non-Goals:**
- Keeping the model token off the VM (a later change, #210).
- Making the agent's code safe: it is reviewed on the pull request.
- Guarding against a hostile agent with checks: facts from code the agent wrote guard only against
  a careless one; the pull request review stays the backstop.
- The agent harming only its own run: filling its disk, flooding its own sockets, spending its
  run's model use. The step's time limit and `--max-turns` bound it.

## Decisions

**D1. Jobs on fresh VMs, passing only artifacts.** prepare, act, verify (only when a check
runs code) and finalize each get a fresh hosted VM. Finalize checks out the commit itself and
never trusts the act job for what went in. Alternative: one job; rejected because the push
token and the agent would share a VM.

**D2. gVisor container as the boundary, started by rootless Podman.** Anthropic's hardened
container flags under `runsc`, started by the runner user through rootless Podman after the job
has stopped Docker and dropped its own sudo, so nothing after setup runs as root,
`--network none` (a loopback of the container's own and nothing else, made by gVisor with
`network=none`; loom#320), uid 64000, read-only root, limits on CPU, memory and processes. Alternatives: a bubblewrap or sandbox-runtime layer (shares the host
kernel; left out), rootful Docker with `userns-remap` (`--userns=host` still wrote the host's
`/etc` in a 2026-12-17 trial; rejected), a setuid launcher in front of Docker (the socket stays
root-equivalent; replaced), rootless Docker (a daemon, and no way found to map the `workspace`
group in), `runsc` alone with our own bundle (can't map the group in), a firewall inside the
container (needs capabilities; nothing to filter with no network).
`runsc` runs with DirectFS off (`directfs=false`), for the agent's container and the tests':
gVisor's kernel opens no host file itself, every file goes through the gofer. A lasting
default, not a stopgap: it is least privilege (the sandboxed kernel holds no host file
descriptors it opens itself), so it shuts out future DirectFS flaws as well as the known ones (a
chain of gVisor flaws reached host root through DirectFS in 2026, and a bypass of its fix is
reported; loom#316; ADR 0015). The cost is slower file operations, which matter
little because the agent's time goes to the model, not to its tools in the sandbox.
Alternative: DirectFS on (gVisor's default, faster file access; rejected for the exposure).
Until the runner user has cgroup delegation (task 6.5), `runsc` runs with `ignore-cgroups`, so
the container has no CPU, memory or process limits yet. The image is pulled by digest before the
container runs (`--pull never` then): pulled under the agent's uid and gid maps, a layer with an
owner they don't map can't be unpacked.

**D2a. The agent's image: Claude Code's native binary, pinned by a lockfile.** `images/agent/`
builds it: `npm ci --ignore-scripts` from `package-lock.json` (npm checks each package's
integrity hash), then the native binary is copied from the platform package
(`@anthropic-ai/claude-code-linux-<arch>`) onto a `debian` base pinned by digest, owned by root,
with `USER 64000`. Claude Code now ships as a native binary that its wrapper package's install
script copies into place; taking it from the platform package directly means no install script
runs and the image needs no Node. Alternatives: Anthropic's install script (`curl | bash`, no
lockfile), `npm install -g` with scripts on (runs package code at build).

**D2b. The image is published from `main` with GitHub's build provenance.** The workflow
`agent-image.yaml` (on a push to `main` that changes `images/agent/` or the workflow, or run by
hand on `main`) builds `images/agent/` with Podman, the engine the sandbox runs it with, pushes it
to `ghcr.io/tunnel49/loom/agent` (tagged with the commit) and records the digest the push
returns. `actions/attest` then signs SLSA build provenance for that digest (Sigstore's public
instance, loom being public) and stores it with GitHub's attestations and in the registry. The
run checks its own attestation with `gh attestation verify oci://…@<digest> --repo tunnel49/loom
--signer-workflow tunnel49/loom/.github/workflows/agent-image.yaml --source-ref refs/heads/main`,
the same check made before the agent's image is pulled (change `check-agent-image`), so the first run on `main` is
that check's test. The package came out private (GitHub has no API for its visibility), so a job
that checks or pulls the image logs in to the registry first.
A branch can push its own workflow but not get `main` or this workflow into the provenance: the
certificate holds the ref and workflow GitHub's OIDC token names. Alternatives:
`docker/build-push-action` (the documented example; a second build engine and three third-party
actions), cosign keys of our own (a key to keep), no provenance (a pushed tag proves nothing).

**D3. The workspace is a copy, not mounts.** The act job copies the readable and writable
paths into the workspace folder; every file stays `builder`'s, readable ones with mode `644`,
writable ones `664` in a dedicated `workspace` group, which is mapped into the agent's container
(a `/etc/subgid` line for the runner user, `--gidmap`, `--group-add`),
their folders `1775` (sticky). Nothing needs root, unlike a `chown` to the agent or a setuid
helper (rejected 2026-12-17). `run-tests` gets a fresh full copy per
call with the agent's current files copied over it (links as links). Alternatives: bind mounts
per path (files become mount points the agent can't rename) and an overlay on a layer the agent
changes (undefined in the kernel); both rejected (sixth review C6, C7).

**D3a. An optional scratch volume, outside the workspace.** `scratch: <size>` gets the agent an
empty `/scratch` on its own fixed-size file system, made in setup, writable
through the `workspace` group, mounted only in the agent's container and thrown away with the job.
Being outside `/workspace`, it never reaches the patch and needs no permission or policy pattern.
Alternatives: a larger `/tmp` (`tmpfs` lives in memory, and a build's output can be gigabytes), a
writable folder in the workspace (it would have to be kept out of the patch by a rule rather than
by where it is).

**D4. A patch, made in a throwaway container.** Once the agent has stopped, git compares its
workspace with the view it was given, built a second time (binary, no rename detection, `.git`
refused first), in a gVisor container with both folders read-only (archived change `sandbox-patch-container`),
no network and git configured to ignore anything in the workspace. Finalize applies the patch to
its own checkout and checks the result's paths and modes. Alternative: upload the workspace;
rejected because a trusted step would walk agent-made files and links.

**D4a. Finalize applies to the index only.** Finalize applies the patch with `git apply --cached`
to its checkout of the step's commit, so the working tree is never written; attributes come from
the empty tree (`--attr-source`) and hooks from nowhere (`core.hooksPath=/dev/null`), so nothing
in the patch or the checkout can make checking run a filter or hook. It checks the paths `git diff --cached` lists
against `HEAD` by the policy alone: symlinks, submodules and executable bits get no check of their
own (owner, 2026-12-17: the path policy and review already limit what a link, submodule or
executable can reach). A refusal by `git apply`, such as a path beyond a link, fails the step with
git's own message. Alternative: `--index`, which writes files and runs `post-index-change` hooks.

**D5. Proxies outside, on Unix sockets.** Each proxy runs as its own container and user and listens on a socket
file mounted alone into the container (`runsc --host-uds=open`); a loopback relay inside gives
URL-only tools an address per proxy, with names in a read-only `/etc/hosts`. Fallback if host
sockets don't work on hosted runners: an `--internal` Podman network with only the agent and the
proxies.

**D6. Model proxy: Envoy with a short filter.** Envoy (`credential_injector`, the two routes, the
CLI's beta headers) with a short filter for three rules: no server tool, no `mcp_servers`, no
`url` source (owner, [360a5fb](https://github.com/tunnel49/loom/commit/360a5fb)). Built in the
change `model-proxy-no-web-access`, as an allow-list. Alternative:
an `ext_proc` service of ours that parses each body, allows known fields only and re-serialises
it, against escapes, duplicate keys and compression; dropped (audit on #206) because they guard
against requests the CLI never sends, made by a hostile process, and a whole extra service is
too much for that.

**D7. Checks in CEL over collector facts.** Rules in CEL with the `sets` extension (no side
effects, bounded cost); facts as JSON from collectors in loom's `main`. Owner decision
2026-12-16, over Rego and a fixed catalogue of checks. Code-running collectors (`tests`,
`coverage`, `mutants`) run in the verify job, which runs finalize's policy checks first; each
collector parses its tool's report inside its container, and the verify job reads only the facts.
Finalize evaluates the rules.

**D8. Envelope encryption with Cloud KMS.** AES-256-GCM with a fresh data key and nonce per file,
the data key wrapped by a symmetric Cloud KMS key declared in Tackler, reached through Workload
Identity Federation bound to environments restricted to `main`. No binding of a file to its run:
each job fetches its own run's artifacts, so using another run's file needs a broken pipeline.
A sealed file (`internal/envelope`) is `LOOMENV1`, the wrapped key's length (2 bytes), the
wrapped key, the nonce and the ciphertext; everything before the nonce is GCM's additional data.
The data key is wrapped through Cloud KMS's REST `encrypt` and `decrypt` with the job's access
token; a refusal keeps Cloud KMS's status and message.

**D9. The job log, wrapped.** The agent's and `run-tests`' output go to the job log inside
`::stop-commands::<random>`, so logs stay usable for troubleshooting and no line acts as a
workflow command. A step that read anything non-public sends them only to encrypted artifacts.

## Risks / Trade-offs

- [A gVisor escape in the act job exposes the year-long model token] → revoke on suspicion;
  keep the token off the VM later (#210).
- [A gVisor escape in the verify job can forge facts] → checks are quality gates, not the
  boundary; the policy still decides what can be pushed, and the pull request is reviewed.
- [Every host process the agent talks to parses agent-chosen bytes outside gVisor] → pinned,
  patched, own user, nothing but its socket and upstream, a test per rejected form.
- [Mutation testing is slow] → a cap on mutants per step, picked with the mutation tool.
- [A CLI upgrade sends a new beta header] → the model proxy refuses it loudly; the list is updated
  with the pinned CLI.

## Migration Plan

New capability; nothing to migrate. The existing implement, fix and chat agents keep running
until the factory on Temporal replaces them.

## Open Questions

From `docs/sandbox.md` "Open points for the POC", none changing the specs:
- ~~`runsc --host-uds=open` on a hosted runner, or the internal-network fallback (D5).~~ Answered: it works (task 2.8a, in ci); no fallback.
- ~~`ANTHROPIC_UNIX_SOCKET` with the proxy, or the loopback relay.~~ Answered: the socket (change `model-proxy-credential`).
- ~~The beta headers the pinned CLI sends with the OAuth token.~~ Answered: ten (change `model-proxy-no-web-access`).
- Which mutation tool per language, and the cap on mutants.
