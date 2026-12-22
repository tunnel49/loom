## Context

The image is built from digest-pinned bases (`images/agent/Containerfile`). The tests run in it as
a user who owns nothing, over a read-only workspace, with `HOME`, `TMPDIR` and `GOCACHE` on `tmpfs`
([docs/sandbox.md](../../../docs/sandbox.md), "Files").

## Decisions

**Copy `/usr/local/go` from the official `golang` image, pinned by digest.** It is the same kind of
pin as the image's other bases, and nothing new has to be checked or unpacked. Alternatives: Go's
release archive with its SHA-256 (a download and a check of our own for the same files); Debian's
`golang` package (an older Go, and not pinned); the `golang` image as the base (brings gcc, git and
more, which the agent doesn't need).

**`GOTOOLCHAIN=local`.** By default Go downloads the toolchain a `go.mod` suggests when it is newer
than its own, which fails with no network. With `local` the suggestion is ignored, and a `go` line
that needs a newer Go fails with a message that says so.

## Risks / Trade-offs

- No C compiler: Go then turns cgo off by itself, and `go test -race` isn't available. → Enough
  for modules that use only the standard library; add one when a repository needs it.
- The first run compiles the standard library, since every run starts with an empty build cache.
  → Accepted for now; a cache filled at build time would make the image larger.
