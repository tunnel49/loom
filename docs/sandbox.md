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
an empty workspace, no credential, the default limits. A non-agent
Activity (a referee check, a test run) stays exactly that. An agent Activity's baseline adds one
thing, the `model` proxy, because Claude Code must reach the model; with
`CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1` the model calls are its only traffic. Each Activity's
sandbox definition then adds only the openings it needs, each one named:

| Opening | Example |
|---|---|
| A proxy, by name, with its own allow-list | a package mirror; a read-only GitHub API for one repository |
| Read paths | `openspec/`, `tests/` for a test-writing step |
| Write paths: writable or add-only folders (see [File permissions](#file-permissions-what-the-agent-gets)) | `tests/behaviour/` writable for that same step; the repository root add-only, only for a step whose definition says so |
| Limits | a longer timeout or more memory for a heavy build |

There is no general loosening: no "network on", no writable repository root (it can only be add-only, for new folders), no extra capabilities, no
credential inside the container. An Activity that needs something new gets a new named proxy,
reviewed like any other trusted code. Finalize checks the returned workspace against the same
definition, so what a step may write is stated once.

**Protected names.** Some names steer tools, editors or reviewers rather than being code, so the
agent may not create or change them unless the definition names that exact path, reviewed like a
proxy. They are matched at any depth, not only at the root, after case-folding and Unicode
normalisation (`.Claude/` and `claude.md` match too), and any name git's `core.protectHFS` or
`core.protectNTFS` would refuse is rejected outright:

- **Any name starting with a dot**: `.github/`, `.claude/`, `.mcp.json`, `.gitattributes`,
  `.gitmodules`, `.git`, `.devcontainer/`, `.vscode/`, `.envrc`, `.npmrc`, `.husky/`,
  `.pre-commit-config.yaml` and every other. One rule instead of a list that can miss one.
- **Build, test and tool configuration**: `CLAUDE.md`, `Makefile`, `package.json`, `go.mod`,
  `go.work`, `pyproject.toml`, `conftest.py`, `pytest.ini`, `tox.ini`, `sitecustomize.py`,
  `CODEOWNERS`, `renovate.json`, `catalog-info.yaml`, `site/`. This list grows when a new tool
  joins a repository.

`.git`, in any case, is never allowed, even when named.

Write paths follow the three permission levels in
[File permissions](#file-permissions-what-the-agent-gets): a folder holding a protected name can't be
made writable unless the definition names that path, and finalize checks protected names again
whatever the folder's level.

Patterns in a definition are relative: no leading `/`, no `..`, no empty segment, no `:` or `,`. Each is resolved on the host and must stay under the workspace, with no symlink in any
component. A definition that breaks this is rejected before any job runs, and each rejected form
has a unit test.

## Three jobs, three VMs

A step runs as three GitHub Actions jobs. Each gets a fresh GitHub-hosted VM, and only workflow
artifacts pass between them.

| Job | Trusted? | Holds | Does |
|---|---|---|---|
| prepare | yes | `contents: read`, checkout with `persist-credentials: false` | Checks out the commit, builds the workspace from the definition's read paths (no `.git`, no history, no remote, no secret-bearing files, no symlinks or special files), packs it and records its tree hash as a job output |
| sandbox | the job yes, the agent no | `permissions: id-token: write` only, for the encrypt-only KMS identity; the model credential, given to the model proxy only | Unpacks the workspace onto a fixed-size file system, sets each folder's permission level, records the workspace as handed in, starts the proxies and the agent's container, and when it has stopped makes the patch in a second throwaway container and hands back only that |
| finalize | yes | the token to push and open the PR (no `workflows` permission); the decrypt-only KMS identity; the Temporal key | Checks out the same commit itself (never trusting the sandbox job for "what went in"), applies the patch, checks the result against the definition, commits, pushes, opens the PR, completes the Activity |

Finalize treats the patch as data. It never runs anything from it: no build, no hooks, no
scripts. It checks paths, applies and pushes. The agent's code is never made "safe" here; it is
reviewed on the PR like any other change. What this design keeps safe is our own tooling: no
trusted step may follow, run or copy anything the agent made.

**What crosses between jobs: a patch, not the workspace.** No trusted step on the VM runs git on
the agent's files. Both git steps run in their own throwaway gVisor container, with no network,
the workspace mounted read-only, and git started with nothing of the agent's to read: an explicit
`GIT_DIR` outside the workspace and `GIT_WORK_TREE`, `GIT_CEILING_DIRECTORIES`,
`GIT_CONFIG_NOSYSTEM=1`, `GIT_CONFIG_GLOBAL=/dev/null`, an empty `HOME`, `core.hooksPath=/dev/null`
and `core.fsmonitor=false` (so no Git LFS filter or other configured command runs).

1. **Record**, before the agent starts: `git add -A` of the workspace as handed in.
2. **Diff**, after the agent's container has stopped: first reject any entry named `.git`
   (case-folded); then `git add -A` and
   `git diff --cached --binary --no-renames --no-ext-diff --no-textconv`. This container runs as
   root inside gVisor with only `CAP_DAC_READ_SEARCH`, so a file the agent made unreadable
   (`chmod 000`) is still read, not a failed step.

The container's only output is the patch file, which is encrypted before upload (below). git records a symlink as a link, its target as
text, and never follows it, so a link such as `notes.txt -> /proxy/env` reaches finalize as one
visible line, never as the contents of what it points to. The workspace itself is never uploaded
or walked by a tool that follows links.

**Finalize decides on the result, not on the patch text.** It applies the patch to its own
checkout of the commit (`git apply --index`, with git at a pinned version), then lists what
changed with `git diff --cached --name-status -z --no-renames HEAD` and each entry's mode with
`git ls-files -s -z`, and checks that list against the definition:

- every changed path matches the definition's write patterns (inside a writable folder, a file a
  pattern names, or new inside a folder the agent added to an add-only folder);
- no protected name (see above) is added or changed unless the definition names that path;
- no symlink (`120000`) or submodule (`160000`), and no change to a file's executable bit unless
  the definition names that path.

Reading the result instead of the patch's own headers means quoting, renames or a crafted patch
can't make a path look like another. The pushed files get their modes from git (`100644` or
`100755`), never from the sandbox. Anything that fails a check stops the step before the push.

**The patch is encrypted.** In a public repository anyone signed in to GitHub can download a run's
artifacts while they exist, and the patch is uploaded before finalize has checked it. So the patch
is encrypted before upload with a symmetric Cloud KMS key declared in Tackler, reached through
Workload Identity Federation (no key in GitHub): the sandbox job's identity may only encrypt with
it (`cloudkms.cryptoKeyEncrypter`), finalize's may only decrypt (`cloudkms.cryptoKeyDecrypter`),
each limited to this repository and job. Because KMS encrypts at most 64 KiB directly, it is
envelope encryption: a trusted step of the sandbox job, after the diff container has stopped,
encrypts the patch with a fresh local data key and has KMS wrap that key; finalize has KMS unwrap
it. A test in the POC checks that the uploaded artifact is not plaintext. Nothing the agent wrote
is then readable outside finalize until finalize has checked it and pushed it. prepare's workspace holds
only what the commit already has, so it is as public as the repository. The transcript and the
request log are traces (loom#209) and stay plain for a step that reads only public content; a step
with a proxy to anything non-public encrypts them too.

**What crosses as text.** The sandbox job sets no output derived from the agent. Anything finalize
uses from the run (a summary, a status) comes through `env:` with a fixed schema, never through
`${{ }}` in a `run:` line.

## Inside the sandbox job

The job's own steps run as the runner user, which has passwordless sudo. They are our code,
pinned by commit SHA, and they finish setting up before the agent starts: install gVisor
(`runsc`, from a pinned release checked against its published SHA-512), start each proxy under its
own user, then start the agent's container. No job in a run that contains a sandbox job restores
or saves an Actions cache, and no workflow that holds a secret restores one at all: every job gets
`ACTIONS_RUNTIME_TOKEN` whatever its `permissions:`, so an agent that escaped gVisor could save
a cache entry that a later trusted run restores.

**If gVisor is escaped,** the agent is root on the VM: `runsc` is started by Docker as root, and
the runner user is in the `docker` group anyway, so removing its sudo would not change that. Root
can read the model token Envoy holds. The subscription token lives about a year, so an escape
means that token is compromised and must be revoked. That is the cost of trust assumption 1 for
the POC; the later fix is to keep the token off the VM (see the open points).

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
  --user 64000:64000 \
  --mount type=bind,src="$WORKSPACE",dst=/workspace \
  --mount type=bind,src="$PROXY_DIR/model.sock",dst=/run/proxy/model.sock \
  --mount type=bind,src="$HOSTS_FILE",dst=/etc/hosts,readonly \
  agent-image@sha256:…
```

- **Runtime:** gVisor. The agent's system calls go to gVisor's own kernel, not the VM's.
- **User:** uid 64000 (the agent user), a uid no account on the VM has, so files it leaves map to
  nobody; no capabilities, no sudo in the
  image, no Docker socket.
- **Image:** pulled by digest. It is built only by a workflow on `main` that no agent branch can
  change, from a lockfile (`npm ci --ignore-scripts`), with build provenance that the sandbox job
  verifies before `docker run`.
- **Limits:** CPU, memory and process count on the container; the workspace on a file system of
  fixed size (a loop-mounted image), so the agent can't fill the VM's disk; a wall-clock timeout on the job;
  `--max-turns` on the agent.
- **Permission mode:** `--dangerously-skip-permissions`, which Anthropic allows inside a container
  or VM as a non-root user: the boundary, not prompts, keeps the agent in.
- **Environment:** no secrets. The model credential stays with the model proxy.

### File permissions: what the agent gets

**In short:**

- **By default the agent gets nothing.** prepare copies into the workspace only the paths the
  definition lists. Anything not listed isn't there at all, so it can't be read.
- **Listed read paths** are there, read-only, and only as deep as the pattern says.
- **Listed write paths** are there (or created empty), and writable all the way down.
- **Add-only** is used only where a definition asks for it on a folder, the repository root for
  example: the agent may add new folders there, and nothing else.

**Entries are gitignore-style globs,** as in `.gitignore` and `CODEOWNERS`: `*` matches within one
folder, `**` crosses folders, plus `?` and `[...]`. prepare matches them with git itself
(`git ls-files -- ':(glob)<pattern>'`), so there is no matcher of ours. That is also how a
definition says how deep a read goes:

| Read entry | What the agent gets |
|---|---|
| `README.md` | that one file |
| `internal/*` | the files directly in `internal/`, not its subfolders |
| `internal/**` | `internal/` and everything under it |
| `**/*.go` | every Go file, wherever it is |

If a step's access can't be said in these patterns, that is a sign the repository's layout needs
fixing, not a reason to extend the pattern language.

prepare expands the patterns before the run and lists the result in the job log; a pattern that
matches nothing stops the step. A write entry that matches a file makes that file writable; one
that matches a folder makes the folder writable all the way down.

**Name filters.** Write patterns may filter by name: `**/*_test.go` lets a step write only Go
tests, `**/*.go` with `!**/*_test.go` only code that isn't a test. Unix permissions can't limit
which names are created in a folder (neither can ACLs or SELinux), so this is enforced in three
places:

- **Ownership** makes writable only the existing files that match; others stay read-only.
- **Finalize** rejects any changed path that doesn't match the patterns. This is the check that
  counts.
- **A `PreToolUse` hook** in the root-owned managed settings refuses an Edit or Write to a path
  that doesn't match, so the agent learns at once instead of at finalize. It is a convenience,
  not a guard: a file made through Bash passes it, and finalize still refuses it.

This uses only ordinary Unix ownership and the sticky bit (the setting `/tmp` has): no ACLs, no
extra mounts, no per-file exceptions. The agent sees with `ls -l` where it may write, and anywhere
else a write fails at once with `Permission denied`.

| What the definition lists | How it is set | The agent can | The agent can't |
|---|---|---|---|
| a read path | owned by root, files `644`, folders `755` | read it | change, add, delete or rename anything in it |
| a write path | `chown`ed to the agent user, the folder and everything in it | anything inside it: edit, add, delete, rename, `chmod` | write outside it |
| an add-only folder | owned by root, mode `1777` (sticky) | create new folders, which are then its own | change, delete or rename what was there; add a file directly in the folder (finalize refuses it) |

Two more rules:

- A write path is writable all the way down, so it can't hold a protected name unless the
  definition names that path; such a definition is rejected before any job runs.
- File modes stay as the commit has them; only ownership and the sticky bit are set.

A trusted step of the sandbox job sets this up just before the container starts, because
ownership doesn't survive the hand-over between VMs. It uses `chown -h` and `find -P`, so it never
follows a symlink, and only after each path has been checked to stay inside the workspace.

**Example.** A step that adds a new package, with this in its definition:

```yaml
reads: [".github/**", "README.md", "cmd/**", "internal/**"]
writes: ["internal/"]
add-only: ["."]            # the repository root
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
| create `go.work` or `.envrc` at the root | allowed by the permissions, refused by finalize |
| edit, `chmod` or delete `newpkg/a.go` | allowed (its own file) |
| edit, delete or rename `README.md` | `Permission denied` |
| write a file inside `cmd/` | `Permission denied` |
| change anything inside `internal/` | allowed |
| `chmod` the root | `Permission denied` |
| rename `internal/` (it owns that entry) | allowed by the permissions, refused by finalize |

The permission rows were checked under gVisor `release-20261207.4` as a non-root user with no capabilities.

**What finalize checks anyway.** The permissions decide what the agent can do while it runs;
finalize checks the result again (see [what crosses between jobs](#three-jobs-three-vms)),
using the same definition, and that check is the one that counts.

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
(that switch exists only for API keys). The managed settings stop the CLI from using them, but not
a raw request to the socket. Three things must never get through:

1. **a server tool.** Only client tools (a name, a description and an input schema, run by the
   CLI inside the sandbox). Web search, web fetch, code execution and any future server tool all
   have a `type`.
2. **`mcp_servers`,** which makes Anthropic connect to the named servers.
3. **a content `source` that isn't inline data** (`url` makes Anthropic fetch it, `file` reads the
   account's file store), at any depth, including inside tool results and documents.

**How: parse, allow, re-send.** Matching those three as text doesn't hold: JSON escapes
(`"mcp\u005fservers"`), duplicate keys, compressed bodies and new fields all slip past a
"reject if it contains X" filter. So Envoy hands each body to a small Go service of ours through
its `ext_proc` filter, which:

- parses the JSON, rejecting duplicate keys, invalid UTF-8 and any compression
  (`content-encoding` other than none);
- checks it against an allow-list: known top-level fields, known content block types and their
  fields, recursively; anything unknown is rejected, not stripped, so a CLI upgrade that sends
  something new fails loudly;
- checks the model against an allow-list and `max_tokens` against a ceiling;
- forwards the body **re-serialised from what it parsed**, so Anthropic sees exactly what was
  checked.

Envoy keeps the rest, configured rather than written: only `POST /v1/messages` and
`POST /v1/messages/count_tokens` after normalising the path (`?beta=true` allowed, any other
query, `//`, `%2F` or `..` refused); headers on an allow-list, with `anthropic-beta` values limited
to what the pinned CLI sends (the OAuth one among them); a request rate limit and a request cap
per run, failing closed; and the token. Configuration traps to pin: `credential_injector` with
`overwrite: true`; client headers removed by a filter placed before it (route-level
`request_headers_to_remove` would also strip the injected one); upstream TLS verified against
the system CAs with SNI `api.anthropic.com`; one static cluster with `host_rewrite_literal`; the
Envoy image pinned by digest.

Each rejected form gets a test through the real Envoy and service.

**Usage.** The subscription has no spend cap to set; its own usage limits apply. The rate limit,
the request cap and the `max_tokens` ceiling bound a run even when something other than the CLI
uses the socket, since `--max-turns` only bounds the CLI. Envoy logs every request (method, path,
model, size, status) to an artifact.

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
| The write paths | out | permissions inside; a patch made in a throwaway container (links stay links); finalize's checks of the applied result |
| Each proxy socket | both | the proxy's allow-list |
| Exit code and logs | out | the sandbox job; transcript to an artifact, the rest wrapped |

There is no network interface besides loopback, no credential and no token inside, and finalize
never runs what the agent wrote.

**Trust assumptions,** stated so they can be reviewed:

1. **gVisor** holds as a boundary between the agent and the VM. If it doesn't, the agent is root
   on the VM and the model token is compromised (see [Inside the sandbox job](#inside-the-sandbox-job));
   no workflow holding a secret restores a cache it could have written.
2. **The GitHub-hosted VM** is fresh per job and isolated from other jobs; artifacts are passed
   intact.
3. **GitHub** enforces each job's `permissions:` and keeps secrets out of jobs that don't name them.
4. **Anthropic** receives what the agent reads, by design ("isolation does not change what is
   sent to the model"). It is trusted with the code, and with the model proxy's checks it
   fetches nothing on the agent's behalf.
5. **Our trusted code** (setup steps pinned by SHA, the proxies, the patch step,
   finalize) does what it says. This is the code to review closest: the model proxy's body check, the
   git steps and finalize's checks of the result, the path validation, and finalize's path check each get a test per
   rejected form.
6. **Every job holds Actions runtime tokens**, whatever its `permissions:`. Hence no cache use in
   runs with a sandbox job, and finalize takes "what went in" from the commit, not an artifact.
7. **The boundary ends at the push.** Pushing publishes the branch, and opening the PR runs the
   repository's workflows on it. From there the repository's own workflows and agents must treat
   the branch as untrusted (next section).

What remains: whatever is in the diff is published when it is pushed, and the agent's messages go
to the model. Finalize writes the PR title, body and commit message from fixed templates; the
agent's text goes only into the body, in a code fence longer than the longest run of backticks in
it, so it can't close the fence and add live images, mentions or `Closes #N`. For a step that read anything non-public, it refuses new external links and images in the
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
| Credentials | Proxy pattern, credential injected outside | The same, with Envoy's `credential_injector` and the subscription token; a small service behind Envoy allows only checked requests | Closes the allowed host as an exfiltration path, where no Console switch applies |
| Code mount | Read-only, writable locations via `tmpfs` or a volume | One workspace mount; ownership and the sticky bit decide what is writable | The agent sees exactly where it may write, with no per-path mounts |
| Secret-bearing files | Exclude `.env`, keys and the like before mounting | prepare copies only the read paths and leaves those out | |
| Inner Bash sandbox (bubblewrap) | Optional extra layer inside a container (`enableWeakerNestedSandbox`) | Left out on purpose | The whole container is the untrusted zone: no credential, no route out, nothing outside the write paths to protect. bubblewrap would only separate the Claude client from its own commands, which have the same trust; it would also need user namespaces inside gVisor. Anthropic itself calls the Bash sandbox "not a security boundary" on its own |
| sandbox-runtime | Lightweight option, beta | Not used as the boundary | Shares the host kernel; gVisor is stronger. Its always-denied paths inform the protected names |
| Output | Review changes before persisting (overlay) | The sandbox job hands back a patch; finalize checks and applies it, never runs the output | Same idea, done in a separate trusted job |
| Cloud | Private subnet, firewall to the proxy only | Later: Cloud Run jobs with Direct VPC egress and a firewall allowing only the proxy or model API | Containers in one Cloud Run instance share a network, so the socket design needs a check there first |

## Open points for the POC

- `runsc --host-uds=open` on a hosted runner, or the internal-network fallback.
- `ANTHROPIC_UNIX_SOCKET` with the proxy, or the loopback relay.
- Envoy with the subscription's OAuth token: the beta headers the pinned CLI sends, and that
  each rejected form is refused end to end.
- Later, to bound a gVisor escape: keep the model token off the VM, in a model proxy run by
  Tackler (Cloud Run), with the sandbox job holding only a credential that expires with the run.
- Whether the model proxy's body check stays a small service of ours (deferred, not decided).
- Whether `.github/` needs protecting if the factory's repositories don't need workflows of their
  own. Until decided it stays protected, as every dot-name is.
