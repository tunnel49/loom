# Spec Delta

## ADDED Requirements

### Requirement: Rules can ask what the tests show
A step's rules SHALL be able to use what running the tests shows, before the step and after it: which pass, which
scenarios they name, which lines they reach and which mutants they kill.

#### Scenario: A test refactor that drops an assertion
- **WHEN** a test refactor step removes an assertion, so a mutant the old tests killed now survives
- **THEN** the step fails, its result lists "a mutant the old tests caught now survives", and nothing is pushed

#### Scenario: A test refactor that keeps its behaviour
- **WHEN** a test refactor step renames and merges tests, every test passes, every scenario keeps a test, every killed mutant stays killed and no line loses coverage
- **THEN** the checks pass and the step goes on to the push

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
