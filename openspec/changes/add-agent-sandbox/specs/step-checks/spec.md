# Spec Delta

## Purpose

Lets a step's definition say what its result must show, as rules over facts about the tree
before and after the step, so a step such as a test refactor is accepted only when its tests
still check the same behaviour.

## ADDED Requirements

### Requirement: Rules over facts from named collectors
A definition's `checks` SHALL name the collectors it needs and give rules in CEL, each with a
message. Facts SHALL describe `before` (the step's commit) and `after` (the commit with the
patch applied). Every rule that fails SHALL be listed with its message in the step's result.

#### Scenario: A test refactor that drops an assertion
- **WHEN** a test refactor step removes an assertion, so a mutant the old tests killed now survives
- **THEN** the step fails, its result lists "a mutant the old tests caught now survives", and nothing is pushed

#### Scenario: A test refactor that keeps its behaviour
- **WHEN** a test refactor step renames and merges tests, every test passes, every scenario keeps a test, every killed mutant stays killed and no line loses coverage
- **THEN** the checks pass and the step goes on to the push

#### Scenario: Several rules fail
- **WHEN** two rules of a step evaluate to false
- **THEN** the step's result lists both messages

### Requirement: Checks add to the policy, never replace it
The policy's checks SHALL run on every step whatever `checks` says, and before any collector
runs code from the tree.

#### Scenario: A patch outside the policy with passing checks
- **WHEN** a patch changes a path the policy doesn't allow and every rule would pass
- **THEN** the step fails on the policy and no code-running collector runs

### Requirement: Collectors are trusted code from loom's main
Collectors SHALL be read from loom's `main`, each with a documented output. A definition naming
an unknown collector or parameter SHALL be rejected before any job runs.

#### Scenario: An unknown collector
- **WHEN** a definition's `checks.collect` names a collector loom's `main` doesn't have
- **THEN** the definition is rejected before any job runs

### Requirement: A check that doesn't pass fails the step
A step with checks SHALL go on to the push only when every rule passes.

#### Scenario: A check that doesn't complete
- **WHEN** a rule can't be evaluated, or the facts it needs were never gathered
- **THEN** the step fails with a message naming the rule, and nothing is pushed

### Requirement: Facts come from the pipeline's own runs
Facts SHALL come only from collectors run by the pipeline on the step's commit and patch, never
from results the sandbox produced or reports the agent wrote into the tree.

#### Scenario: The agent writes its own test report
- **WHEN** the patch adds a test report or coverage file claiming every test passes
- **THEN** the facts come from the pipeline's own run of the tests, and the added file has no effect on them

### Requirement: Code from the tree runs only isolated, after the policy
Collectors that run code from the tree SHALL run only after the policy's checks passed, with
no network, no credential and the tree read-only, never where the push or decryption credentials
are held.

#### Scenario: A test that calls out
- **WHEN** a test run by a collector connects to the internet or reads the job's environment for tokens
- **THEN** the connection fails and it finds no token

### Requirement: Build configuration changes get no code-running checks by default
A patch that changes protected build or test configuration SHALL fail a step with code-running
checks unless its definition says how `before` and `after` compare.

#### Scenario: A patch changing go.mod
- **WHEN** a step with a `tests` check gets a patch changing `go.mod` its definition names
- **THEN** the step fails before any collector runs, unless the definition says how the two compare

### Requirement: Collectors without code read the tree from git
Collectors that run no code from the tree SHALL read its content from git, never through the
file system, so a link is read as its target text and never followed.

#### Scenario: A named link to a host file
- **WHEN** a definition names a link `/fixture -> /proc/self/environ` and the patch adds it
- **THEN** a collector reading it gets the text `/proc/self/environ` and nothing from the host
