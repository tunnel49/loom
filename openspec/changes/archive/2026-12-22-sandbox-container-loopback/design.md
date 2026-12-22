## Context

Both containers run with Podman's `--network none`: a network namespace of their own, holding
only a loopback interface that nobody brings up. `runsc` in its default mode
(`--network=sandbox`) copies the namespace's interfaces into its own network stack and gets no
usable one, so binding to `127.0.0.1` fails with "address not available".

## Decisions

**Tell `runsc` there is no network (`--runtime-flag network=none`), beside Podman's
`--network none`.** gVisor then makes a loopback interface of its own (`127.0.0.1` and `::1`) in
its own network stack and takes nothing from the host, so the container gains localhost and
nothing else. The two settings also say the same thing, each at its own layer.

Alternatives: bringing `lo` up in the namespace before `runsc` starts (needs a hook or a namespace
made by hand, for the same result); `network=host` (the container's sockets would be the VM
kernel's, which gives up part of gVisor's isolation).
