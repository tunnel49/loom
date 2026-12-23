## ADDED Requirements

### Requirement: The agent can add folders where the definition opens a folder
When a step's definition makes a folder writable, the agent SHALL be able to add files and folders in it,
whatever it holds. A folder of which the definition makes only some files writable SHALL NOT become
writable through a folder above or below it.

#### Scenario: A new folder
- **WHEN** the definition makes `internal/` writable, it holds only folders, and the agent adds a folder there with a file in it
- **THEN** the patch holds the new file
