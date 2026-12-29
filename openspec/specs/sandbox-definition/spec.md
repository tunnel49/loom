# sandbox-definition Specification

## Purpose

Says what a step's sandbox definition holds, where it is read from, and which definitions are
refused before any job of the step runs.

## Requirements

### Requirement: Definitions come only from loom's main
Everything trusted that shapes a step (its definition, the prompts and the pinned image) SHALL be read from loom's
`main`, never from the commit the step works on.

#### Scenario: A commit that changes its own definition
- **WHEN** the commit a step works on holds a changed copy of that step's definition
- **THEN** the step runs with the definition on loom's `main`, and the commit's copy has no effect

### Requirement: Complete isolation unless the definition names an opening
A step SHALL start from complete isolation: nothing readable, no network and no credential. An agent step adds only the
model proxy. Every other opening SHALL be named in the definition, and one that a definition can't name SHALL be
refused. Making every path writable SHALL be refused unless the result is findings. A `policy.allow` that allows every
path SHALL be refused whatever the result.

#### Scenario: A general loosening
- **WHEN** a definition asks for something that is not a named opening (network on, an added capability, a credential in the container)
- **THEN** the definition is rejected before any job runs

#### Scenario: Every path writable in a review
- **WHEN** a definition whose result is findings makes every path writable
- **THEN** the definition is accepted, and every file is writable

#### Scenario: Every path writable with another result
- **WHEN** a definition whose result is a patch, an answer or Tasks makes every path writable
- **THEN** the definition is rejected before any job runs, with a message naming the pattern

#### Scenario: Every path allowed
- **WHEN** the `policy.allow` of a definition allows every path, also where the result is findings
- **THEN** the definition is rejected before any job runs, with a message naming the pattern

### Requirement: Patterns are repository paths in gitignore form
Patterns SHALL follow `.gitignore` semantics, `!` included, relative to the repository root. A
pattern with `..` or an empty segment SHALL make the definition invalid.

#### Scenario: A malformed pattern
- **WHEN** a definition holds a pattern with `..` or an empty segment
- **THEN** the definition is rejected before any job runs, with a message naming the pattern

#### Scenario: An exception under a matched folder
- **WHEN** `readable` holds `/internal/` and `!*_test.go`
- **THEN** the tests under `internal/` are readable, as `.gitignore` would match them

#### Scenario: A broad pattern opens what it matches
- **WHEN** a definition makes `*.md` readable and the tree holds `internal/CLAUDE.md`
- **THEN** `internal/CLAUDE.md` is readable, like any other file the pattern matches

### Requirement: .git is never opened
A path with a component named `.git`, in any case, or a name git's `core.protectHFS` or
`core.protectNTFS` would refuse, SHALL never be readable, writable or allowed, even when named.

#### Scenario: A definition naming .git
- **WHEN** a definition names `/.git/config` in any list
- **THEN** the definition is rejected before any job runs
