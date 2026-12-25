# Tasks

## 1. Definitions

- [ ] 1.1 Scenario "A setting that doesn't exist", for `scratch` and for `proxies`
- [ ] 1.2 The scratch volume and the proxies chosen by name are gone from the code, with the tests that were only about them

## 2. The agent's own container

- [ ] 2.1 Scenario "A Go module that names a newer toolchain", with `go test` in the agent's own container
- [ ] 2.2 Case of "A request through the proxy" (spec `model-proxy`): gVisor may connect to host sockets only when the agent is
  given one, and the socket is mounted alone, never its folder
- [ ] 2.3 `run-tests` is gone from the code: `internal/runtests`, and what went through it in the tests of `internal/container`

## 3. Documentation

- [ ] 3.1 `docs/sandbox.md` describes nothing that the proposal's Impact lists as not built or not used, and its paragraph "Not
  built, or not used" is gone
- [ ] 3.2 What `docs/sandbox.md` says of the agent's container, its files, its limits and the policy agrees with the code, the
  `podman run` example included
- [ ] 3.3 The headings and bold openings that the proposal's Impact lists are still in `docs/sandbox.md`, and each link within the
  page leads somewhere
