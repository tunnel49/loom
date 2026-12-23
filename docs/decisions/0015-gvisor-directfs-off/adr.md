# gVisor runs with DirectFS off

**Decided:** every container in the sandbox runs under gVisor with `directfs=false`. That stays, also when
the known flaw is fixed.

**For your change**
- A new container gets the same flag as those in `internal/container` and `internal/runtests`.
- Work with many files is about 2.4 times slower. A build barely notices.
- Keep gVisor on a release that has every known fix.

**Turned down**
- gVisor's default, DirectFS on: gVisor's kernel then opens files on the host itself. In 2026 four flaws
  together reached root on the host, one of them in DirectFS, and a way round its fix is reported
  ([#316](https://github.com/tunnel49/loom/issues/316)).

**Look again when** a measured gain in speed is worth that exposure.

**Evidence:** 2026-12-21, [measured on a hosted runner](evidence.md).
