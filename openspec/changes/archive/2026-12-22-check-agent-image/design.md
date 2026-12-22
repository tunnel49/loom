## Context

`agent-image.yaml` attests each image it pushes and checks its own attestation with
`gh attestation verify` (design D2b of `add-agent-sandbox`). The container always runs with
`--pull never`, on a fresh VM that holds no image.

## Decisions

**Pulling the agent's image checks it first.** `Agent.Pull` runs `gh attestation verify` with the
image workflow's own flags and pulls only if it succeeds. An image that fails is never on the VM,
so `podman run` has nothing to start, and no caller can forget the check. The digest names the
image in both calls, so what was checked is what is pulled.

Alternatives: a separate check the act job must remember to call; a step in the workflow file
(not covered by `go test`); the `sigstore-go` library in place of `gh` (a large dependency for a
check the runner image's `gh` already makes).
