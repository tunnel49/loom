# Sandbox isolation for agent steps

Design for running one agent step in isolation ([#206](https://github.com/tunnel49/loom/issues/206),
theme [#204](https://github.com/tunnel49/loom/issues/204)). Terms as in [glossary.md](glossary.md).
Status: proposal for the POC; nothing here is built yet.

The design follows Anthropic's guidance for running Claude Code unattended:
[Choose a sandbox environment](https://code.claude.com/docs/en/sandbox-environments) (a custom
container) and [Securely deploying AI agents](https://code.claude.com/docs/en/agent-sdk/secure-deployment)
(hardened container, gVisor, the proxy pattern, the Unix socket architecture). Where it differs,
[the last section](#where-we-follow-anthropics-guidance-and-where-we-differ) says how and why.

## Goal

An agent step can read only what its sandbox definition hands it, write only the paths it may
write, and talk to nothing but the proxies it is given. It cannot reach GitHub, the runner, the
internet or a credential. Within the trust assumptions below, every way in and out of the
**security boundary** is one we built and check, so the isolation is complete rather than best
effort.

## Complete isolation by default, named openings per Activity

Complete isolation is the baseline every Activity starts from: an empty network (no proxy at all),
a read-only workspace with no write paths, no credential, the default limits. A non-agent Activity
(a referee check, a test run) stays exactly that. An agent Activity's baseline adds one thing, the
`model` proxy, because Claude Code must reach the model; with
`CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1` the model calls are its only traffic. Each Activity's
sandbox definition then adds only the openings it needs, each one named:

| Opening | Example |
|---|---|
| A proxy, by name, with its own allow-list | a package mirror; a read-only GitHub API for one repository |
| Read paths | `openspec/`, `tests/` for a test-writing step |
| Write paths | `tests/behaviour/` for that same step |
| Limits | a longer timeout or more memory for a heavy build |

There is no general loosening: no "network on", no writable root, no extra capabilities, no
credential inside the container. An Activity that needs something new gets a new named proxy,
reviewed like any other trusted code. Finalize checks the returned workspace against the same
definition, so what a step may write is stated once.

## Three jobs, three VMs

A step runs as three GitHub Actions jobs. Each gets a fresh GitHub-hosted VM, and only workflow
artifacts pass between them.

| Job | Trusted? | Holds | Does |
|---|---|---|---|
| prepare | yes | `contents: read` | Checks out the repo, builds the workspace from the definition's read paths (no `.git`, no history, no remote, no secret-bearing files), uploads it |
| sandbox | the job yes, the agent no | `permissions: {}`; the model credential, given to the model proxy only | Starts the proxies and the agent's container, waits, uploads the workspace as the agent left it |
| finalize | yes | the token to push and open the PR; the Temporal key | Compares the returned workspace with what went in, rejects any change outside the write paths, commits, pushes, opens the PR, completes the Activity |

Finalize treats the returned workspace as data. It never runs anything from it: no build, no
hooks, no scripts. It diffs, checks paths and pushes.

## Inside the sandbox job

The job's own steps run as the runner user, which has passwordless sudo. They are our code,
pinned by commit SHA, and they finish setting up before the agent starts: install gVisor
(`runsc`), start the proxies, start the agent. No Actions cache is used in this job.

### The agent's container

Anthropic's hardened container, run under gVisor:

```bash
docker run --runtime=runsc \
  --cap-drop ALL --security-opt no-new-privileges \
  --read-only \
  --tmpfs /tmp:rw,noexec,nosuid,size=100m \
  --tmpfs /home/agent:rw,noexec,nosuid,size=500m \
  --network none \
  --memory 4g --cpus 2 --pids-limit 600 \
  --user 1000:1000 \
  -v "$WORKSPACE":/workspace:ro \
  -v "$WORKSPACE/<write path>":/workspace/<write path>:rw \
  -v "$PROXY_DIR":/run/proxy:ro \
  agent-image@sha256:…
```

- **Runtime:** gVisor. The agent's system calls go to gVisor's own kernel, not the VM's.
- **User:** non-root, no capabilities, no sudo in the image, no Docker socket.
- **Image:** pinned by digest; holds the Claude CLI at a pinned version and the step's tools.
- **Limits:** CPU, memory and process count on the container; a wall-clock timeout on the job;
  `--max-turns` on the agent.
- **Permission mode:** `--dangerously-skip-permissions`, which Anthropic allows inside a container
  or VM as a non-root user: the boundary, not prompts, keeps the agent in.
- **Environment:** no secrets. The model credential stays with the model proxy.

### File system: ACLs the agent can see

The agent should not even think it can write outside its workspace, so the limits are in the
mounts, not only in finalize's check afterwards:

- The container's root file system is read-only (`--read-only`).
- The workspace is mounted **read-only** as a whole.
- Each of the definition's write paths is bind-mounted **read-write** on top of it. Only those
  directories (and new files inside them) can change.
- `/tmp` and the agent's home directory are `tmpfs` for the CLI's own state; they are thrown away
  and never handed back.

A write anywhere else fails at once with `Read-only file system`, which the agent sees and can
report. Finalize's path check stays as a second line: a mount mistake can't slip a change through.
Finalize also rejects changes to files that make later steps run code or change an agent's
settings (`.claude/`, `.mcp.json`, `CLAUDE.md`, `.github/workflows/`, git hooks), unless the
definition names them; this mirrors the paths sandbox-runtime always denies.

### Network: only proxies, only on localhost

This is Anthropic's **Unix socket architecture**. The agent's container has `--network none`: a
loopback interface and nothing else, so a DNS lookup or a connection to any other host fails.

Each proxy runs **outside** the container, in the sandbox job, and listens on a Unix socket in a
directory mounted into the container. Claude Code can send its model requests straight to the
model proxy's socket (`ANTHROPIC_UNIX_SOCKET`, see below). For a tool that only takes a URL, a
small relay inside the container listens on IPv4 loopback and passes each connection to its
socket: one address per proxy from `127.0.0.0/8` (`127.0.0.2`, `127.0.0.3`, ...), each on its
service's usual port, so a proxy can be named in `/etc/hosts` without port numbers. (IPv6 loopback
is the single address `::1`.) The agent sees only loopback addresses;
each one leads to exactly one proxy, which decides what goes further.

**Names.** The loopback addresses get names through a read-only `/etc/hosts` mounted into the
container, using our own names (`model.gateway`, `github.gateway`, ...); there is no DNS resolver,
so any other name fails to resolve. If a tool insists on a real hostname (`api.github.com`), the
same file can map it to the proxy's address, with a trade-off: the tool then speaks TLS to the
proxy, which must either terminate TLS with a certificate from a CA we install in the image (and
so can inspect and inject) or pass the tunnel through untouched (and so can only allow or deny by
name). Our own names over plain HTTP to the relay avoid that; a real hostname is an opening the
definition names.

Why a socket and not a shared network: containers that share a network namespace (a pod, or
Docker's `network_mode: container:`) share its egress too, so the agent would have the proxy's
internet access. A Unix socket crosses the boundary as a file, not as a network.

gVisor needs one setting for this: `runsc` connects to host Unix sockets only when started with
host socket access (`--host-uds=open` in its runtime arguments). The POC checks that first. If it
can't be used, the fallback is a Docker `internal` network holding only the agent and the proxies,
with DNS turned off: still no route out, but the agent then sees the proxies' addresses instead
of only localhost.

### The model proxy

Anthropic's **proxy pattern**: the credential lives outside the boundary and the proxy injects it.
Claude Code is pointed at its socket with `ANTHROPIC_UNIX_SOCKET=/run/proxy/model.sock`, so the
proxy sees each request in plain text (no TLS tunnel, so no domain fronting). Claude Code reads
this variable (its [errors page](https://code.claude.com/docs/en/errors#remote-control-requires-the-anthropic-api)
says it then "sends its requests through a local socket"), but the environment variable reference
doesn't list it yet, so the POC confirms it; the fallback is the loopback relay with
`ANTHROPIC_BASE_URL=http://127.0.0.2`, as Anthropic's guide shows. The proxy:

- accepts only `POST /v1/messages` (and token counting), so no Files API or other endpoint;
- removes whatever credential the agent sends and adds ours, so the agent can't use another
  account to send data out;
- rejects requests that enable server-side tools (web search, web fetch, code execution, MCP
  connectors), because those make Anthropic's cloud fetch from the internet, outside the boundary;
- can pin the allowed models, cap tokens and log every request.

The agent also gets `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1` and `DISABLE_AUTOUPDATER=1`, as
Anthropic's dev container sets: no update checks or telemetry, which would fail anyway. Candidates
for the proxy program are the ones Anthropic lists (Envoy with its `credential_injector` filter,
LiteLLM) or a small Go proxy in loom; the POC picks one.

Other services follow Anthropic's **custom tools** pattern: one more proxy (or an MCP server
whose authenticated requests happen outside), one more socket, its own allow-list, added only to
the steps whose definition names it. A read-only GitHub API for one repository is an example.

## Why the isolation can be complete

The boundary has exactly these ways in and out, and each is ours:

| Channel | Direction | Controlled by |
|---|---|---|
| The workspace | in | prepare: only the read paths, no secret-bearing files |
| The workspace | out | the mounts (write paths only), then finalize's path check and review of the PR |
| Each proxy socket | both | the proxy's allow-list; the model proxy's request checks |
| Exit code and logs | out | the sandbox job; for private repositories the transcript goes to an artifact, not the public log |

There is no network interface besides loopback, no credential and no token inside, and nothing
the agent writes is run by a trusted job. Leaving through any other channel means breaking a
boundary we rely on.

**Trust assumptions,** stated so they can be reviewed:

1. **gVisor** holds as a boundary between the agent and the VM.
2. **The GitHub-hosted VM** is fresh per job and isolated from other jobs; artifacts are passed
   intact.
3. **GitHub** enforces `permissions: {}` and keeps secrets out of jobs that don't name them.
4. **Anthropic** receives what the agent reads, by design ("isolation does not change what is
   sent to the model"). It is trusted with the code, and with server-side tools off it fetches
   nothing on the agent's behalf.
5. **Our trusted code** (setup steps pinned by SHA, the proxies, finalize) does what it says. This
   is the code to review closely.

What remains: the agent can still put data into the PR or into its messages to the model. The
first is reviewed before merge; the second goes to a party already trusted with it.

## Where we follow Anthropic's guidance and where we differ

| Topic | Anthropic's guidance | This design | Why |
|---|---|---|---|
| Approach | Custom container, or a VM, for unattended runs | Custom container under gVisor, on a throwaway VM | gVisor rated "excellent (with correct setup)"; the VM adds a second boundary for free |
| Container flags | Hardened `docker run` | The same flags | |
| Network | `--network none` plus a Unix socket to a proxy outside | The same | |
| Egress firewall inside the container | Reference dev container's `init-firewall.sh`, with `NET_ADMIN` and `NET_RAW` | Not used | It needs capabilities inside the boundary; with no network at all there is nothing to filter. The guide says the firewall is optional when other network controls exist |
| Credentials | Proxy pattern, credential injected outside | The same, plus request checks (endpoints, server-side tools) | Closes the allowed host as an exfiltration path |
| Code mount | Read-only, writable locations via `tmpfs` or a volume | Read-only workspace, write paths mounted read-write over it | The agent sees exactly where it may write |
| Secret-bearing files | Exclude `.env`, keys and the like before mounting | prepare copies only the read paths and leaves those out | |
| Inner Bash sandbox (bubblewrap) | Optional extra layer inside a container (`enableWeakerNestedSandbox`) | Left out on purpose | The whole container is the untrusted zone: no credential, no route out, nothing outside the workspace's write paths to protect. bubblewrap would only separate the Claude client from its own commands, which have the same trust; it would also need user namespaces inside gVisor. Anthropic itself calls the Bash sandbox "not a security boundary" on its own |
| sandbox-runtime | Lightweight option, beta | Not used as the boundary | Shares the host kernel; gVisor is stronger. Its always-denied paths inform finalize's check |
| Output | Review changes before persisting (overlay) | Finalize diffs, checks paths, never runs the output | Same idea, done in a separate trusted job |
| Cloud | Private subnet, firewall to the proxy only | Later: Cloud Run jobs with Direct VPC egress and a firewall allowing only the proxy or model API | Containers in one Cloud Run instance share a network, so the socket design needs a check there first |

## Open points for the POC

- `runsc` with host socket access on a hosted runner, or the internal-network fallback.
- Whether the model proxy can carry the subscription's OAuth credential or needs a Console API key
  (ADR 0003 keeps that swap in one place).
- `ANTHROPIC_UNIX_SOCKET` with a proxy, or the loopback relay.
- Which proxy program to use.
