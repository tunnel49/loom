# Spec Delta

## Purpose

Says what a step's sandbox definition holds, where it is read from, and which definitions are
refused before any job of the step runs.

## ADDED Requirements

### Requirement: Definitions come only from loom's main
Everything trusted that shapes a step (its definition, the protected names, the proxies, hooks,
managed settings, `run-tests`, templates, the starting context and the image digests) SHALL be
read from loom's `main`, never from the commit the step works on.

#### Scenario: A commit that changes its own definition
- **WHEN** the commit a step works on holds a changed copy of that step's definition
- **THEN** the step runs with the definition on loom's `main`, and the commit's copy has no effect

### Requirement: Complete isolation unless the definition names an opening
A step SHALL start from complete isolation (nothing readable, no proxy, no credential, default
limits); an agent step adds only the model proxy. Every other opening SHALL be named in the
definition: a proxy by name, readable and writable paths, allowed changes, a scratch volume,
limits, checks.

#### Scenario: A definition with no openings
- **WHEN** an agent step's definition names no paths, proxies, scratch volume, limits or checks
- **THEN** the agent's workspace is empty, it has no scratch volume, its only reachable service is the model proxy, and it runs under the default limits

#### Scenario: A malformed scratch size
- **WHEN** a definition's `scratch` is not a whole number of megabytes or gigabytes above zero (`lots`, `0G`, `-1G`, `1.5G`)
- **THEN** the definition is rejected before any job runs, with a message naming the value

#### Scenario: A general loosening
- **WHEN** a definition asks for something that is not a named opening (network on, any writable path, an added capability, a credential in the container)
- **THEN** the definition is rejected before any job runs

### Requirement: Patterns are repository paths in gitignore form
Patterns SHALL follow `.gitignore` semantics, `!` included, relative to the repository root. A
pattern with `..`, an empty segment, `:` or `,` SHALL make the definition invalid.

#### Scenario: A malformed pattern
- **WHEN** a definition holds a pattern with `..`, an empty segment, `:` or `,`
- **THEN** the definition is rejected before any job runs, with a message naming the pattern

#### Scenario: An exception under a matched folder
- **WHEN** `readable` holds `/internal/` and `!*_test.go`
- **THEN** the tests under `internal/` are readable, as `.gitignore` would match them

### Requirement: Protected names open only by exact path
A protected name (any name starting with a dot, instruction files for agents, build, test and
tool configuration) SHALL be readable, writable or changeable only when the definition names its
exact path; it is matched at any depth after case-folding and Unicode normalisation.

#### Scenario: A broad pattern over a protected name
- **WHEN** a definition makes `*.md` readable and the tree holds `internal/CLAUDE.md`
- **THEN** `internal/CLAUDE.md` is not in the agent's workspace

#### Scenario: A protected name in another case
- **WHEN** a patch adds `docs/.Claude/settings.json` or `Claude.MD` and the definition doesn't name that path
- **THEN** the patch is rejected

#### Scenario: A protected name named exactly
- **WHEN** a definition names `/CLAUDE.md` as readable
- **THEN** the root `CLAUDE.md` is in the agent's workspace, and nested ones are not

### Requirement: .git is never opened
A path with a component named `.git`, in any case, or a name git's `core.protectHFS` or
`core.protectNTFS` would refuse, SHALL never be readable, writable or allowed, even when named.

#### Scenario: A definition naming .git
- **WHEN** a definition names `/.git/config` in any list
- **THEN** the definition is rejected before any job runs

### Requirement: Non-public reads only for repositories as private
A definition that opens anything non-public SHALL target only a repository at least as private.

#### Scenario: A private read for a public repository
- **WHEN** a definition for a public repository names a proxy to a private repository
- **THEN** the definition is rejected before any job runs
