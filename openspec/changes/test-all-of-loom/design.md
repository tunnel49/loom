## Context

The agent's container has no network, and gets none. What a build needs has to be in the image or in the
workspace.

## Decisions

**prepare runs `go mod vendor`.** It has the network, runs no code of the repository, and checks each module
against `go.sum`. Go uses a `vendor/` folder by itself, so neither the agent nor the repository has to know.
Turned down: a module proxy beside the container (a way out to keep closed), and modules in the image (a new
image for each change of `go.mod`).

- The modules come from `proxy.golang.org` alone. Go's default falls back to the module's own server, which
  would have the job run git against whatever host a `go.mod` names.
- Go's toolchain stays the job's own (`GOTOOLCHAIN=local`), as in the image.
- `vendor/` is written in the job's own checkout of the commit, and packed with it. It never reaches the
  repository: the patch starts from the same files, the agent can't change them, and finalize applies the
  patch to a checkout of its own.

**The image's base becomes `buildpack-deps:trixie-scm`,** by the digest that `internal/patch` pins already. It
is Debian, as the base was, with git. Turned down: `apt-get install git`, which gives another git each time
the image is built. The base brings Python, curl, an SSH client, Mercurial and Subversion too. Without a
network they reach nothing.

**The step opens three folders more,** the ones loom's tests read. `docs/` stays closed: decisions are for
those who design a change (ADR 0023).

## Risks

- An agent with git can make a repository in a folder it may write, and then no patch is made
  (spec agent-sandbox). It can't at the workspace's root, where git would.
