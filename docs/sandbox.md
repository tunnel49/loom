# Sandbox isolation for agent steps

Design for running one agent step in isolation ([#206](https://github.com/tunnel49/loom/issues/206),
theme [#204](https://github.com/tunnel49/loom/issues/204)). Terms as in [glossary.md](glossary.md).
Status: proposal for the POC; nothing here is built yet.

The design follows Anthropic's guidance for running Claude Code unattended:
[Choose a sandbox environment](https://code.claude.com/docs/en/sandbox-environments) (a custom
container) and [Securely deploying AI agents](https://code.claude.com/docs/en/agent-sdk/secure-deployment)
(hardened container, gVisor, the proxy pattern, the Unix socket architecture). Where it differs,
[a later section](#where-we-follow-anthropics-guidance-and-where-we-differ) says how and why.

## Goal

An agent step can read only what its sandbox definition hands it, write only the paths it may
write, and talk to nothing but the proxies it is given. It cannot reach GitHub, the runner, the
internet or a credential. Within the trust assumptions below, every way in and out of the
**security boundary** is one we built and check, so the isolation is complete rather than best
effort.

## Complete isolation by default, named openings per Activity

Complete isolation is the baseline every Activity starts from: an empty network (no proxy at all),
a workspace the agent can read but not change, no credential, the default limits. A non-agent
Activity (a referee check, a test run) stays exactly that. An agent Activity's baseline adds one
thing, the `model` proxy, because Claude Code must reach the model; with
`CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1` the model calls are its only traffic. Each Activity's
sandbox definition then adds only the openings it needs, each one named:

| Opening | Example |
|---|---|
| A proxy, by name, with its own allow-list | a package mirror; a read-only GitHub API for one repository |
| Read paths | `openspec/`, `tests/` for a test-writing step |
| Write paths: writable or add-only folders (see [File permissions](#file-permissions-three-levels)) | `tests/behaviour/` writable for that same step; the repository root add-only for a step that adds a package |
| Limits | a longer timeout or more memory for a heavy build |

There is no general loosening: no "network on", no writable repository root (it can only be add-only), no extra capabilities, no
credential inside the container. An Activity that needs something new gets a new named proxy,
reviewed like any other trusted code. Finalize checks the returned workspace against the same
definition, so what a step may write is stated once.

Some paths can never be opened for writing, whatever a definition says (deny wins):
`.github/` (workflows, composite actions, `CODEOWNERS`, Dependabot), `.claude/`, `.mcp.json`,
`.gitattributes`, `.gitmodules`, `.devcontainer/`. Files that run at build or test time
(`Makefile`, `package.json`, `.npmrc`, `pyproject.toml`, `conftest.py`, `go.mod`, `site/`, `CLAUDE.md`)
are writable only through an opening named for that file, reviewed like a proxy.

Write paths follow the three permission levels in
[File permissions](#file-permissions-three-levels): a folder holding a protected path or an
unnamed build-time file can't be made writable, and the deny-wins list is checked again by
finalize whatever the folder's level.

Paths in a definition are clean relative paths: no leading `/`, no `..`, no empty segment, no `:`
or `,`. Each is resolved on the host and must stay under the workspace, with no symlink in any
component. A definition that breaks this is rejected before any job runs, and each rejected form
has a unit test.

## Three jobs, three VMs

A step runs as three GitHub Actions jobs. Each gets a fresh GitHub-hosted VM, and only workflow
artifacts pass between them.

| Job | Trusted? | Holds | Does |
|---|---|---|---|
| prepare | yes | `contents: read`, checkout with `persist-credentials: false` | Checks out the commit, builds the workspace from the definition's read paths (no `.git`, no history, no remote, no secret-bearing files, no symlinks or special files), packs it and records its tree hash as a job output |
| sandbox | the job yes, the agent no | `permissions: {}`; the model credential, given to the model proxy only | Unpacks the workspace, sets each folder's permission level, starts the proxies and the agent's container, records the workspace as handed in, and when the container has stopped hands back only a patch (`git diff --binary`) |
| finalize | yes | the token to push and open the PR (no `workflows` permission); the Temporal key | Checks out the same commit itself (never trusting the sandbox job for "what went in"), applies the patch with checks, rejects any change outside the write paths, commits, pushes, opens the PR, completes the Activity |

Finalize treats the patch as data. It never runs anything from it: no build, no hooks, no
scripts. It checks paths, applies and pushes. The agent's code is never made "safe" here; it is
reviewed on the PR like any other change. What this design keeps safe is our own tooling: no
trusted step may follow, run or copy anything the agent made.

**What crosses between jobs: a patch, not the workspace.** Before the agent starts, the sandbox
job records the workspace as handed in, in a git directory kept outside the workspace (the agent
never sees it): a fresh `git init` with an empty config and no hooks. When the container has
stopped, the job stages the workspace against that record and uploads only
`git diff --cached --binary --no-ext-diff --no-textconv`. git records a symlink as a link, its
target as text, and never follows it, so a link such as `notes.txt -> /proxy/env` reaches finalize
as one obvious line in the patch, never as the contents of what it points to. The workspace itself
is never uploaded or walked by a tool that follows links (such as `actions/upload-artifact` on the
workspace).

Finalize reads the patch's headers before applying anything (`git apply --numstat --summary`)
and rejects: a path not inside a writable folder or new under an add-only one, a path on the deny-wins list, `..` or an absolute path, a
symlink (mode `120000`) or a submodule (`160000`), and any mode change (an `old mode`/`new mode`
pair, or a new file created executable) unless the definition names that path as executable.
Finalize applies the patch to its own checkout, so the files pushed get their modes from git
(`100644` or `100755`), never from the sandbox. Then `git apply --check` against its own checkout of the commit, then `git apply`. The
patch artifact is kept for one day and deleted after finalize.

**What crosses as text.** The sandbox job sets no output derived from the agent. Anything finalize
uses from the run (a summary, a status) comes through `env:` with a fixed schema, never through
`${{ }}` in a `run:` line.

## Inside the sandbox job

The job's own steps run as the runner user, which has passwordless sudo. They are our code,
pinned by commit SHA, and they finish setting up before the agent starts: install gVisor
(`runsc`, from a pinned release checked against its published SHA-512), start each proxy under its
own user, start the agent's container, and then remove the runner user's sudo, so that even an
escape from gVisor lands as an unprivileged user. No job in a run that contains a sandbox job
restores or saves an Actions cache: every job gets `ACTIONS_RUNTIME_TOKEN` whatever its
`permissions:`, and a cache written there could be restored by trusted jobs.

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
  --mount type=bind,src="$WORKSPACE",dst=/workspace \
  --mount type=bind,src="$PROXY_DIR/model.sock",dst=/run/proxy/model.sock \
  --mount type=bind,src="$HOSTS_FILE",dst=/etc/hosts,readonly \
  agent-image@sha256:…
```

- **Runtime:** gVisor. The agent's system calls go to gVisor's own kernel, not the VM's.
- **User:** uid 1000 (the agent user); no capabilities, no sudo in the
  image, no Docker socket.
- **Image:** pulled by digest. It is built only by a workflow on `main` that no agent branch can
  change, from a lockfile (`npm ci --ignore-scripts`), with build provenance that the sandbox job
  verifies before `docker run`.
- **Limits:** CPU, memory and process count on the container; a wall-clock timeout on the job;
  `--max-turns` on the agent.
- **Permission mode:** `--dangerously-skip-permissions`, which Anthropic allows inside a container
  or VM as a non-root user: the boundary, not prompts, keeps the agent in.
- **Environment:** no secrets. The model credential stays with the model proxy.

### File permissions: three levels

The agent sees with `ls -l` exactly where it may write, and anywhere else a write fails at once
with `Permission denied`. This uses only ordinary Unix ownership and the sticky bit (the same
setting `/tmp` has). Nothing else: no ACLs, no extra mounts, no per-file exceptions.

**The three levels.** Every folder in the workspace has exactly one:

| Level | How it is set | The agent can | The agent can't |
|---|---|---|---|
| **Read-only** (the default) | owned by root, files `644`, folders `755` | read everything | change, add, delete or rename anything |
| **Add-only** | owned by root, mode `1777` (sticky) | create new files and folders; whatever it creates is its own, so it can change, `chmod` or delete it | change, delete or rename anything that was already there |
| **Writable** | `chown`ed to the agent user, the folder and everything in it | anything: edit, add, delete, rename, `chmod` | nothing outside the folder |

**The rules.**

1. Everything is read-only unless the definition names it.
2. A writable folder is writable all the way down. There are no read-only exceptions inside it,
   so a folder holding a protected path or an unnamed build-time file can't be made writable;
   such a definition is rejected before any job runs.
3. Add-only applies to one folder, not to what is in it. Its existing subfolders keep their own
   level (read-only unless the definition names them).
4. File modes stay as the commit has them. Only ownership, and the sticky bit on add-only folders,
   are changed.

A trusted step of the sandbox job sets the levels just before the container starts, because
ownership doesn't survive the hand-over between VMs. It uses `chown -h` and `find -P`, so it never
follows a symlink, and only after each path has been checked to stay inside the workspace.

**Example.** A step that adds a new package and its tests, with this in its definition:

```yaml
writes:
  add-only: ["."]          # the repository root
  writable: ["internal/"]
```

The agent sees:

```text
drwxrwxrwt  root   .            add-only
drwxr-xr-x  root   .github/     read-only
-rw-r--r--  root   README.md    read-only
drwxr-xr-x  root   cmd/         read-only
drwxr-xr-x  agent  internal/    writable
```

| The agent tries to | Result |
|---|---|
| create `newpkg/` at the root and write files in it | allowed (it owns `newpkg/`) |
| edit, `chmod` or delete `newpkg/a.go` | allowed (its own file) |
| edit, delete or rename `README.md` | `Permission denied` |
| write a file inside `cmd/` | `Permission denied` |
| change anything inside `internal/` | allowed |
| `chmod` the root | `Permission denied` |

Every row was checked under gVisor `release-20261207.4` as a non-root user with no capabilities.

**What finalize checks anyway.** The permissions decide what the agent can do while it runs;
finalize checks the result again from the patch, using the same definition:

- every changed path is inside a writable folder, or is new under an add-only folder;
- nothing on the deny-wins list is added or changed, even a new file such as `.mcp.json` at an
  add-only root;
- no symlink or submodule, and no change to a file's executable bit unless the definition allows it.

**Nothing of this reaches the repository.** git stores a file's content, its type and one
permission bit, whether it is executable (`100644` or `100755`). Owner, group, the sticky bit and
the other mode bits are never stored, and finalize applies the patch to its own checkout, so the
pushed files get their modes from git, not from the sandbox.

`/tmp` and the agent's home folder are `tmpfs` for the CLI's own state; they are thrown away and
never handed back.

**Why not POSIX ACLs (`setfacl`).** We tested gVisor `release-20261207.4` with a bind-mounted
directory: inside the sandbox `getfacl` shows no named entries, and a file the agent's user had
`rw` on through a named ACL entry refused an append. gVisor checks ownership and mode bits, not
ACLs. Ownership and the sticky bit give the result needed under gVisor. ACLs would work under
Docker's default runtime (`runc`), at the cost of sharing the VM's kernel with the agent.

### Network: only proxies, only on localhost

This is Anthropic's **Unix socket architecture**. The agent's container has `--network none`: a
loopback interface and nothing else, so a DNS lookup or a connection to any other host fails.

Each proxy runs **outside** the container, in the sandbox job, under its own user, and listens on a
Unix socket. Each socket file is mounted into the container on its own (never a directory), and the
sandbox job checks before `docker run` that exactly the expected sockets are mounted. Claude Code
sends its model requests straight to the model proxy's socket (`ANTHROPIC_UNIX_SOCKET`, see below).
For a tool that only takes a URL, a small relay inside the container listens on IPv4 loopback and
passes each connection to its socket: one address per proxy from `127.0.0.0/8` (`127.0.0.2`,
`127.0.0.3`, ...), each on its service's usual port. (IPv6 loopback is the single address `::1`.)
The agent sees only loopback addresses; each one leads to exactly one proxy, which decides what
goes further.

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
`--host-uds=open` (never `create` or `all`). That lets the sandbox connect to any socket it can see
through a mount, which is why only the named socket files are mounted. If host sockets can't be
used, the fallback is a Docker `internal` network holding only the agent and the proxies, with DNS
turned off and each proxy bound to that network only, never `0.0.0.0`.

### The model proxy

Anthropic's **proxy pattern**: the credential lives outside the boundary and the proxy injects it.
Claude Code is pointed at its socket with `ANTHROPIC_UNIX_SOCKET=/run/proxy/model.sock`, so the
proxy sees each request in plain text (no TLS tunnel, so no domain fronting). Claude Code reads
this variable (its [errors page](https://code.claude.com/docs/en/errors#remote-control-requires-the-anthropic-api)
says it then "sends its requests through a local socket"), but the environment variable reference
doesn't list it yet, so the POC confirms it; the fallback is the loopback relay with
`ANTHROPIC_BASE_URL=http://127.0.0.2`, as Anthropic's guide shows.

**Standard parts first.** Following Anthropic's secure deployment guide, the proxy is
[Envoy](https://www.envoyproxy.io/) with its
[`credential_injector`](https://envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/credential_injector_filter)
filter, not a program of ours. The credential is the subscription's OAuth token
(`CLAUDE_CODE_OAUTH_TOKEN`, ADR 0003), which Envoy reads from a file only it can read and sends
as `Authorization: Bearer …`. Inside the image, a root-owned managed settings file
(`/etc/claude-code/managed-settings.json`) denies `WebSearch` and `WebFetch`, so the CLI never
asks for them.

**What still needs a check of ours.** Some request fields make Anthropic's servers reach out on
the agent's behalf, and with a subscription token there is no Console switch to turn them off
(that switch exists only for API keys). The managed settings stop the CLI from using them, but
not a raw request to the socket. So Envoy also rejects, with a short Lua filter, a request that:

1. **defines a server tool.** Tools may only be client tools (a name, a description and an input
   schema, run by the CLI inside the sandbox). Web search, web fetch, code execution and any
   future server tool all have a `type`, so this one rule covers them.
2. **has `mcp_servers`,** which makes Anthropic connect to the named servers.
3. **has a content `source` of type `url`,** which makes Anthropic fetch that URL.

Two plain limits sit around those rules: only `POST /v1/messages` and
`POST /v1/messages/count_tokens` are forwarded, and an `anthropic-beta` header must be one the
pinned CLI sends (the OAuth one among them), since a beta feature could add a new way out.

Envoy also drops any `authorization`, `x-api-key` or cookie header the agent sends, before adding
the token. Each rule gets a test that sends the rejected form through the real Envoy and checks the
refusal; a CLI upgrade that sends something new fails loudly rather than passing unchecked.

**Usage.** The subscription has no spend cap to set; its own usage limits apply. Per run, the
agent's `--max-turns` and the job's timeout bound it, and Envoy logs every request (method, path,
model, size, status) to an artifact, not to the job log.

The agent also gets `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1` and `DISABLE_AUTOUPDATER=1`, as
Anthropic's dev container sets.

Other services follow Anthropic's **custom tools** pattern: one more proxy (or an MCP server
whose authenticated requests happen outside), one more socket, its own allow-list, added only to
the steps whose definition names it. A read-only GitHub API for one repository is an example.

### Logs

The agent's transcript and the proxy's request log go to artifacts (kept one day), not to the job
log: logs of a public repository are public, and anything the agent prints there would be too.
What does reach the job log is wrapped in `::stop-commands::<random>`, so the agent can't issue
workflow commands such as `::add-mask::` or spoofed `::error` annotations.

## Why the isolation can be complete

The boundary has exactly these ways in and out, and each is ours:

| Channel | Direction | Controlled by |
|---|---|---|
| The workspace | in | prepare: only the read paths, regular files only, no secret-bearing files |
| The write paths | out | permissions inside; handed back as a patch (links stay links); finalize's header checks and path check |
| Each proxy socket | both | the proxy's allow-list |
| Exit code and logs | out | the sandbox job; transcript to an artifact, the rest wrapped |

There is no network interface besides loopback, no credential and no token inside, and finalize
never runs what the agent wrote.

**Trust assumptions,** stated so they can be reviewed:

1. **gVisor** holds as a boundary between the agent and the VM. If it doesn't, the agent lands on
   a VM where the runner user has lost sudo, the proxies run under other users, and no trusted job
   restores a cache from this run.
2. **The GitHub-hosted VM** is fresh per job and isolated from other jobs; artifacts are passed
   intact.
3. **GitHub** enforces `permissions: {}` and keeps secrets out of jobs that don't name them.
4. **Anthropic** receives what the agent reads, by design ("isolation does not change what is
   sent to the model"). It is trusted with the code, and with the request allow-list it fetches
   nothing on the agent's behalf.
5. **Our trusted code** (setup steps pinned by SHA, the proxies, the patch step,
   finalize) does what it says. This is the code to review closest: the model proxy's rejection rules, the
   patch step and finalize's patch checks, the path validation, and finalize's path check each get a test per
   rejected form.
6. **Every job holds Actions runtime tokens**, whatever its `permissions:`. Hence no cache use in
   runs with a sandbox job, and finalize takes "what went in" from the commit, not an artifact.
7. **The boundary ends at the push.** Pushing publishes the branch, and opening the PR runs the
   repository's workflows on it. From there the repository's own workflows and agents must treat
   the branch as untrusted (next section).

What remains: whatever is in the diff is published when it is pushed, and the agent's messages go
to the model. Finalize writes the PR body from a fixed template, with the agent's text in a fenced
block; for a step that read anything non-public, it refuses new external links and images in the
diff before pushing, since GitHub's image proxy would fetch them when someone views the PR.

## After the push: the rest of the factory

The sandbox ends at the push, so the jobs that run on the agent's branch afterwards need the same
care:

- **ci** on agent branches runs with `contents: read`, no secrets and no cache save, so test code
  the agent wrote runs with nothing to steal.
- **Repository default** workflow permissions are read-only.
- **Finalize's push token** has no `workflows` permission, so `.github/workflows/` can't be pushed
  even if every other check slipped.
- **Secrets** (the model credential, the Temporal key) live in environments restricted to `main`.
- **The fix and chat agents** read CI logs and PR text that an agent may have written. They run
  through the same sandbox before they read agent output, instead of with a write token today.
- **Prompt sources:** the agent's task comes from the operator's issue body and operators'
  comments only, never from anyone's comment on a public repository.

## Where we follow Anthropic's guidance and where we differ

| Topic | Anthropic's guidance | This design | Why |
|---|---|---|---|
| Approach | Custom container, or a VM, for unattended runs | Custom container under gVisor, on a throwaway VM | gVisor rated "excellent (with correct setup)"; the VM adds a second boundary for free |
| Container flags | Hardened `docker run` | The same flags | |
| Network | `--network none` plus a Unix socket to a proxy outside | The same | |
| Egress firewall inside the container | Reference dev container's `init-firewall.sh`, with `NET_ADMIN` and `NET_RAW` | Not used | It needs capabilities inside the boundary; with no network at all there is nothing to filter. The guide says the firewall is optional when other network controls exist |
| Credentials | Proxy pattern, credential injected outside | The same, with Envoy's `credential_injector` and the subscription token; a few rules reject requests that make Anthropic fetch or connect | Closes the allowed host as an exfiltration path, where no Console switch applies |
| Code mount | Read-only, writable locations via `tmpfs` or a volume | One workspace mount; ownership and the sticky bit decide what is writable | The agent sees exactly where it may write, with no per-path mounts |
| Secret-bearing files | Exclude `.env`, keys and the like before mounting | prepare copies only the read paths and leaves those out | |
| Inner Bash sandbox (bubblewrap) | Optional extra layer inside a container (`enableWeakerNestedSandbox`) | Left out on purpose | The whole container is the untrusted zone: no credential, no route out, nothing outside the write paths to protect. bubblewrap would only separate the Claude client from its own commands, which have the same trust; it would also need user namespaces inside gVisor. Anthropic itself calls the Bash sandbox "not a security boundary" on its own |
| sandbox-runtime | Lightweight option, beta | Not used as the boundary | Shares the host kernel; gVisor is stronger. Its always-denied paths inform the deny-wins list |
| Output | Review changes before persisting (overlay) | The sandbox job hands back a patch; finalize checks and applies it, never runs the output | Same idea, done in a separate trusted job |
| Cloud | Private subnet, firewall to the proxy only | Later: Cloud Run jobs with Direct VPC egress and a firewall allowing only the proxy or model API | Containers in one Cloud Run instance share a network, so the socket design needs a check there first |

## Open points for the POC

- `runsc --host-uds=open` on a hosted runner, or the internal-network fallback.
- `ANTHROPIC_UNIX_SOCKET` with the proxy, or the loopback relay.
- Envoy with the subscription's OAuth token: the beta headers the pinned CLI sends, and that
  the rejected forms in the model proxy's table are refused end to end.
- Removing the runner user's sudo after setup, and whether any later step of the sandbox job
  still needs it.
- Whether `.github/` needs to stay on the deny-wins list, if the factory's repositories don't
  need workflows of their own. Until decided it stays, and finalize rejects changes to it.
