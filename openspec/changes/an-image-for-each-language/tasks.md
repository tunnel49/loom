# Tasks

## 1. The language of a step

- [ ] 1.1 Scenario "A Go repository"
- [ ] 1.2 Scenario "A repository without a language"
- [ ] 1.3 Scenario "A change that names its language", for each of the three roots, and with the name in backticks
- [ ] 1.4 Scenario "A review of a change that is archived"
- [ ] 1.5 Scenario "Several languages and a change that names none"
- [ ] 1.6 Scenario "A language that has no image"
- [ ] 1.7 Scenario "Several languages and no change", for `propose` and for `discuss`
- [ ] 1.8 Scenario "Told to name the language" (spec `propose-step`)

## 2. The image of a language

- [ ] 2.1 Scenario "An image from elsewhere", when the refused image is the base and when it is the one for Go
- [ ] 2.2 Scenarios "The pinned image", "The registry refuses the login" and "No registry token" still hold
- [ ] 2.3 Case: `config/sandbox/agent-image` in the repository has a line for `base` and one for `go` with `go.mod`, each with an
  image by its digest: `ghcr.io/tunnel49/loom/agent` or `ghcr.io/tunnel49/loom/agent-base` for `base`, and
  `ghcr.io/tunnel49/loom/agent` or `ghcr.io/tunnel49/loom/agent-go` for `go`, so that the new digests need no change to the test
- [ ] 2.4 Scenario "The base" (its test runs in ci)
- [ ] 2.5 Scenario "The image for Go" (its test runs in ci)
- [ ] 2.6 The scenarios of "The agent builds and tests Go itself" still have their tests, which run in the image for Go

## 3. Documentation

- [ ] 3.1 `docs/sandbox.md` says which images there are and what each holds, how the language of a step is found and when a
  proposal has to name it, and what `config/sandbox/agent-image` holds
