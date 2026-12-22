# project-intake Specification

## Purpose

Says what intake does with the issues on the Weave project, beyond putting them there.

## Requirements

### Requirement: Open issues on the project have a Status
intake SHALL give the Status Backlog to each open issue on the project that has no Status: the
issue it was started for, or, in a sweep, every one. It SHALL NOT change a Status that is set, nor
an issue that is closed or archived on the project.

#### Scenario: An issue that intake adds
- **WHEN** intake adds an open issue to the project
- **THEN** the issue's Status on the project is Backlog

#### Scenario: An issue that something else added
- **WHEN** an open issue without a Status is already on the project and intake sweeps
- **THEN** the issue's Status on the project is Backlog

#### Scenario: A Status that is already set
- **WHEN** an open issue on the project has a Status, or gets one while intake runs
- **THEN** intake leaves that Status as it is

#### Scenario: A closed or archived issue without a Status
- **WHEN** an issue without a Status on the project is closed, or archived on the project
- **THEN** intake leaves it without one

#### Scenario: The project has no Backlog
- **WHEN** an open issue has no Status and the project's Status field has no option Backlog
- **THEN** intake still adds the issues that are missing, then fails and says the option is missing
