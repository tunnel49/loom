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
- [x] 1.7 Scenario "A commit that changes its own definition"

## 2. The agent's workspace (spec agent-sandbox)

- [x] 2.1 Scenario "A commit with a symlink and an .env file"
- [x] 2.2 Scenario "A hidden file"
- [x] 2.2a Case: prepare's archive leaves out what the workspace does (2.1), keeps git's modes, gives the same bytes for the same tree, and its SHA-256 is recorded
- [x] 2.4 Scenario "Writing a readable file": the workspace's side (mode 644: only its owner, the builder, writes it) and the container's (the agent, under gVisor, gets permission denied; internal/container)
- [x] 2.5 Scenario "Writing a writable file" (and writable wins where both lists match): the workspace's side (the file and its folder writable by the builder's group, which the agent is given; the folder sticky), the patch's (internal/patch) and the container's (the agent's change and new file, made under gVisor, are both in the patch; internal/container)
- [x] 2.6 Scenario "A link to a secret file"
- [x] 2.7 Scenario "A .git folder made by the agent"
- [x] 2.10a Case: the agent's image, built from loom's lockfile, runs the pinned Claude Code as the agent, in its container under gVisor, read-only, with no network (the image 2.10 and 2.11 run in)
- [x] 2.10b Mechanics (design D2): `runsc` runs with DirectFS off for the agent's container and the tests' (loom#316)
- [x] 2.12 Scenario "The image built on main" (the image workflow on `main` checks its own attestation as the act job will)
- [x] 2.13 Scenario "An image from elsewhere": moved to its own change, `check-agent-image` (loom#322)

## 3. The step's result (spec step-result)

- [x] 3.1 to 3.8 The scenarios on checking the patch: moved to their own change, `finalize-checks-patch` (loom#357)
- [x] 3.12 Scenario "The branch moved": moved to its own change, `finalize-opens-pull-request` (loom#358)
- [x] 3.14 Scenario "A summary that tries to close its fence": moved to its own change, `report-on-the-pull-request` (loom#380)
- [x] 3.14a Case "a summary over the size limit is cut at a whole character, and the body says so"

## 4. Run artifacts (spec step-artifacts)

- [x] 4.1 Scenario "Downloading a run's artifacts": moved to its own change, `prepare-uploads-workspace` (loom#326)
- [x] 4.1a Case: a sealed file holds none of its plaintext, opens to the same bytes, and a file changed in any byte is refused (internal/envelope)
- [x] 4.1b Case: the data key is wrapped and unwrapped by Cloud KMS for the named key with the job's token; a refusal stops it with Cloud KMS's own message
- [x] 4.4 Scenario "The agent prints a workflow command": the agent's part moved to its own change, `agent-output-is-text` (loom#341)

## 5. Model proxy (spec model-proxy), through the real Envoy

- [x] 5.1 to 5.3 Scenarios "A request through the proxy", "The agent sends its own credential" and "Another endpoint": moved to their own change, `model-proxy-credential` (loom#347)
- [x] 5.4 to 5.7 Scenarios "An unknown beta header", "A server tool", "An MCP server" and "A URL source inside a tool result": moved to their own change, `model-proxy-no-web-access` (loom#349)

## 7. Checks (spec step-checks)

- [x] 7.1 to 7.6 The rules and the first facts, which run no code: moved to their own change, `check-results-with-rules` (loom#565)

## 8. Documentation

- [x] 8.1 `docs/sandbox.md` says at its top which of its parts aren't built or used
