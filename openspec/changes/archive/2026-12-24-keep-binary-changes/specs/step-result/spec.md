## ADDED Requirements

### Requirement: A binary change is taken in every repository
A step's patch SHALL apply to the step's commit with the binary files it changes, adds or deletes, whether the
repository's object IDs are SHA-1 or SHA-256.

#### Scenario: Binary files in a SHA-256 repository
- **WHEN** a step's agent changes one binary file and adds another, both of which the policy allows, in a repository whose object IDs are SHA-256
- **THEN** the patch passes, and both files are in the result byte for byte as the agent left them

#### Scenario: Binary files in a SHA-1 repository
- **WHEN** the same happens in a repository whose object IDs are SHA-1
- **THEN** the patch passes, and both files are in the result byte for byte as the agent left them
