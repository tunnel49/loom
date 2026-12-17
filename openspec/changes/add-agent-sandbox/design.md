# Design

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

**Non-Goals:**
- Keeping the model token off the VM (a later change, #210).
- Making the agent's code safe: it is reviewed on the pull request.
- Guarding against a hostile agent with checks: facts from code the agent wrote guard only against
  a careless one; the pull request review stays the backstop.
- The agent harming only its own run.

## Decisions

**D1. Jobs on fresh VMs, passing only artifacts.** prepare, sandbox, referee (only when a check
runs code) and finalize each get a fresh hosted VM. Finalize checks out the commit itself and
never trusts the sandbox job for what went in. Alternative: one job; rejected because the push
token and the agent would share a VM.

**D2. gVisor container as the boundary, started by rootless Podman.** Anthropic's hardened
container flags under `runsc`, started by the runner user through rootless Podman after the job
has stopped Docker and dropped its own sudo, so nothing after setup runs as root,
`--network none`, uid 64000, read-only root, limits on CPU, memory, processes, and a fixed-size
loop-mounted workspace. Alternatives: a bubblewrap or sandbox-runtime layer (shares the host
kernel; left out), rootful Docker with `userns-remap` (`--userns=host` still wrote the host's
`/etc` in a 2026-12-17 trial; rejected), a setuid launcher in front of Docker (the socket stays
root-equivalent; replaced), rootless Docker (a daemon, and no way found to map the `workspace`
group in), `runsc` alone with our own bundle (can't map the group in), a firewall inside the
container (needs capabilities; nothing to filter with no network).

**D3. The workspace is a copy, not mounts.** The sandbox job copies the readable and writable
paths onto the workspace file system; every file stays `builder`'s, readable ones with mode `644`,
writable ones `664` in a dedicated `workspace` group, which is mapped into the agent's container
(a `/etc/subgid` line for the runner user, `--gidmap`, `--group-add`),
their folders `1775` (sticky). Nothing needs root, unlike a `chown` to the agent or a setuid
helper (rejected 2026-12-17). `run-tests` gets a fresh full copy per
call with the agent's current files copied over it (links as links). Alternatives: bind mounts
per path (files become mount points the agent can't rename) and an overlay on a layer the agent
changes (undefined in the kernel); both rejected (sixth review C6, C7).

**D3a. An optional scratch volume, outside the workspace.** `scratch: <size>` gets the agent an
empty `/scratch` on its own fixed-size file system, made in setup like the workspace's, writable
through the `workspace` group, mounted only in the agent's container and thrown away with the job.
Being outside `/workspace`, it never reaches the patch and needs no permission or policy pattern.
Alternatives: a larger `/tmp` (`tmpfs` lives in memory, and a build's output can be gigabytes), a
writable folder in the workspace (it would have to be kept out of the patch by a rule rather than
by where it is).

**D4. A patch, made in a throwaway container.** git records the workspace before the agent starts
and diffs it after (binary, no rename detection, `.git` refused first) in a gVisor container with
no network and git configured to ignore anything in the workspace. Finalize applies the patch to
its own checkout and judges the result's paths and modes. Alternative: upload the workspace;
rejected because a trusted step would walk agent-made files and links.

**D4a. Finalize applies to the index only.** Finalize applies the patch with `git apply --cached`
to its checkout of the step's commit, so the working tree is never written; attributes come from
the empty tree (`--attr-source`) and hooks from nowhere (`core.hooksPath=/dev/null`), so nothing
in the patch or the checkout can make judging run a filter or hook. It judges `git diff --cached
--raw` against `HEAD`: paths and modes. A new submodule passes only where `policy.allow` holds the exact path (`/` and the path,
no wildcard); so does a new symlink whose target (read from the applied blob, never followed) is
absolute or, joined to the link's folder, leaves the repository or reaches `.git` or a protected
name. Other links pass on the policy alone: the path policy already limits where they go, and
their target is what later checkouts follow (owner, 2026-12-17). An executable bit is judged by
the policy alone: whatever runs a file names its path, which the policy limits (owner,
2026-12-17). A refusal by `git apply`, such as a path beyond a link, fails the step with
git's own message. Alternative: `--index`, which writes files and runs `post-index-change` hooks.

**D5. Proxies outside, on Unix sockets.** Each proxy runs as its own container and user and listens on a socket
file mounted alone into the container (`runsc --host-uds=open`); a loopback relay inside gives
URL-only tools an address per proxy, with names in a read-only `/etc/hosts`. Fallback if host
sockets don't work on hosted runners: an `--internal` Podman network with only the agent and the
proxies.

**D6. Model proxy: Envoy plus a small check service.** Envoy (`credential_injector`, routes,
header allow-list, rate limit, request cap) with an `ext_proc` service of ours that parses each
body strictly and forwards it re-serialised. Alternative: text matching; rejected because escapes,
duplicate keys and compression slip past it. Whether the service stays ours is open.

**D7. Checks in CEL over collector facts.** Rules in CEL with the `sets` extension (no side
effects, bounded cost); facts as JSON from collectors in loom's `main`. Owner decision
2026-12-16, over Rego and a fixed catalogue of checks. Code-running collectors (`tests`,
`coverage`, `mutants`) run in the referee job, which runs finalize's policy checks first; each
collector parses its tool's report inside its container, and the referee reads only the facts.
Finalize evaluates the rules.

**D8. Envelope encryption with Cloud KMS.** AES-256-GCM with a fresh data key and nonce per file,
the data key wrapped by a symmetric Cloud KMS key declared in Tackler, reached through Workload
Identity Federation bound to environments restricted to `main`. Associated data: run ID, attempt,
prepare's tree hash and the artifact's role. The OIDC token is minted only in the steps that
encrypt or decrypt, after the last container that runs agent or tree code has stopped.

## Risks / Trade-offs

- [A gVisor escape in the sandbox job exposes the year-long model token] → revoke on suspicion;
  keep the token off the VM later (#210).
- [A gVisor escape in the referee job can forge facts] → checks are quality gates, not the
  boundary; the policy still decides what can be pushed, and the pull request is reviewed.
- [Every host process the agent talks to parses agent-chosen bytes outside gVisor] → pinned,
  patched, own user, nothing but its socket and upstream, a test per rejected form.
- [Mutation testing is slow] → a cap on mutants per step, picked with the mutation tool.
- [A CLI upgrade sends a new request field] → the model proxy refuses it loudly; the allow-list
  is updated with the pinned CLI.

## Migration Plan

New capability; nothing to migrate. The existing implement, fix and chat agents keep running
until the factory on Temporal replaces them.

## Open Questions

From `docs/sandbox.md` "Open points for the POC", none changing the specs:
- `runsc --host-uds=open` on a hosted runner, or the internal-network fallback (D5).
- `ANTHROPIC_UNIX_SOCKET` with the proxy, or the loopback relay.
- The beta headers the pinned CLI sends with the OAuth token.
- Which mutation tool per language, and the cap on mutants.
- Whether `.github/` needs protecting if factory repositories need no workflows of their own
  (until decided, it stays protected).
