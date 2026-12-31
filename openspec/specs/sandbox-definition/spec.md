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

### Requirement: A definition can name its image
A definition SHALL be able to name the image that its agent runs in, by the name of a file in `config/sandbox/` on loom's
`main` that holds that image by its digest. A definition that names none SHALL get the image in `config/sandbox/agent-image`.

#### Scenario: A definition that names no image
- **WHEN** a step runs whose definition names no image
- **THEN** its agent runs in the image that `config/sandbox/agent-image` holds

#### Scenario: A definition that names its image
- **WHEN** a step runs whose definition has `image: agent-image-other`, and that file holds another image than `agent-image`
- **THEN** its agent runs in that other image, and no other image is checked or pulled

#### Scenario: An image that isn't there
- **WHEN** a step's definition names an image for which `config/sandbox/` has no file
- **THEN** the prepare job fails, its log names that file, and nothing is uploaded

### Requirement: A step can have a definition for each sandbox
A step that is started in a sandbox SHALL run with the definition `config/sandbox/<step>-<sandbox>.yaml` on loom's `main`, and
what it hands back SHALL be checked against the same one. A step that is started in none SHALL run with
`config/sandbox/<step>.yaml`.

#### Scenario: A step in a sandbox
- **WHEN** the step `implement` is started in the sandbox `other`, whose definition opens other files than `implement.yaml`
- **THEN** its agent finds the files that `implement-other.yaml` opens, and no other file of the repository

#### Scenario: A patch from a step in a sandbox
- **WHEN** that step's agent changes a file that `implement-other.yaml` allows and `implement.yaml` doesn't
- **THEN** the finalize job passes the patch, and opens the pull request as for the step `implement`

#### Scenario: A sandbox that has no definition
- **WHEN** the step `implement` is started in the sandbox `missing`, and `config/sandbox/` has no `implement-missing.yaml`
- **THEN** the prepare job fails, its log names that file, and nothing is uploaded
