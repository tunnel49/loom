Open this only to question [the decision](adr.md). It is the record as first written, with its later
amendments. Where the two differ, `adr.md` holds.

# 0015 — gVisor runs with DirectFS off

Date: 2026-12-21 · Status: accepted (chosen 2026-12-21)

## Context
The agent and the tests it asks for run in containers under gVisor (`runsc`, rootless Podman;
agent-sandbox design D2). gVisor's default, DirectFS, lets its kernel (the sentry) open host
files itself: file operations are faster, but the sandboxed kernel holds host file descriptors.
In 2026 a chain of four gVisor flaws reached host root from inside a container in the default
configuration, one of them in DirectFS (`openat(O_RDWR)` before the file-type check). Loom's
pinned release has all four fixes, but a bypass of the DirectFS fix is reported and still under
review (loom#316). With DirectFS off, every file goes through the gofer, a separate process,
and the sentry opens no host file.

## Decision
- Both runsc containers, the agent's (`internal/container`) and the tests'
  (`internal/runtests`), run with `--runtime-flag directfs=false`.
- It is a lasting default, not a stopgap: it stays when upstream fixes the bypass. Least
  privilege keeps future DirectFS flaws out of reach as well as the known ones.
- The gVisor pin stays on a release with every known fix.

## Consequences
- File operations in the sandbox are slower (each goes through the gofer). That is accepted:
  the agent's time goes to the model, not to the tools in the sandbox. Builds and tests the
  trigger service runs are the most file-heavy part, and their time is what to watch.
- Measured (loom#318, 2026-12-21): a build barely notices it; bare file operations take about
  2.4 times as long. Turning DirectFS back on needs a new decision that weighs a measured speed
  gain against this exposure.

## Measurement (loom#318)
On a hosted runner (`ubuntu-latest`), gVisor 20261214.0, the podman arguments of
`internal/container` and `internal/runtests` with only `directfs` changed, one untimed run each,
then 7 runs of each setting taken in turn
([run](https://github.com/tunnel49/loom/actions/runs/50857488356); the harness was
`bench/directfs` at 820d579, removed after the measurement). Wall time of `podman run`:

| Workload | DirectFS off (median, range) | DirectFS on (median, range) | Off / on |
|---|---|---|---|
| Agent: unpack Go's source (about 15,000 files) into `/workspace`, read every file, search it, remove it (alpine) | 31.6 s (31.1–31.9) | 13.0 s (12.9–13.1) | 2.42 |
| Tests: loom's `go test -run '^$' ./...` over a full view, empty build cache (golang 1.27.5) | 23.4 s (23.3–23.7) | 23.0 s (22.8–23.4) | 1.02 |

An earlier run gave the same picture (agent 33.9 s against 13.3 s). A build's time goes to the
compiler, and its cache and output are on the container's tmpfs, which never reaches the gofer,
so the 2 % is what DirectFS off costs where it matters. The agent's file work is the bad case,
and it is small next to a model's turn. The tests were built, not run: the tests' container has
no loopback, so loom's tests that start an HTTP server fail in it.
