# planning-run Specification

## Purpose

Says what a planning run's Apply holds to from the plan the operator approved.

## Requirements

### Requirement: Project items don't hold Apply to the plan
A planning run's Apply SHALL go ahead when its fresh plan differs from the approved one only in
the open issues to put on the project, and SHALL then put on the project the open issues still
missing from it.

#### Scenario: intake adds the issue between the plan and the approval
- **WHEN** the plan lists an open issue to put on the project and a new issue type, and intake puts that issue on the project before Apply
- **THEN** Apply succeeds, creates the issue type, and the issue is on the project once

#### Scenario: An issue opened between the plan and the approval
- **WHEN** an issue is opened in a Loom repo after the plan and before Apply
- **THEN** Apply succeeds and the new issue is on the project

### Requirement: Any other difference still stops Apply
A planning run's Apply SHALL stop before changing anything when its fresh plan differs from the
approved one in anything but the project items.

#### Scenario: An issue type changed by hand after the plan
- **WHEN** an issue type's description is changed by hand after the plan
- **THEN** Apply stops with "The current state no longer matches the plan you approved" and changes nothing
