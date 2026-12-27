# Tasks

- [ ] 1.1 Scenario "A Go repository"
- [ ] 1.2 Scenario "A repository without a language"
- [ ] 1.3 Scenario "Files of two languages", with no login to the registry either
- [ ] 1.4 Scenario "An image from elsewhere", when the refused image is the base and when it is the one for Go
- [ ] 1.5 Scenarios "The pinned image", "The registry refuses the login" and "No registry token" still hold
- [ ] 1.6 Case: `config/sandbox/agent-image` in the repository has a line `base` and a line `go.mod`, each with an image by its
  digest: `ghcr.io/tunnel49/loom/agent` or `ghcr.io/tunnel49/loom/agent-base` for `base`, and `ghcr.io/tunnel49/loom/agent` or
  `ghcr.io/tunnel49/loom/agent-go` for `go.mod`, so that the new digests need no change to the test
- [ ] 2.1 Scenario "The base" (its test runs in ci)
- [ ] 2.2 Scenario "The image for Go" (its test runs in ci)
- [ ] 2.3 The scenarios of "The agent builds and tests Go itself" still have their tests, which run in the image for Go
- [ ] 3.1 `docs/sandbox.md` says which images there are and what each holds, how a step gets its image, and what
  `config/sandbox/agent-image` holds
