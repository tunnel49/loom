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
- The speed cost is to be measured (loom#318). Turning DirectFS back on needs a new decision
  that weighs a measured speed gain against this exposure.
