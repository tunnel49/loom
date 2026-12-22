## Context

`docs/sandbox.md` (The model proxy) settles the parts: Envoy with its `credential_injector`, on a
Unix socket mounted alone into the agent's container. Open were how Claude Code is pointed at the
socket, and how Envoy runs and gets the token.

Tried with the pinned Claude Code (2.1.352) against a local stand-in: with
`ANTHROPIC_UNIX_SOCKET` alone it speaks TLS on the socket, which a proxy can't read. With
`ANTHROPIC_BASE_URL=http://model.gateway` as well it sends plain HTTP there, and no name is looked
up. It sends nothing at all without a login, so it needs a `CLAUDE_CODE_OAUTH_TOKEN` that is a
placeholder; that also makes it send the beta header that a subscription token needs.

## Decisions

**Envoy runs in plain rootless Podman, not under gVisor.** It is trusted code, needs the network
and makes a socket on the host, which `runsc` allows only with `host-uds=create`. Its container has
no capabilities, a read-only file system, a user of its own, and no folder but the socket's.
Alternative: `runsc` for it too, which guards against a flaw in Envoy at the price of a looser
gVisor setting; the token would be inside either way.

**The token is a Podman secret, removed once Envoy has started.** Podman takes it on standard
input and mounts it as a file only Envoy's user can read, so it is in no command line, environment
or configuration. Alternative: a bind-mounted file, which would have to be readable by a user id
the job's user can't give files to.

**One rule for method, path and query,** a full match on the raw path as it came, without
normalizing it first. A path in any other form just doesn't match.

**Tests stand in for Anthropic with a TLS server** whose certificate, for `api.anthropic.com`, is
from an authority made in the test. The proxy takes the server's address and authority as settings,
so the check of the certificate is tested as it runs.

## Risks / Trade-offs

- `ANTHROPIC_UNIX_SOCKET` isn't in Claude Code's environment variable reference. An upgrade could
  drop it; the pinned version is what was tried. The fallback is a relay on loopback.
