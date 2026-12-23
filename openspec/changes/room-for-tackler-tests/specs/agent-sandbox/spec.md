## ADDED Requirements

### Requirement: The agent's home folder has room for a large build
The agent's home folder, where Go keeps its build cache, SHALL hold 2 GB.

#### Scenario: A large build cache
- **WHEN** a command in the agent's container writes 1,500 MB to files in the agent's home folder
- **THEN** the command succeeds, and the files hold all of it
