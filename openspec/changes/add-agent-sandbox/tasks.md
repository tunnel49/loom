# Tasks

The test list, from the spec scenarios, in the order they will be taken. Each item is done when
its test fails for the expected reason, then passes, runs in ci and names its scenario. The list
changes as the design emerges.

## 1. Sandbox definition (spec sandbox-definition)

- [x] 1.1 Scenario "A malformed pattern": one case per form (`..`, empty segment)
- [x] 1.2 Scenario "An exception under a matched folder" (`.gitignore` semantics, `!` included)
- [x] 1.3 Scenario "A general loosening" (network on, any path writable, capability, credential)
- [x] 1.4 Scenario "A definition naming .git" (any case, protectHFS and protectNTFS names)
- [x] 1.5 Scenario "A broad pattern opens what it matches" (`*.md` opens a nested `CLAUDE.md`)
- [x] 1.6 Scenario "A private read for a public repository"
- [x] 1.7 Scenario "A commit that changes its own definition"
- [ ] 1.8 Scenario "A definition with no openings" (no scratch volume either)
- [x] 1.9 Scenario "A malformed scratch size"

## 2. The agent's workspace (spec agent-sandbox)

- [x] 2.1 Scenario "A commit with a symlink and an .env file"
- [x] 2.2 Scenario "A hidden file"
- [x] 2.2a Case: prepare's archive leaves out what the workspace does (2.1), keeps git's modes, gives the same bytes for the same tree, and its SHA-256 is recorded
- [x] 2.4 Scenario "Writing a readable file": the workspace's side (mode 644: only its owner, the builder, writes it) and the container's (the agent, under gVisor, gets permission denied; internal/container)
- [x] 2.5 Scenario "Writing a writable file" (and writable wins where both lists match): the workspace's side (the file and its folder writable by the builder's group, which the agent is given; the folder sticky), the patch's (internal/patch) and the container's (the agent's change and new file, made under gVisor, are both in the patch; internal/container)
- [x] 2.6 Scenario "A link to a secret file"
- [x] 2.7 Scenario "A .git folder made by the agent"
- [x] 2.8 Scenario "Running the tests": the full view (internal/runtests View: links as links, readable by the tests' user) and the run through the trigger socket under gVisor
- [x] 2.8a Case: the agent, in its container under gVisor with no network, reaches the trigger service through its socket, mounted alone (`host-uds=open` only then), and gets the run's output
- [x] 2.9 Scenario "A test that writes files": writes into `/workspace` refused, caches in the tests' own `tmpfs`, the workspace and patch untouched
- [x] 2.10a Case: the agent's image, built from loom's lockfile, runs the pinned Claude Code as the agent, in its container under gVisor, read-only, with no network (the image 2.10 and 2.11 run in)
- [x] 2.10b Mechanics (design D2): `runsc` runs with DirectFS off for the agent's container and the tests' (loom#316)
- [ ] 2.10 Scenario "Editing outside the policy"
- [ ] 2.11 Scenario "The agent adds a hook"
- [ ] 2.12 Scenario "The image built on main" (the image workflow on `main` checks its own attestation as the act job will)
- [x] 2.13 Scenario "An image from elsewhere": moved to its own change, `check-agent-image` (loom#322)

## 3. The step's result (spec step-result)

- [x] 3.1 Scenario "One file outside the policy"
- [x] 3.2 Scenario "A deleted file"
- [x] 3.3 Scenario "A patch whose headers name another path"
- [x] 3.5 Scenario "A patch adding a git hook and a filter"
- [x] 3.6 Scenario "A write through a link"
- [x] 3.7 Scenario "An executable bit"
- [x] 3.8 Scenario "A new file under a hidden file's name"
- [x] 3.12a Case "the branch at the step's commit gets the result as a fast-forward"
- [x] 3.12 Scenario "The branch moved"
- [x] 3.14 Scenario "A summary that tries to close its fence"
- [x] 3.14a Case "a summary over the size limit is cut at a whole character, and the body says so"

## 4. Run artifacts (spec step-artifacts)

- [x] 4.1 Scenario "Downloading a run's artifacts": moved to its own change, `prepare-uploads-workspace` (loom#326)
- [x] 4.1a Case: a sealed file holds none of its plaintext, opens to the same bytes, and a file changed in any byte is refused (internal/envelope)
- [x] 4.1b Case: the data key is wrapped and unwrapped by Cloud KMS for the named key with the job's token; a refusal stops it with Cloud KMS's own message
- [ ] 4.3 Scenario "A workflow from another branch"
- [ ] 4.4 Scenario "The agent prints a workflow command": the agent's part moved to its own change, `agent-output-is-text` (loom#341); `run-tests'` output is left
- [ ] 4.5 Scenario "No job output from the agent"
- [ ] 4.7 Scenario "Output of a step that read anything non-public"

## 5. Model proxy (spec model-proxy), through the real Envoy

- [x] 5.1 to 5.3 Scenarios "A request through the proxy", "The agent sends its own credential" and "Another endpoint": moved to their own change, `model-proxy-credential` (loom#347)
- [ ] 5.4 Scenario "An unknown beta header"
- [ ] 5.5 Scenario "A server tool": web search, web fetch, code execution
- [ ] 5.6 Scenario "An MCP server"
- [ ] 5.7 Scenario "A URL source inside a tool result"

## 6. Isolation end to end (spec agent-sandbox)

- [ ] 6.1 Scenario "A blocked host"
- [ ] 6.2 Scenario "A named proxy"
- [ ] 6.3 Scenario "Looking for credentials"
- [ ] 6.5 Scenario "Running too long"
- [ ] 6.6 Scenario "Using the scratch volume"

## 7. Checks (spec step-checks)

- [ ] 7.1 Scenario "An unknown collector"; an unknown parameter
- [ ] 7.2 Scenario "A check that doesn't complete": a rule that can't be evaluated; facts never gathered
- [ ] 7.3 Scenario "Several rules fail"
- [ ] 7.4 Scenario "A patch outside the policy with passing checks"
- [ ] 7.6 Scenario "A named link to a host file"
- [ ] 7.7 Scenario "A test that calls out"
- [ ] 7.8 Scenario "A test refactor that keeps its behaviour"
- [ ] 7.9 Scenario "A test refactor that drops an assertion"
- [ ] 7.10 Scenario "The agent writes its own test report"

## 8. Documentation

- [ ] 8.1 Update `docs/sandbox.md` (status, anything the TDD loop changed), `docs/design.md`, `docs/agents.md` and `CLAUDE.md` so they describe the sandbox as built

## Workflow follow-up

- Verify the change against its specs (openspec-verify-change), then archive it
  (openspec-archive-change) so its specs become loom's `openspec/specs/`.
