# Tasks

The test list, from the spec scenarios, in the order they will be taken. Each item is done when
its test fails for the expected reason, then passes, runs in ci and names its scenario. The list
changes as the design emerges.

## 1. Sandbox definition (spec sandbox-definition)

- [x] 1.1 Scenario "A malformed pattern": one case per form (`..`, empty segment, `:`, `,`)
- [x] 1.2 Scenario "An exception under a matched folder" (`.gitignore` semantics, `!` included)
- [x] 1.3 Scenario "A general loosening" (network on, any path writable, capability, credential)
- [x] 1.4 Scenario "A definition naming .git" (any case, protectHFS and protectNTFS names)
- [x] 1.5 Scenario "A protected name named exactly"
- [x] 1.6 Scenario "A private read for a public repository"
- [ ] 1.7 Scenario "A commit that changes its own definition"
- [ ] 1.8 Scenario "A definition with no openings" (no scratch volume either)
- [x] 1.9 Scenario "A malformed scratch size"

## 2. The agent's workspace (spec agent-sandbox)

- [x] 2.1 Scenario "A commit with a symlink and an .env file"
- [x] 2.2 Scenario "A hidden file"
- [x] 2.3 Scenario "A broad pattern over a protected name" (`readable: ["*.md"]`, nested `CLAUDE.md` stays hidden)
- [ ] 2.4 Scenario "Writing a readable file"; the workspace's side done (mode 644: only its owner, the builder, writes it), the denied write is shown in the container (section 6)
- [ ] 2.5 Scenario "Writing a writable file" (and writable wins where both lists match); the workspace's side done (the file and its folder writable by the builder's group, which the agent is given; the folder sticky); both changes in the patch (internal/patch); the writes are shown in the container (section 6)
- [x] 2.6 Scenario "A link to a secret file"
- [x] 2.7 Scenario "A .git folder made by the agent"
- [ ] 2.8 Scenario "Running the tests"
- [ ] 2.9 Scenario "A test that writes files"
- [ ] 2.10 Scenario "Editing outside the policy"
- [ ] 2.11 Scenario "The agent adds a hook"

## 3. The step's result (spec step-result)

- [x] 3.1 Scenario "One file outside the policy"
- [x] 3.2 Scenario "A deleted file"
- [x] 3.3 Scenario "A patch whose headers name another path"
- [ ] 3.4 Scenario "A protected name in another case"
- [ ] 3.5 Scenario "A patch adding a git hook and a filter"
- [ ] 3.6 Scenario "A symlink"; a write through a link; a submodule
- [ ] 3.7 Scenario "An executable bit"
- [ ] 3.8 Scenario "A new file under a hidden file's name"
- [ ] 3.9 Scenario "A hidden Unicode control"; trailing dots or spaces in a name
- [ ] 3.10 Scenario "Paths that collide" (case and Unicode normalisation)
- [ ] 3.11 Scenario "A generated-file marker"; a binary file; past GitHub's rendering limits
- [ ] 3.12 Scenario "The branch moved"
- [ ] 3.13 Scenario "A workflow file"
- [ ] 3.14 Scenario "A summary that tries to close its fence"
- [ ] 3.15 Scenario "Links after a non-public read"

## 4. Run artifacts (spec step-artifacts)

- [ ] 4.1 Scenario "Downloading a run's artifacts"
- [ ] 4.2 Scenario "Another run's patch"
- [ ] 4.3 Scenario "A workflow from another branch"
- [ ] 4.4 Scenario "The agent prints a workflow command"
- [ ] 4.5 Scenario "No job output from the agent"
- [ ] 4.6 Scenario "A cache written by an escaped agent"

## 5. Model proxy (spec model-proxy), through the real Envoy and check service

- [ ] 5.1 Scenario "A request through the proxy"
- [ ] 5.2 Scenario "The agent sends its own credential"
- [ ] 5.3 Scenario "Another endpoint": one case per path form
- [ ] 5.4 Scenario "An unknown beta header"
- [ ] 5.5 Scenario "A server tool": web search, web fetch, code execution
- [ ] 5.6 Scenario "An escaped field name"; a duplicate key
- [ ] 5.7 Scenario "A URL source inside a tool result"; a `file` source
- [ ] 5.8 Scenario "A new field"; an unknown block type; invalid UTF-8; a model off the list; `max_tokens` over the ceiling
- [ ] 5.9 Scenario "A compressed body"
- [ ] 5.10 Scenario "A checked request"
- [ ] 5.11 Scenario "Past the cap"; the rate limit

## 6. Isolation end to end (spec agent-sandbox)

- [ ] 6.1 Scenario "A blocked host"
- [ ] 6.2 Scenario "A named proxy"
- [ ] 6.3 Scenario "Looking for credentials"
- [ ] 6.4 Scenario "Filling the disk"
- [ ] 6.5 Scenario "Running too long"
- [ ] 6.6 Scenario "Using the scratch volume"

## 7. Checks (spec step-checks)

- [ ] 7.1 Scenario "An unknown collector"; an unknown parameter
- [ ] 7.2 Scenario "A check that doesn't complete": a rule that can't be evaluated; facts never gathered
- [ ] 7.3 Scenario "Several rules fail"
- [ ] 7.4 Scenario "A patch outside the policy with passing checks"
- [ ] 7.5 Scenario "A patch changing go.mod"; `conftest.py`
- [ ] 7.6 Scenario "A named link to a host file"
- [ ] 7.7 Scenario "A test that calls out"
- [ ] 7.8 Scenario "A test refactor that keeps its behaviour"
- [ ] 7.9 Scenario "A test refactor that drops an assertion"
- [ ] 7.10 Scenario "The agent writes its own test report"
- [ ] 7.11 Code that prints forged `go test -json` lines or rewrites its coverage file: record what each collector does with it in that collector's tests (sixth review C1)

## 8. Documentation

- [ ] 8.1 Update `docs/sandbox.md` (status, anything the TDD loop changed), `docs/design.md`, `docs/agents.md` and `CLAUDE.md` so they describe the sandbox as built

## Workflow follow-up

- Verify the change against its specs (openspec-verify-change), then archive it
  (openspec-archive-change) so its specs become loom's `openspec/specs/`.
