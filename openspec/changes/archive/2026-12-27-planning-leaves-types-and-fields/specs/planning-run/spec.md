## ADDED Requirements

### Requirement: A project made after the plan stops Apply
A planning run's Apply SHALL stop before changing anything when the approved plan was to make the project and the
project is there by then.

#### Scenario: The project was made after the plan
- **WHEN** the plan lists the project to create, and the project exists and has its number in the config before Apply
- **THEN** Apply stops with "The current state no longer matches the plan you approved" and changes nothing

## MODIFIED Requirements

### Requirement: Project items don't hold Apply to the plan
A planning run's Apply SHALL go ahead when its fresh plan differs from the approved one only in
the open issues to put on the project, and SHALL then put on the project the open issues still
missing from it.

#### Scenario: intake adds the issue between the plan and the approval
- **WHEN** the plan lists an open issue to put on the project, and intake puts that issue on the project before Apply
- **THEN** Apply succeeds, and the issue is on the project once

#### Scenario: An issue opened between the plan and the approval
- **WHEN** an issue is opened in a Loom repo after the plan and before Apply
- **THEN** Apply succeeds and the new issue is on the project

## REMOVED Requirements

### Requirement: Any other difference still stops Apply
**Reason**: its scenario was a changed issue type, which a planning run no longer reads.
**Migration**: "A project made after the plan stops Apply" covers the one other change left.
