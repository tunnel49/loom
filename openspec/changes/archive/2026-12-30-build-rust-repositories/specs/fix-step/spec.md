## MODIFIED Requirements

### Requirement: The fix step can change what the implement step can
In each sandbox, the fix step's agent SHALL be able to read and change the same files as the implement step's, and the step's
policy SHALL allow the same changes.

#### Scenario: The two definitions
- **WHEN** the definitions of `fix` and `implement` on loom's `main` for the same sandbox are compared
- **THEN** they open the same files for reading and for change, allow the same changes, and name the same image and packages
