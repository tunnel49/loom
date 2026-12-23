## ADDED Requirements

### Requirement: The agent can delete and rename files where the definition opens a folder
In a folder that a step's definition makes writable as a whole, the agent SHALL be able to delete and rename the
commit's files and folders, and to move them to another such folder. In a folder of which the definition makes only
some files writable, it SHALL NOT be able to delete or rename any of the commit's files.

#### Scenario: Files deleted, renamed and moved
- **WHEN** the definition makes `cmd/` and `internal/` writable, and the agent deletes a file in `internal/`, renames another one there and moves a folder from `internal/` to `cmd/`
- **THEN** the patch deletes all of them at their old paths, adds the renamed and the moved files at their new ones with the same content, and holds no other change

#### Scenario: A folder opened in part
- **WHEN** the definition makes `/docs/*.md` writable and `/docs/list.txt` readable, and the agent tries to delete a page in `docs/`, and to rename `docs/list.txt`
- **THEN** both are refused, and the patch holds neither
